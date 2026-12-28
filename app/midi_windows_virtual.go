//go:build windows && amd64

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// The port of Breath Shaper on Windows 11.
//
// Windows MIDI Services lets a program create its own MIDI port, which every other
// program then sees like an instrument. Only the new API (Windows.Devices.Midi2) can do
// it, so it is called here directly, through its COM interfaces: no other library and
// no C compiler are needed.
//
// The API comes from Windows itself when Windows has it, and otherwise from Microsoft's
// preview copy, the file Windows.Devices.Midi2.dll next to the program. Microsoft allows
// that copy only on Windows 11 25H2 (build 26200) or later; before that, and when the
// file is missing, the port is simply not offered and loopMIDI or the loopback ports of
// Windows do the job as before.
//
// The port is created once and lives until the program ends, whatever Start and Stop do,
// because a DAW looks for ports only when it is launched.

const (
	virtualMinBuild = 26200
	virtualName     = "Breath Shaper"
	virtualDLL      = "Windows.Devices.Midi2.dll"
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

// midiGUID gives the identifiers of the API, which all look alike.
func midiGUID(kind uint16, last [4]byte) guid {
	return guid{0x8087b303, 0x0519, 0xc0de, [8]byte{0x31, 0xd1, byte(kind >> 8), byte(kind), last[0], last[1], last[2], last[3]}}
}

var (
	iidActivationFactory = guid{0x00000035, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidClosable          = guid{0x30d5a829, 0x7fa4, 0x4026, [8]byte{0x83, 0xbb, 0xd7, 0x5b, 0xae, 0x4e, 0xa9, 0x9e}}

	iidApiStatics      = midiGUID(0xee00, [4]byte{0x10, 0, 0, 0})
	iidApiStatics2     = midiGUID(0xee00, [4]byte{0x10, 0, 0, 0x02})
	iidGroupFactory    = midiGUID(0xff00, [4]byte{0x10, 0, 0x20, 0})
	iidConnection      = midiGUID(0xdd00, [4]byte{0x10, 0, 0x60, 0})
	iidSessionStatics  = midiGUID(0xee00, [4]byte{0x10, 0, 0x90, 0})
	iidPlugin          = midiGUID(0xcc00, [4]byte{0x10, 0, 0xf0, 0x40})
	iidSource          = midiGUID(0xcc00, [4]byte{0x10, 0, 0xf0, 0x30})
	iidIdentityFactory = midiGUID(0xff00, [4]byte{0x40, 0x01, 0x10, 0})
	iidEndpointInfo    = midiGUID(0xdd00, [4]byte{0x40, 0x01, 0x20, 0})
	iidUserInfo        = midiGUID(0xdd00, [4]byte{0x40, 0x01, 0x50, 0})
	iidBlock           = midiGUID(0xdd00, [4]byte{0x40, 0, 0xf0, 0})
	iidVirtualDevice   = midiGUID(0xdd00, [4]byte{0xf0, 0x40, 0x20, 0})
	iidConfigFactory   = midiGUID(0xff00, [4]byte{0xf0, 0x40, 0x30, 0})
	iidManagerStatics  = midiGUID(0xee00, [4]byte{0xf0, 0x40, 0x40, 0})
)

const (
	nsMidi    = "Windows.Devices.Midi2."
	nsEnum    = nsMidi + "Enumeration."
	nsVirtual = nsMidi + "Transports.Virtual."
)

var (
	combase                 = syscall.NewLazyDLL("combase.dll")
	pRoInitialize           = combase.NewProc("RoInitialize")
	pRoGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	pWindowsCreateString    = combase.NewProc("WindowsCreateString")
	pWindowsDeleteString    = combase.NewProc("WindowsDeleteString")
	pCoIncrementMTAUsage    = combase.NewProc("CoIncrementMTAUsage")
	ntdll                   = syscall.NewLazyDLL("ntdll.dll")
	pRtlGetVersion          = ntdll.NewProc("RtlGetVersion")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	pQueryPerfCounter       = kernel32.NewProc("QueryPerformanceCounter")
)

// hresult is an error of the API.
type hresult uint32

func (h hresult) Error() string { return fmt.Sprintf("error 0x%08X", uint32(h)) }

// comObj is a COM object: a pointer to a table of functions.
type comObj struct{ vtbl *[64]uintptr }

// call runs function number slot of the object (0-2 IUnknown, 3-5 IInspectable, then the
// functions of the interface, in the order of Microsoft's metadata).
//
//go:uintptrescapes
func (o *comObj) call(slot int, args ...uintptr) error {
	if o == nil {
		return errors.New("missing object")
	}
	full := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[slot], full...)
	if int32(r) < 0 {
		return hresult(uint32(r))
	}
	return nil
}

func (o *comObj) query(iid *guid) (*comObj, error) {
	var out *comObj
	err := o.call(0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, err
}

func (o *comObj) release() {
	if o != nil {
		syscall.SyscallN(o.vtbl[2], uintptr(unsafe.Pointer(o)))
	}
}

// hstring is a text for the API; free it with free().
type hstring uintptr

func newHString(s string) hstring {
	u, _ := syscall.UTF16FromString(s)
	var h uintptr
	pWindowsCreateString.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&h)))
	return hstring(h)
}

func (h hstring) free() { pWindowsDeleteString.Call(uintptr(h)) }

func windowsBuild() uint32 {
	v := struct {
		size, major, minor, build, platform uint32
		csd                                 [128]uint16
	}{}
	v.size = uint32(unsafe.Sizeof(v))
	pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	return v.build
}

// virtualPort is the port of Breath Shaper. All its calls but Send run on one thread of
// their own, and with a time limit: when the MIDI service of Windows is stuck, they never
// return.
type virtualPort struct {
	jobs  chan func()
	ready chan struct{} // closed when the API has been tried

	state  string // "ok", or why there is no port: "old", "missing", "error"
	detail string // for "error": what failed; for "ok": "preview" or nothing
	own    bool   // the API comes from Windows, not from the preview copy

	dll  *syscall.LazyDLL
	step atomic.Value // the call in progress, for the messages

	openMu sync.Mutex
	mu     sync.RWMutex // guards conn against Close during Send
	conn   *comObj
	device *comObj
	plugin *comObj
	sess   *comObj
}

var (
	vport     virtualPort
	vportOnce sync.Once
)

// getVirtualPort starts looking for the API the first time.
func getVirtualPort() *virtualPort {
	vportOnce.Do(func() {
		vport.jobs = make(chan func())
		vport.ready = make(chan struct{})
		vport.step.Store("")
		go vport.thread()
		go vport.probe()
	})
	return &vport
}

func (v *virtualPort) thread() {
	runtime.LockOSThread()
	pRoInitialize.Call(1) // multithreaded
	var cookie uintptr
	pCoIncrementMTAUsage.Call(uintptr(unsafe.Pointer(&cookie))) // Send comes from other threads
	for f := range v.jobs {
		f()
	}
}

// run runs f on the thread of the port and waits at most limit.
func (v *virtualPort) run(limit time.Duration, f func() error) error {
	res := make(chan error, 1)
	late := time.NewTimer(limit)
	defer late.Stop()
	select {
	case v.jobs <- func() { res <- f() }:
	case <-late.C:
		return fmt.Errorf("the MIDI service of Windows does not answer (%s)", v.step.Load())
	}
	select {
	case err := <-res:
		return err
	case <-late.C:
		return fmt.Errorf("the MIDI service of Windows does not answer (%s)", v.step.Load())
	}
}

func exeFile(name string) string {
	exe, err := os.Executable()
	if err != nil {
		return name
	}
	return filepath.Join(filepath.Dir(exe), name)
}

// virtualLog helps to understand a problem on somebody's computer: it writes only when
// an (empty) file virtual-port.log already exists next to the program.
func virtualLog(format string, args ...any) {
	f, err := os.OpenFile(exeFile("virtual-port.log"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, time.Now().Format("15:04:05.000 ")+format+"\r\n", args...)
}

func (v *virtualPort) at(step string) {
	v.step.Store(step)
	virtualLog("%s", step)
}

// factory gives the object that creates a class of the API or holds its functions.
func (v *virtualPort) factory(class string, iid *guid) (*comObj, error) {
	h := newHString(class)
	defer h.free()
	var out *comObj
	r, _, _ := pRoGetActivationFactory.Call(uintptr(h), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if int32(r) >= 0 && out != nil {
		return out, nil
	}
	if v.dll == nil {
		return nil, hresult(uint32(r))
	}
	p := v.dll.NewProc("DllGetActivationFactory")
	if err := p.Find(); err != nil {
		return nil, err
	}
	var f *comObj
	r, _, _ = p.Call(uintptr(h), uintptr(unsafe.Pointer(&f)))
	if int32(r) < 0 {
		return nil, hresult(uint32(r))
	}
	defer f.release()
	return f.query(iid)
}

// create makes an object of a class that needs no argument.
func (v *virtualPort) create(class string, iid *guid) (*comObj, error) {
	f, err := v.factory(class, &iidActivationFactory)
	if err != nil {
		return nil, err
	}
	defer f.release()
	var o *comObj
	if err := f.call(6, uintptr(unsafe.Pointer(&o))); err != nil {
		return nil, err
	}
	defer o.release()
	return o.query(iid)
}

// probe looks for the API and starts the MIDI service of Windows.
func (v *virtualPort) probe() {
	defer close(v.ready)
	build := windowsBuild()
	virtualLog("---- Breath Shaper %s, Windows build %d", Version, build)
	if build < virtualMinBuild {
		v.state = "old"
		return
	}
	marker := virtualMarker()
	if _, err := os.Stat(marker); err == nil {
		// The last try closed the program. Do without the port this time.
		os.Remove(marker)
		v.state, v.detail = "error", "the last start failed while creating the port; quit and start again to retry"
		virtualLog("%s", v.detail)
		return
	}
	err := v.guarded(15*time.Second, func() error {
		v.at("looking for the MIDI API")
		if file := exeFile(virtualDLL); fileExists(file) {
			v.dll = syscall.NewLazyDLL(file)
		}
		api, err := v.factory(nsMidi+"MidiApi", &iidApiStatics)
		if err != nil {
			if v.dll != nil {
				if e := v.dll.Load(); e != nil {
					return e
				}
				return err
			}
			return errNoAPI
		}
		defer api.release()
		v.at("MidiApi.EnsureServiceAvailable")
		var ok byte
		if err := api.call(6, uintptr(unsafe.Pointer(&ok))); err != nil {
			return err
		}
		if ok == 0 {
			return errors.New("the MIDI service of Windows did not start")
		}
		if api2, err := v.factory(nsMidi+"MidiApi", &iidApiStatics2); err == nil {
			var own byte
			api2.call(6, uintptr(unsafe.Pointer(&own)))
			v.own = own != 0
			api2.release()
		}
		m, err := v.factory(nsVirtual+"MidiVirtualDeviceManager", &iidManagerStatics)
		if err != nil {
			return err
		}
		defer m.release()
		v.at("MidiVirtualDeviceManager.IsTransportAvailable")
		ok = 0
		if err := m.call(6, uintptr(unsafe.Pointer(&ok))); err != nil {
			return err
		}
		if ok == 0 {
			return errors.New("this Windows cannot create MIDI ports")
		}
		return nil
	})
	switch {
	case err == nil:
		v.state = "ok"
		if !v.own {
			v.detail = "preview"
		}
		virtualLog("MIDI API ready, built into Windows: %v", v.own)
	case err == errNoAPI:
		v.state = "missing"
		virtualLog("no MIDI API in this Windows, and no %s next to the program", virtualDLL)
	default:
		v.state, v.detail = "error", err.Error()
		virtualLog("no MIDI API: %v", err)
	}
}

var errNoAPI = errors.New("no MIDI API")

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func virtualMarker() string {
	return filepath.Join(filepath.Dir(settingsPath()), "virtual-port.starting")
}

// guarded is run, with a file that stays behind if the call ends the whole program.
func (v *virtualPort) guarded(limit time.Duration, f func() error) error {
	m := virtualMarker()
	os.MkdirAll(filepath.Dir(m), 0o755)
	os.WriteFile(m, nil, 0o644)
	defer os.Remove(m)
	return v.run(limit, f)
}

// Available says whether the port can be offered ("ok", with "preview" when the API does
// not come from Windows itself), and otherwise why not.
func (v *virtualPort) Available(wait time.Duration) (state, detail string) {
	select {
	case <-v.ready:
		return v.state, v.detail
	case <-time.After(wait):
		return "wait", ""
	}
}

// Open creates the port if it does not exist yet, and says whether it just did.
func (v *virtualPort) Open() (created bool, err error) {
	v.openMu.Lock()
	defer v.openMu.Unlock()
	switch state, detail := v.Available(16 * time.Second); state {
	case "ok":
	case "old":
		return false, errors.New("the virtual output needs Windows 11 version 25H2 or later - use loopMIDI")
	case "missing":
		return false, fmt.Errorf("the virtual output needs the file %s next to the program", virtualDLL)
	default:
		return false, fmt.Errorf("no virtual output: %s", detail)
	}
	v.mu.RLock()
	open := v.conn != nil
	v.mu.RUnlock()
	if open {
		return false, nil
	}
	err = v.guarded(15*time.Second, v.open)
	if err != nil {
		virtualLog("failed at %q: %v", v.step.Load(), err)
		return false, fmt.Errorf("cannot create the virtual output: %w (%s)", err, v.step.Load())
	}
	return true, nil
}

func (v *virtualPort) open() (err error) {
	var sess, device, plugin, conn *comObj
	var used []*comObj // released at the end in every case
	defer func() {
		for _, o := range used {
			o.release()
		}
		if err != nil {
			v.tearDown(sess, conn, plugin, device)
		}
	}()
	keep := func(o *comObj, e error) *comObj {
		if e != nil && err == nil {
			err = e
		}
		if o != nil {
			used = append(used, o)
		}
		return o
	}
	do := func(e error) {
		if e != nil && err == nil {
			err = e
		}
	}

	v.at("describing the port")
	name, id := newHString(virtualName), newHString("BreathShaper")
	about, maker := newHString("Wind controller settings by Breath Shaper"), newHString("albruic")
	defer func() { name.free(); id.free(); about.free(); maker.free() }()

	info := keep(v.create(nsEnum+"MidiDeclaredEndpointInfo", &iidEndpointInfo))
	if err != nil {
		return err
	}
	do(info.call(8, uintptr(name)))
	do(info.call(10, uintptr(id)))
	do(info.call(12, 1)) // MIDI 1.0 protocol
	do(info.call(14, 0)) // no MIDI 2.0 protocol
	do(info.call(20, 1)) // fixed function blocks
	do(info.call(22, 1)) // one of them
	do(info.call(24, 1)) // version 1.1 of the MIDI 2.0 rules
	do(info.call(26, 1))

	identityMaker := keep(v.factory(nsEnum+"MidiDeclaredDeviceIdentity", &iidIdentityFactory))
	if err != nil {
		return err
	}
	var identity *comObj
	do(identityMaker.call(6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&identity))))
	keep(identity, nil)

	user := keep(v.create(nsEnum+"MidiEndpointUserSuppliedInfo", &iidUserInfo))
	if err != nil {
		return err
	}
	do(user.call(8, uintptr(name)))
	do(user.call(10, uintptr(about)))

	configMaker := keep(v.factory(nsVirtual+"MidiVirtualDeviceCreationConfig", &iidConfigFactory))
	if err != nil {
		return err
	}
	var config *comObj
	do(configMaker.call(8, uintptr(name), uintptr(about), uintptr(maker), uintptr(unsafe.Pointer(info)),
		uintptr(unsafe.Pointer(identity)), uintptr(unsafe.Pointer(user)), uintptr(unsafe.Pointer(&config))))
	keep(config, nil)
	if err != nil {
		return err
	}

	groupMaker := keep(v.factory(nsMidi+"MidiGroup", &iidGroupFactory))
	block := keep(v.create(nsEnum+"MidiFunctionBlock", &iidBlock))
	if err != nil {
		return err
	}
	var group *comObj
	do(groupMaker.call(6, 0, uintptr(unsafe.Pointer(&group))))
	keep(group, nil)
	do(block.call(8, 0)) // number
	do(block.call(10, uintptr(name)))
	do(block.call(12, 1)) // active
	do(block.call(14, 3)) // direction: both ways
	do(block.call(16, 3)) // shown as: both ways
	do(block.call(18, 2)) // a MIDI 1.0 port
	do(block.call(20, uintptr(unsafe.Pointer(group))))
	do(block.call(22, 1)) // one group
	var blocks *comObj
	do(config.call(21, uintptr(unsafe.Pointer(&blocks))))
	keep(blocks, nil)
	if err != nil {
		return err
	}
	do(blocks.call(13, uintptr(unsafe.Pointer(block)))) // IVector.Append

	sessions := keep(v.factory(nsMidi+"MidiSession", &iidSessionStatics))
	manager := keep(v.factory(nsVirtual+"MidiVirtualDeviceManager", &iidManagerStatics))
	if err != nil {
		return err
	}
	v.at("MidiSession.Create")
	if err = sessions.call(6, uintptr(name), uintptr(unsafe.Pointer(&sess))); err != nil {
		return err
	}
	if sess == nil {
		return errors.New("no answer")
	}
	v.at("MidiVirtualDeviceManager.CreateVirtualDevice")
	if err = manager.call(8, uintptr(unsafe.Pointer(config)), uintptr(unsafe.Pointer(&device))); err != nil {
		return err
	}
	if device == nil {
		return errors.New("refused by Windows")
	}
	if err = device.call(14, 1); err != nil { // SuppressHandledMessages
		return err
	}
	var end hstring
	if err = device.call(6, uintptr(unsafe.Pointer(&end))); err != nil {
		return err
	}
	defer end.free()
	v.at("MidiSession.CreateEndpointConnection")
	if err = sess.call(10, uintptr(end), uintptr(unsafe.Pointer(&conn))); err != nil {
		return err
	}
	if conn == nil {
		return errors.New("no answer")
	}
	v.at("MidiEndpointConnection.AddMessageProcessingPlugin")
	if plugin, err = device.query(&iidPlugin); err != nil {
		return err
	}
	var added int32
	if err = conn.call(10, uintptr(unsafe.Pointer(plugin)), uintptr(unsafe.Pointer(&added))); err != nil {
		return err
	}
	if added != 0 {
		return fmt.Errorf("answer %d", added)
	}
	v.at("MidiEndpointConnection.Open")
	var ok byte
	if err = conn.call(8, uintptr(unsafe.Pointer(&ok))); err != nil {
		return err
	}
	if ok == 0 {
		return errors.New("refused by Windows")
	}
	v.mu.Lock()
	v.sess, v.device, v.plugin, v.conn = sess, device, plugin, conn
	v.mu.Unlock()
	v.at("port created")
	return nil
}

// tearDown undoes open in reverse order. Windows removes the port when its program lets
// go of it properly; otherwise the MIDI service can stay stuck until the next restart.
func (v *virtualPort) tearDown(sess, conn, plugin, device *comObj) {
	if conn != nil && plugin != nil {
		v.at("closing: message plugin")
		var id guid
		if plugin.call(6, uintptr(unsafe.Pointer(&id))) == nil {
			conn.call(11, uintptr(unsafe.Pointer(&id)))
		}
	}
	if conn != nil && sess != nil {
		v.at("closing: connection")
		if src, err := conn.query(&iidSource); err == nil {
			var id guid
			if src.call(12, uintptr(unsafe.Pointer(&id))) == nil {
				sess.call(12, uintptr(unsafe.Pointer(&id)))
			}
			src.release()
		}
	}
	plugin.release()
	conn.release()
	device.release()
	if sess != nil {
		v.at("closing: session")
		if c, err := sess.query(&iidClosable); err == nil {
			c.call(6)
			c.release()
		}
		sess.release()
	}
	v.at("closed")
}

// Close removes the port, at the end of the program.
func (v *virtualPort) Close() {
	v.mu.Lock()
	sess, conn, plugin, device := v.sess, v.conn, v.plugin, v.device
	v.sess, v.conn, v.plugin, v.device = nil, nil, nil, nil
	v.mu.Unlock()
	if sess == nil {
		return
	}
	if err := v.run(4*time.Second, func() error { v.tearDown(sess, conn, plugin, device); return nil }); err != nil {
		virtualLog("%v", err)
	}
}

// umpWord packs a short MIDI message in the 32-bit form of the new API.
func umpWord(b []byte) (uint32, bool) {
	if len(b) == 0 || b[0] < 0x80 || b[0] == 0xF0 || b[0] == 0xF7 {
		return 0, false
	}
	kind := uint32(2) // channel message
	if b[0] >= 0xF0 {
		kind = 1 // system message
	}
	w := kind<<28 | uint32(b[0])<<16
	if len(b) > 1 {
		w |= uint32(b[1]&0x7F) << 8
	}
	if len(b) > 2 {
		w |= uint32(b[2] & 0x7F)
	}
	return w, true
}

func (v *virtualPort) Send(b []byte) {
	w, ok := umpWord(b)
	if !ok {
		return
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	if v.conn == nil {
		return
	}
	var now uint64
	pQueryPerfCounter.Call(uintptr(unsafe.Pointer(&now)))
	var res uint32
	if err := v.conn.call(15, uintptr(now), uintptr(w), uintptr(unsafe.Pointer(&res))); err != nil || res&0x80000000 == 0 {
		virtualLog("message %08X not sent: %v, answer %08X", w, err, res)
	}
}

// ownPort says whether a port of the list is the other side of our own port, which must
// not be offered: its Windows name says that a program made it.
func ownPort(name string, path string) bool {
	return strings.HasPrefix(name, virtualName) && strings.Contains(strings.ToLower(path), "midiu_app")
}
