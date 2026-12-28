//go:build windows && amd64

package main

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Bluetooth instruments on Windows 10 and 11.
//
// Windows does not show Bluetooth MIDI instruments to ordinary music programs, so Breath
// Shaper talks to them itself, through the Bluetooth functions of Windows
// (Windows.Devices.Bluetooth), called through their COM interfaces like the MIDI ones in
// midi_windows_virtual.go. The order of the calls follows Perfect Bluetooth MIDI for
// Windows (Erwin Mayer, MIT licence), which found out what instruments need.

const bluetoothSuffix = " (Bluetooth)"

var (
	uuidMidiService = guid{0x03b80e5a, 0xede8, 0x4b33, [8]byte{0xa7, 0x51, 0x6c, 0xe3, 0x4e, 0xc4, 0xc7, 0x00}}
	uuidMidiData    = guid{0x7772e5db, 0x3868, 0x4112, [8]byte{0xa1, 0xa9, 0xf2, 0x66, 0x9d, 0x10, 0x6b, 0xf3}}

	iidUnknown          = guid{0, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidAgileObject      = guid{0x94ea2b94, 0xe9cc, 0x49e0, [8]byte{0xc0, 0xff, 0xee, 0x64, 0xca, 0x8f, 0x5b, 0x90}}
	iidAsyncInfo        = guid{0x00000036, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidBufferBytes      = guid{0x905a0fef, 0xbc53, 0x11df, [8]byte{0x8c, 0x49, 0x00, 0x1e, 0x4f, 0xc6, 0x86, 0xda}}
	iidWatcher          = guid{0xa6ac336f, 0xf3d3, 0x4297, [8]byte{0x8d, 0x6c, 0xc8, 0x1e, 0xa6, 0x62, 0x3f, 0x40}}
	iidLEDeviceStatics  = guid{0xc8cf1a19, 0xf0b6, 0x4bf0, [8]byte{0x86, 0x89, 0x41, 0x30, 0x3d, 0xe2, 0xd9, 0xf4}}
	iidLEDevice3        = guid{0xaee9e493, 0x44ac, 0x40dc, [8]byte{0xaf, 0x33, 0xb2, 0xc1, 0x3c, 0x01, 0xca, 0x46}}
	iidLEDevice4        = guid{0x2b605031, 0x2248, 0x4b2f, [8]byte{0xac, 0xf0, 0x7c, 0xee, 0x36, 0xfc, 0x58, 0x70}}
	iidLEDevice6        = guid{0xca7190ef, 0x0cae, 0x573c, [8]byte{0xa1, 0xca, 0xe1, 0xfc, 0x5b, 0xfc, 0x39, 0xe2}}
	iidPreferredStatics = guid{0x0e3e8edc, 0x2751, 0x55aa, [8]byte{0xa8, 0x38, 0x8f, 0xae, 0xee, 0x81, 0x8d, 0x72}}
	iidSessionFactory   = guid{0x2e65b95c, 0x539f, 0x4db7, [8]byte{0x82, 0xa8, 0x73, 0xbd, 0xbb, 0xf7, 0x3e, 0xbf}}
	iidGattService3     = guid{0xb293a950, 0x0c53, 0x437c, [8]byte{0xa9, 0xb3, 0x5c, 0x32, 0x10, 0xc6, 0xe5, 0x69}}
)

const (
	nsBluetooth = "Windows.Devices.Bluetooth."
	nsAdvert    = nsBluetooth + "Advertisement."
	nsGatt      = nsBluetooth + "GenericAttributeProfile."
)

// eventIID gives the identifier of an event handler, which Windows derives from the two
// types it receives (Windows Runtime type system, "GUID generation for parameterized types").
func eventIID(sender, args string) guid {
	sig := "pinterface({9de1c534-6ae1-11e0-84e1-18a905bcc53f};" + sender + ";" + args + ")"
	ns := []byte{0x11, 0xf4, 0x7a, 0xd5, 0x7b, 0x73, 0x42, 0xc0, 0xab, 0xae, 0x87, 0x8b, 0x1e, 0x16, 0xad, 0xee}
	h := sha1.Sum(append(ns, sig...))
	g := guid{binary.BigEndian.Uint32(h[0:]), binary.BigEndian.Uint16(h[4:]), binary.BigEndian.Uint16(h[6:])&0x0FFF | 0x5000, [8]byte{}}
	copy(g.d[:], h[8:16])
	g.d[0] = g.d[0]&0x3F | 0x80
	return g
}

var (
	iidReceivedEvent = eventIID(
		"rc("+nsAdvert+"BluetoothLEAdvertisementWatcher;{a6ac336f-f3d3-4297-8d6c-c81ea6623f40})",
		"rc("+nsAdvert+"BluetoothLEAdvertisementReceivedEventArgs;{27987ddf-e596-41be-8d43-9e6731d4a913})")
	iidValueEvent = eventIID(
		"rc("+nsGatt+"GattCharacteristic;{59cb50c1-5934-4f68-a198-eb864fa44e6b})",
		"rc("+nsGatt+"GattValueChangedEventArgs;{d21bdb54-06e3-4ed8-a263-acfac8ba7313})")
)

// eventHandler is a COM object made here: Windows calls it when something happens. It is
// never freed, because Windows may still hold it, but it is small.
type eventHandler struct {
	vtbl *[4]uintptr
	iid  guid
	mu   sync.RWMutex
	fn   func(args *comObj)
}

var (
	handlerOnce sync.Once
	handlerVtbl [4]uintptr
	handlersMu  sync.Mutex
	handlers    []*eventHandler // keeps them in memory
)

func newEventHandler(iid guid) *eventHandler {
	handlerOnce.Do(func() {
		handlerVtbl = [4]uintptr{
			syscall.NewCallback(func(h *eventHandler, iid *guid, out *uintptr) uintptr {
				if out == nil {
					return 0x80004003 // E_POINTER
				}
				if *iid == iidUnknown || *iid == iidAgileObject || *iid == h.iid {
					*out = uintptr(unsafe.Pointer(h))
					return 0
				}
				*out = 0
				return 0x80004002 // E_NOINTERFACE
			}),
			syscall.NewCallback(func(h *eventHandler) uintptr { return 2 }), // AddRef
			syscall.NewCallback(func(h *eventHandler) uintptr { return 1 }), // Release
			syscall.NewCallback(func(h *eventHandler, sender, args *comObj) uintptr {
				h.mu.RLock()
				defer h.mu.RUnlock()
				if h.fn != nil && args != nil {
					h.fn(args)
				}
				return 0
			}),
		}
	})
	h := &eventHandler{vtbl: &handlerVtbl, iid: iid}
	handlersMu.Lock()
	handlers = append(handlers, h)
	handlersMu.Unlock()
	return h
}

// set changes what the handler does; nil: nothing any more (waits for a running call).
func (h *eventHandler) set(fn func(args *comObj)) {
	h.mu.Lock()
	h.fn = fn
	h.mu.Unlock()
}

// text reads a text of the API and frees it.
func (o *comObj) text(slot int) string {
	var h uintptr
	if o.call(slot, uintptr(unsafe.Pointer(&h))) != nil || h == 0 {
		return ""
	}
	defer hstring(h).free()
	var n uint32
	p, _, _ := pWindowsGetStringRaw.Call(h, uintptr(unsafe.Pointer(&n)))
	if p == 0 || n == 0 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), n))
}

func (o *comObj) number(slot int) (n uint32, err error) {
	err = o.call(slot, uintptr(unsafe.Pointer(&n)))
	return n, err
}

// object calls a function whose answer is another object.
//
//go:uintptrescapes
func (o *comObj) object(slot int, args ...uintptr) (*comObj, error) {
	var out *comObj
	var err error
	switch len(args) { // &out must stand in the call itself, for Go to leave it in place
	case 0:
		err = o.call(slot, uintptr(unsafe.Pointer(&out)))
	case 1:
		err = o.call(slot, args[0], uintptr(unsafe.Pointer(&out)))
	case 2:
		err = o.call(slot, args[0], args[1], uintptr(unsafe.Pointer(&out)))
	default:
		err = errors.New("too many arguments")
	}
	if err == nil && out == nil {
		err = errors.New("no answer")
	}
	return out, err
}

func (o *comObj) close() {
	if o == nil {
		return
	}
	if c, err := o.query(&iidClosable); err == nil {
		c.call(6)
		c.release()
	}
}

var (
	pWindowsGetStringRaw = combase.NewProc("WindowsGetStringRawBuffer")
	apiOnce              sync.Once
)

// useAPI lets every thread of the program use the Windows Runtime.
func useAPI() {
	apiOnce.Do(func() {
		var cookie uintptr
		pCoIncrementMTAUsage.Call(uintptr(unsafe.Pointer(&cookie)))
	})
}

// systemFactory is virtualPort.factory for what Windows always has.
func systemFactory(class string, iid *guid) (*comObj, error) {
	useAPI()
	return (&virtualPort{}).factory(class, iid)
}

// await waits for a long operation, and frees it. The answer is read with result.
func await(op *comObj, err error, limit time.Duration, result func(op *comObj) error) error {
	if err != nil {
		return err
	}
	defer op.release()
	info, err := op.query(&iidAsyncInfo)
	if err != nil {
		return err
	}
	defer info.release()
	for end := time.Now().Add(limit); ; time.Sleep(4 * time.Millisecond) {
		st, err := info.number(7)
		switch {
		case err != nil:
			return err
		case st == 1:
			return result(op)
		case st == 2:
			return errors.New("cancelled")
		case st == 3:
			code, _ := info.number(8)
			return hresult(code)
		case time.Now().After(end):
			info.call(9)
			return errors.New("no answer in time")
		}
	}
}

func awaitObject(op *comObj, err error, limit time.Duration) (out *comObj, _ error) {
	err = await(op, err, limit, func(op *comObj) (err error) { out, err = op.object(8); return err })
	return out, err
}

func awaitNumber(op *comObj, err error, limit time.Duration) (n uint32, _ error) {
	err = await(op, err, limit, func(op *comObj) (err error) { n, err = op.number(8); return err })
	return n, err
}

// bluetoothDevice is an instrument found once; it stays in the list of inputs.
type bluetoothDevice struct {
	Name    string `json:"name"`
	Address string `json:"address"` // 12 hexadecimal digits
}

func (d bluetoothDevice) address() (a uint64) {
	fmt.Sscanf(d.Address, "%x", &a)
	return a
}

type bluetoothList struct {
	mu      sync.Mutex
	loaded  bool
	devices []bluetoothDevice
	status  string // for the page: "", bt_scanning, bt_found, bt_none, bt_off
}

var bluetooth bluetoothList

func bluetoothFile() string { return filepath.Join(filepath.Dir(settingsPath()), "bluetooth.json") }

// list returns the known instruments. b.mu is held.
func (b *bluetoothList) list() []bluetoothDevice {
	if !b.loaded {
		b.loaded = true
		if data, err := os.ReadFile(bluetoothFile()); err == nil {
			json.Unmarshal(data, &b.devices)
		}
	}
	return b.devices
}

func (b *bluetoothList) ports() (names []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, d := range b.list() {
		names = append(names, d.Name+bluetoothSuffix)
	}
	return names
}

func (b *bluetoothList) find(port string) (bluetoothDevice, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, d := range b.list() {
		if d.Name+bluetoothSuffix == port {
			return d, true
		}
	}
	return bluetoothDevice{}, false
}

// add keeps an instrument; two with the same name get a number.
func (b *bluetoothList) add(address uint64, name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	hex := fmt.Sprintf("%012X", address)
	if name = strings.TrimSpace(name); name == "" {
		name = "MIDI " + hex[8:]
	}
	taken := map[string]bool{}
	for _, d := range b.list() {
		if d.Address == hex {
			return
		}
		taken[d.Name] = true
	}
	unique := name
	for n := 2; taken[unique]; n++ {
		unique = fmt.Sprintf("%s %d", name, n)
	}
	b.devices = append(b.devices, bluetoothDevice{unique, hex})
	data, _ := json.MarshalIndent(b.devices, "", "  ")
	os.MkdirAll(filepath.Dir(bluetoothFile()), 0o755)
	os.WriteFile(bluetoothFile(), data, 0o644)
}

func (b *bluetoothList) set(status string) {
	b.mu.Lock()
	b.status = status
	b.mu.Unlock()
}

// scan listens to the Bluetooth devices around until limit or quit, or until seen says true.
// seen gets the address, the name (may be empty) and whether it is a MIDI instrument.
func scan(limit time.Duration, quit <-chan struct{}, seen func(address uint64, name string, midi bool) bool) error {
	f, err := systemFactory(nsAdvert+"BluetoothLEAdvertisementWatcher", &iidActivationFactory)
	if err != nil {
		return err
	}
	defer f.release()
	o, err := f.object(6)
	if err != nil {
		return err
	}
	defer o.release()
	w, err := o.query(&iidWatcher)
	if err != nil {
		return err
	}
	defer w.release()
	if err := w.call(12, 1); err != nil { // active: also asks for the names
		return err
	}
	found := make(chan struct{})
	var once sync.Once
	h := newEventHandler(iidReceivedEvent)
	h.set(func(args *comObj) {
		var address uint64
		if args.call(7, uintptr(unsafe.Pointer(&address))) != nil {
			return
		}
		ad, err := args.object(10)
		if err != nil {
			return
		}
		defer ad.release()
		midi := false
		if ids, err := ad.object(10); err == nil {
			n, _ := ids.number(7)
			for i := uint32(0); i < n && i < 32; i++ {
				var id guid
				if ids.call(6, uintptr(i), uintptr(unsafe.Pointer(&id))) == nil && id == uuidMidiService {
					midi = true
				}
			}
			ids.release()
		}
		if seen(address, ad.text(8), midi) {
			once.Do(func() { close(found) })
		}
	})
	defer h.set(nil)
	var token int64
	if err := w.call(19, uintptr(unsafe.Pointer(h)), uintptr(unsafe.Pointer(&token))); err != nil {
		return err
	}
	defer w.call(20, uintptr(token))
	if err := w.call(17); err != nil {
		return err
	}
	defer w.call(18)
	select {
	case <-found:
	case <-quit:
	case <-time.After(limit):
	}
	return nil
}

// SearchBluetooth looks for MIDI instruments and adds them to the list of inputs.
func (winBackend) SearchBluetooth() {
	b := &bluetooth
	b.mu.Lock()
	busy := b.status == "bt_scanning"
	b.status = "bt_scanning"
	b.mu.Unlock()
	if busy {
		return
	}
	go func() {
		var mu sync.Mutex
		names := map[uint64]string{}
		midi := map[uint64]bool{}
		var first time.Time
		err := scan(12*time.Second, nil, func(address uint64, name string, isMidi bool) bool {
			mu.Lock()
			defer mu.Unlock()
			if name != "" {
				names[address] = name // the name and the kind may come separately
			}
			if isMidi && !midi[address] {
				midi[address] = true
				if first.IsZero() {
					first = time.Now()
				}
			}
			// A little longer after the first one: for its name, and for others.
			return !first.IsZero() && time.Since(first) > 2500*time.Millisecond
		})
		mu.Lock()
		defer mu.Unlock()
		virtualLog("bluetooth search: %d devices with a name, %d for MIDI, error %v", len(names), len(midi), err)
		for a := range midi {
			virtualLog("bluetooth instrument %012X %q", a, names[a])
			b.add(a, names[a])
		}
		switch {
		case err != nil:
			b.set("bt_off")
		case len(midi) > 0:
			b.set("bt_found")
		default:
			b.set("bt_none")
		}
	}()
}

// Bluetooth gives the state of the search, for the page.
func (winBackend) Bluetooth() string {
	bluetooth.mu.Lock()
	defer bluetooth.mu.Unlock()
	return bluetooth.status
}

// bleInput receives from one Bluetooth instrument. It connects again by itself when the
// instrument comes back.
type bleInput struct {
	dev  bluetoothDevice
	recv func([]byte)

	packets chan []byte
	quit    chan struct{}
	done    chan struct{}
	once    sync.Once

	mu   sync.Mutex
	link string // for the page: "" connected, a_connecting, a_waiting
}

func newBleInput(d bluetoothDevice, recv func([]byte)) *bleInput {
	in := &bleInput{dev: d, recv: recv, packets: make(chan []byte, 1024),
		quit: make(chan struct{}), done: make(chan struct{}), link: "a_connecting"}
	go in.run()
	return in
}

func (in *bleInput) Link() string {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.link
}

func (in *bleInput) setLink(l string) {
	in.mu.Lock()
	in.link = l
	in.mu.Unlock()
}

func (in *bleInput) Close() {
	in.once.Do(func() { close(in.quit) })
	select {
	case <-in.done:
	case <-time.After(3 * time.Second): // Windows is still busy with the connection
	}
}

func (in *bleInput) closing() bool {
	select {
	case <-in.quit:
		return true
	default:
		return false
	}
}

func (in *bleInput) run() {
	defer close(in.done)
	address := in.dev.address()
	for !in.closing() {
		// Windows connects quickly only to what it has just heard. A connected instrument
		// is silent, so try after a moment in any case.
		err := scan(4*time.Second, in.quit, func(a uint64, _ string, _ bool) bool {
			return a == address
		})
		if in.closing() {
			return
		}
		if err != nil { // most often: Bluetooth is off
			virtualLog("bluetooth %s: cannot listen: %v", in.dev.Address, err)
			in.setLink("a_waiting")
			select {
			case <-in.quit:
			case <-time.After(3 * time.Second):
			}
			continue
		}
		link := &bleLink{in: in}
		err = link.open(address)
		if err == nil {
			virtualLog("bluetooth %s: connected", in.dev.Address)
			in.setLink("")
			in.play(link)
			virtualLog("bluetooth %s: disconnected", in.dev.Address)
		} else {
			virtualLog("bluetooth %s: %v (%s)", in.dev.Address, err, link.step)
		}
		link.close()
		if !in.closing() {
			in.setLink("a_waiting")
			select {
			case <-in.quit:
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
}

// play passes the messages on until the connection breaks or the input is closed.
func (in *bleInput) play(link *bleLink) {
	var parser bleParser
	held := newHeldNotes()
	defer func() {
		for _, m := range held.end() {
			in.recv(m)
		}
	}()
	check := time.NewTicker(500 * time.Millisecond)
	defer check.Stop()
	seen := 0
	for {
		select {
		case <-in.quit:
			return
		case p := <-in.packets:
			if seen < 20 { // enough to understand a problem
				seen++
				virtualLog("bluetooth packet % X", p)
			}
			parser.parse(p, func(m []byte) { held.see(m); in.recv(m) })
		case <-check.C:
			if st, err := link.device.number(9); err != nil || st == 0 {
				return
			}
		}
	}
}

// bleLink is a connection to an instrument.
type bleLink struct {
	in   *bleInput
	step string

	device, fast, session, service, data *comObj
	handler                              *eventHandler
	token                                int64
}

func (l *bleLink) at(step string) {
	l.step = step
	virtualLog("bluetooth: %s", step)
}

func (l *bleLink) open(address uint64) error {
	l.at("looking for the instrument")
	statics, err := systemFactory(nsBluetooth+"BluetoothLEDevice", &iidLEDeviceStatics)
	if err != nil {
		return err
	}
	defer statics.release()
	op, err := statics.object(7, uintptr(address))
	if l.device, err = awaitObject(op, err, 10*time.Second); err != nil {
		return err
	}

	l.at("holding the connection")
	if err := l.hold(); err != nil {
		virtualLog("bluetooth: %v", err) // it may work without
	}
	l.at("asking for a fast connection")
	if err := l.hurry(); err != nil {
		virtualLog("bluetooth: not possible here: %v", err) // Windows 10, or an old adapter
	}

	l.at("looking for the MIDI service")
	device3, err := l.device.query(&iidLEDevice3)
	if err != nil {
		return err
	}
	defer device3.release()
	for try := 1; ; try++ {
		l.service, err = l.first(func() (*comObj, error) {
			id := uuidMidiService
			return device3.object(11, uintptr(unsafe.Pointer(&id)), 1)
		})
		if err == nil {
			break
		}
		if try == 3 || l.in.closing() {
			return err
		}
		time.Sleep(400 * time.Millisecond)
	}

	l.at("asking for access")
	service3, err := l.service.query(&iidGattService3)
	if err != nil {
		return err
	}
	defer service3.release()
	op, err = service3.object(9)
	if n, err := awaitNumber(op, err, 10*time.Second); err != nil {
		return err
	} else if n != 1 {
		return fmt.Errorf("refused by Windows (%d)", n)
	}

	l.at("looking for the MIDI data")
	if l.data, err = l.first(func() (*comObj, error) {
		id := uuidMidiData
		return service3.object(14, uintptr(unsafe.Pointer(&id)), 1)
	}); err != nil {
		return err
	}

	l.at("starting the MIDI data")
	l.handler = newEventHandler(iidValueEvent)
	l.handler.set(l.received)
	if err := l.data.call(20, uintptr(unsafe.Pointer(l.handler)), uintptr(unsafe.Pointer(&l.token))); err != nil {
		return err
	}
	op, err = l.data.object(19, 1)
	if n, err := awaitNumber(op, err, 10*time.Second); err != nil {
		return err
	} else if n != 0 {
		return fmt.Errorf("refused by the instrument (%d)", n)
	}
	return nil
}

// first asks for a list and gives its first element.
func (l *bleLink) first(ask func() (*comObj, error)) (*comObj, error) {
	op, err := ask()
	answer, err := awaitObject(op, err, 15*time.Second)
	if err != nil {
		return nil, err
	}
	defer answer.release()
	if st, err := answer.number(6); err != nil || st != 0 {
		return nil, fmt.Errorf("the instrument does not answer (%d, %v)", st, err)
	}
	list, err := answer.object(8)
	if err != nil {
		return nil, err
	}
	defer list.release()
	if n, err := list.number(7); err != nil || n == 0 {
		return nil, errors.New("not found")
	}
	return list.object(6, 0)
}

// hold asks Windows to keep the connection even when nothing is sent.
func (l *bleLink) hold() error {
	device4, err := l.device.query(&iidLEDevice4)
	if err != nil {
		return err
	}
	defer device4.release()
	id, err := device4.object(6)
	if err != nil {
		return err
	}
	defer id.release()
	f, err := systemFactory(nsGatt+"GattSession", &iidSessionFactory)
	if err != nil {
		return err
	}
	defer f.release()
	op, err := f.object(6, uintptr(unsafe.Pointer(id)))
	if l.session, err = awaitObject(op, err, 10*time.Second); err != nil {
		return err
	}
	return l.session.call(8, 1)
}

// hurry asks for the shortest delay between two packets (Windows 11).
func (l *bleLink) hurry() error {
	device6, err := l.device.query(&iidLEDevice6)
	if err != nil {
		return err
	}
	defer device6.release()
	f, err := systemFactory(nsBluetooth+"BluetoothLEPreferredConnectionParameters", &iidPreferredStatics)
	if err != nil {
		return err
	}
	defer f.release()
	wish, err := f.object(7) // ThroughputOptimized
	if err != nil {
		return err
	}
	defer wish.release()
	l.fast, err = device6.object(8, uintptr(unsafe.Pointer(wish))) // lasts as long as this object
	return err
}

func (l *bleLink) received(args *comObj) {
	buf, err := args.object(6)
	if err != nil {
		return
	}
	defer buf.release()
	n, err := buf.number(7)
	if err != nil || n == 0 || n > 512 {
		return
	}
	access, err := buf.query(&iidBufferBytes)
	if err != nil {
		return
	}
	defer access.release()
	var p *byte
	if access.call(3, uintptr(unsafe.Pointer(&p))) != nil || p == nil {
		return
	}
	select {
	case l.in.packets <- append([]byte(nil), unsafe.Slice(p, n)...):
	default: // queue full: drop rather than block Windows
	}
}

func (l *bleLink) close() {
	if l.handler != nil {
		l.handler.set(nil)
	}
	if l.data != nil && l.token != 0 {
		l.data.call(21, uintptr(l.token))
	}
	l.data.release()
	l.service.close()
	l.service.release()
	if l.session != nil {
		l.session.call(8, 0)
	}
	l.session.close()
	l.session.release()
	l.fast.close()
	l.fast.release()
	l.device.close() // Windows lets go of the instrument
	l.device.release()
	for { // nothing old for the next connection
		select {
		case <-l.in.packets:
		default:
			return
		}
	}
}
