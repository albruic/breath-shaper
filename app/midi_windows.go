//go:build windows

package main

import (
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Windows MIDI through winmm (works with loopMIDI and with the loopback ports of
// Windows MIDI Services on Windows 11). The port that Breath Shaper creates itself is in
// midi_windows_virtual.go.

// VirtualOut is the output choice that creates a port other programs connect to.
const VirtualOut = "Breath Shaper (virtual output)"

var (
	winmm               = syscall.NewLazyDLL("winmm.dll")
	pMidiInGetNumDevs   = winmm.NewProc("midiInGetNumDevs")
	pMidiInGetDevCapsW  = winmm.NewProc("midiInGetDevCapsW")
	pMidiInOpen         = winmm.NewProc("midiInOpen")
	pMidiInStart        = winmm.NewProc("midiInStart")
	pMidiInStop         = winmm.NewProc("midiInStop")
	pMidiInReset        = winmm.NewProc("midiInReset")
	pMidiInClose        = winmm.NewProc("midiInClose")
	pMidiInMessage      = winmm.NewProc("midiInMessage")
	pMidiOutMessage     = winmm.NewProc("midiOutMessage")
	pMidiOutGetNumDevs  = winmm.NewProc("midiOutGetNumDevs")
	pMidiOutGetDevCapsW = winmm.NewProc("midiOutGetDevCapsW")
	pMidiOutOpen        = winmm.NewProc("midiOutOpen")
	pMidiOutShortMsg    = winmm.NewProc("midiOutShortMsg")
	pMidiOutReset       = winmm.NewProc("midiOutReset")
	pMidiOutClose       = winmm.NewProc("midiOutClose")
)

const (
	callbackFunction = 0x00030000
	mimData          = 0x3C3

	drvQueryDeviceInterface     = 0x80C
	drvQueryDeviceInterfaceSize = 0x80D
)

// portPath gives the identifier that Windows uses for a port, which says what made it.
func portPath(message *syscall.LazyProc, port uintptr) string {
	var size uint32
	if r, _, _ := message.Call(port, drvQueryDeviceInterfaceSize, uintptr(unsafe.Pointer(&size)), 0); r != 0 || size < 2 || size > 4096 {
		return ""
	}
	buf := make([]uint16, size/2+1)
	if r, _, _ := message.Call(port, drvQueryDeviceInterface, uintptr(unsafe.Pointer(&buf[0])), uintptr(size)); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type midiInCaps struct {
	Mid, Pid      uint16
	DriverVersion uint32
	Pname         [32]uint16
	Support       uint32
}

type midiOutCaps struct {
	Mid, Pid      uint16
	DriverVersion uint32
	Pname         [32]uint16
	Technology    uint16
	Voices        uint16
	Notes         uint16
	ChannelMask   uint16
	Support       uint32
}

type winBackend struct{}

func newSystemBackend() Backend {
	getVirtualPort() // starts looking for the MIDI API of Windows 11
	return winBackend{}
}

// Virtual says whether Breath Shaper can create its own port here, and otherwise why not.
func (winBackend) Virtual() (state, detail string) {
	return getVirtualPort().Available(time.Second)
}

// Quit removes the port of Breath Shaper.
func (winBackend) Quit() { getVirtualPort().Close() }

func (b winBackend) Ports() ([]string, []string, error) {
	ins, _, outs, _ := winPorts()
	ins = append(ins, bluetooth.ports()...)
	if state, _ := b.Virtual(); state == "ok" {
		outs = append([]string{VirtualOut}, outs...)
	}
	return ins, outs, nil
}

// winPorts lists the ports of Windows without our own one: names and winmm numbers.
func winPorts() (ins []string, inIDs []uintptr, outs []string, outIDs []uintptr) {
	n, _, _ := pMidiInGetNumDevs.Call()
	for i := uintptr(0); i < n; i++ {
		var c midiInCaps
		if r, _, _ := pMidiInGetDevCapsW.Call(i, uintptr(unsafe.Pointer(&c)), unsafe.Sizeof(c)); r == 0 {
			name := syscall.UTF16ToString(c.Pname[:])
			if ownPort(name, portPath(pMidiInMessage, i)) {
				continue
			}
			ins = append(ins, name)
		} else {
			ins = append(ins, fmt.Sprintf("MIDI input %d", i))
		}
		inIDs = append(inIDs, i)
	}
	n, _, _ = pMidiOutGetNumDevs.Call()
	for i := uintptr(0); i < n; i++ {
		var c midiOutCaps
		if r, _, _ := pMidiOutGetDevCapsW.Call(i, uintptr(unsafe.Pointer(&c)), unsafe.Sizeof(c)); r == 0 {
			name := syscall.UTF16ToString(c.Pname[:])
			if ownPort(name, portPath(pMidiOutMessage, i)) {
				continue
			}
			outs = append(outs, name)
		} else {
			outs = append(outs, fmt.Sprintf("MIDI output %d", i))
		}
		outIDs = append(outIDs, i)
	}
	return uniqueNames(ins), inIDs, uniqueNames(outs), outIDs
}

// One callback for the whole program (callbacks made by NewCallback are never freed).
var (
	cbOnce    sync.Once
	cbPtr     uintptr
	cbMu      sync.RWMutex
	cbTargets = map[uintptr]chan winMessage{}
)

// winMessage is what Windows says about an open input: its kind and, for mimData, the
// MIDI message.
type winMessage struct{ kind, data uint32 }

func midiInProc(h, msg, inst, p1, p2 uintptr) uintptr {
	cbMu.RLock()
	ch := cbTargets[inst]
	cbMu.RUnlock()
	if ch != nil {
		select {
		case ch <- winMessage{uint32(msg), uint32(p1)}:
		default: // queue full: drop rather than block the MIDI driver
		}
	}
	return 0
}

// winOutput sends to a port of Windows, or to our own one.
type winOutput struct {
	handle  uintptr
	virtual *virtualPort // instead of handle
}

func openOutput(name string) (*winOutput, error) {
	if name == VirtualOut {
		v := getVirtualPort()
		created, err := v.Open()
		if err != nil {
			return nil, err
		}
		if created {
			time.Sleep(700 * time.Millisecond) // until Windows has numbered the ports again
		}
		return &winOutput{virtual: v}, nil
	}
	_, _, outs, ids := winPorts()
	i := indexOf(outs, name)
	if i < 0 {
		return nil, fmt.Errorf("output port not found: %s", name)
	}
	o := &winOutput{}
	if r, _, _ := pMidiOutOpen.Call(uintptr(unsafe.Pointer(&o.handle)), ids[i], 0, 0, 0); r != 0 {
		return nil, fmt.Errorf("cannot open output %q (error %d) - is another program using it?", name, r)
	}
	return o, nil
}

func (o *winOutput) Send(b []byte) {
	if len(b) == 0 {
		return
	}
	if o.virtual != nil {
		o.virtual.Send(b)
		return
	}
	var m uint32
	for i := 0; i < len(b) && i < 3; i++ {
		m |= uint32(b[i]) << (8 * i)
	}
	pMidiOutShortMsg.Call(o.handle, uintptr(m))
}

func (o *winOutput) Close() {
	if o.virtual == nil { // our own port stays until the program ends
		pMidiOutReset.Call(o.handle)
		pMidiOutClose.Call(o.handle)
	}
}

// bleSession plays from a Bluetooth instrument.
type bleSession struct {
	*winOutput
	in   *bleInput
	once sync.Once
}

// Link says whether the instrument is there: "" yes, or what is being done about it.
func (s *bleSession) Link() string { return s.in.Link() }

func (s *bleSession) Close() {
	s.once.Do(func() { s.in.Close(); s.winOutput.Close() })
}

// winSession plays from a port of Windows.
type winSession struct {
	*winOutput
	hin  uintptr
	key  uintptr
	q    chan winMessage
	done chan struct{}
	once sync.Once
}

var nextKey uintptr = 1

func (winBackend) Open(in, out string, recv func([]byte)) (Session, error) {
	// The output first, so that the DAW finds our port even while the instrument is away.
	output, err := openOutput(out)
	if err != nil {
		return nil, err
	}
	if d, ok := bluetooth.find(in); ok {
		return &bleSession{winOutput: output, in: newBleInput(d, recv)}, nil
	}
	s, err := openPort(in, output, recv)
	if err != nil {
		output.Close()
		return nil, err
	}
	return s, nil
}

func openPort(in string, output *winOutput, recv func([]byte)) (*winSession, error) {
	ins, ids, _, _ := winPorts()
	i := indexOf(ins, in)
	if i < 0 {
		return nil, fmt.Errorf("input port not found: %s", in)
	}
	cbOnce.Do(func() { cbPtr = syscall.NewCallback(midiInProc) })
	s := &winSession{winOutput: output, q: make(chan winMessage, 4096), done: make(chan struct{})}
	cbMu.Lock()
	s.key = nextKey
	nextKey++
	cbTargets[s.key] = s.q
	cbMu.Unlock()
	if r := s.openInput(in, ins, ids, i); r != 0 {
		cbMu.Lock()
		delete(cbTargets, s.key)
		cbMu.Unlock()
		return nil, fmt.Errorf("cannot open input %q (error %d) - close it in your DAW (or use a Windows version where ports can be shared)", in, r)
	}
	go func() {
		seen := 0
		for {
			select {
			case <-s.done:
				return
			case w := <-s.q:
				if seen < 40 { // enough to understand a problem
					seen++
					virtualLog("input: kind %03X, message %06X", w.kind, w.data)
				}
				if w.kind != mimData {
					continue
				}
				m := w.data
				st := byte(m)
				b := []byte{st, byte(m >> 8), byte(m >> 16)}
				recv(b[:msgLen(st)])
			}
		}
	}()
	r, _, _ := pMidiInStart.Call(s.hin)
	virtualLog("input started: %d", r)
	return s, nil
}

// openInput opens a port and checks that it is the right one. Windows numbers the ports
// again when one appears, and our own port may just have been created: the number of the
// instrument can change between the list and the opening.
func (s *winSession) openInput(name string, ins []string, ids []uintptr, i int) (r uintptr) {
	for try := 0; ; try++ {
		want := portPath(pMidiInMessage, ids[i])
		for k, n := range ins {
			virtualLog("input %d %q %s", ids[k], n, portPath(pMidiInMessage, ids[k]))
		}
		r, _, _ = pMidiInOpen.Call(uintptr(unsafe.Pointer(&s.hin)), ids[i], cbPtr, s.key, callbackFunction)
		if r != 0 {
			virtualLog("opening %d: error %d", ids[i], r)
			return r
		}
		got := portPath(pMidiInMessage, s.hin)
		virtualLog("opened %d, wanted %s, got %s", ids[i], want, got)
		if want == got || got == "" || try == 3 {
			return 0
		}
		pMidiInClose.Call(s.hin)
		time.Sleep(300 * time.Millisecond)
		ins, ids, _, _ = winPorts()
		if i = indexOf(ins, name); i < 0 {
			return 2 // no such port
		}
	}
}

func (s *winSession) Close() {
	s.once.Do(func() {
		pMidiInStop.Call(s.hin)
		pMidiInReset.Call(s.hin)
		pMidiInClose.Call(s.hin)
		cbMu.Lock()
		delete(cbTargets, s.key)
		cbMu.Unlock()
		close(s.done)
		s.winOutput.Close()
	})
}
