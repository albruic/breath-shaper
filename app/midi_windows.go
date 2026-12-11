//go:build windows

package main

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

// Windows MIDI through winmm (works with loopMIDI and with the loopback ports of
// Windows MIDI Services on Windows 11).

var (
	winmm               = syscall.NewLazyDLL("winmm.dll")
	pMidiInGetNumDevs   = winmm.NewProc("midiInGetNumDevs")
	pMidiInGetDevCapsW  = winmm.NewProc("midiInGetDevCapsW")
	pMidiInOpen         = winmm.NewProc("midiInOpen")
	pMidiInStart        = winmm.NewProc("midiInStart")
	pMidiInStop         = winmm.NewProc("midiInStop")
	pMidiInReset        = winmm.NewProc("midiInReset")
	pMidiInClose        = winmm.NewProc("midiInClose")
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
)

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

func newSystemBackend() Backend { return winBackend{} }

func (winBackend) Ports() ([]string, []string, error) {
	var ins, outs []string
	n, _, _ := pMidiInGetNumDevs.Call()
	for i := uintptr(0); i < n; i++ {
		var c midiInCaps
		if r, _, _ := pMidiInGetDevCapsW.Call(i, uintptr(unsafe.Pointer(&c)), unsafe.Sizeof(c)); r == 0 {
			ins = append(ins, syscall.UTF16ToString(c.Pname[:]))
		} else {
			ins = append(ins, fmt.Sprintf("MIDI input %d", i))
		}
	}
	n, _, _ = pMidiOutGetNumDevs.Call()
	for i := uintptr(0); i < n; i++ {
		var c midiOutCaps
		if r, _, _ := pMidiOutGetDevCapsW.Call(i, uintptr(unsafe.Pointer(&c)), unsafe.Sizeof(c)); r == 0 {
			outs = append(outs, syscall.UTF16ToString(c.Pname[:]))
		} else {
			outs = append(outs, fmt.Sprintf("MIDI output %d", i))
		}
	}
	return uniqueNames(ins), uniqueNames(outs), nil
}

// One callback for the whole program (callbacks made by NewCallback are never freed).
var (
	cbOnce    sync.Once
	cbPtr     uintptr
	cbMu      sync.RWMutex
	cbTargets = map[uintptr]chan uint32{}
)

func midiInProc(h, msg, inst, p1, p2 uintptr) uintptr {
	if msg == mimData {
		cbMu.RLock()
		ch := cbTargets[inst]
		cbMu.RUnlock()
		if ch != nil {
			select {
			case ch <- uint32(p1):
			default: // queue full: drop rather than block the MIDI driver
			}
		}
	}
	return 0
}

type winSession struct {
	hin, hout uintptr
	key       uintptr
	q         chan uint32
	done      chan struct{}
	once      sync.Once
}

var nextKey uintptr = 1

func (winBackend) Open(in, out string, recv func([]byte)) (Session, error) {
	ins, outs, _ := winBackend{}.Ports()
	ii, oi := indexOf(ins, in), indexOf(outs, out)
	if ii < 0 {
		return nil, fmt.Errorf("input port not found: %s", in)
	}
	if oi < 0 {
		return nil, fmt.Errorf("output port not found: %s", out)
	}
	cbOnce.Do(func() { cbPtr = syscall.NewCallback(midiInProc) })
	s := &winSession{q: make(chan uint32, 4096), done: make(chan struct{})}

	if r, _, _ := pMidiOutOpen.Call(uintptr(unsafe.Pointer(&s.hout)), uintptr(oi), 0, 0, 0); r != 0 {
		return nil, fmt.Errorf("cannot open output %q (error %d) - is another program using it?", out, r)
	}
	cbMu.Lock()
	s.key = nextKey
	nextKey++
	cbTargets[s.key] = s.q
	cbMu.Unlock()
	if r, _, _ := pMidiInOpen.Call(uintptr(unsafe.Pointer(&s.hin)), uintptr(ii), cbPtr, s.key, callbackFunction); r != 0 {
		pMidiOutClose.Call(s.hout)
		cbMu.Lock()
		delete(cbTargets, s.key)
		cbMu.Unlock()
		return nil, fmt.Errorf("cannot open input %q (error %d) - close it in your DAW (or use a Windows version where ports can be shared)", in, r)
	}
	go func() {
		for {
			select {
			case <-s.done:
				return
			case m := <-s.q:
				st := byte(m)
				b := []byte{st, byte(m >> 8), byte(m >> 16)}
				recv(b[:msgLen(st)])
			}
		}
	}()
	pMidiInStart.Call(s.hin)
	return s, nil
}

func (s *winSession) Send(b []byte) {
	if len(b) == 0 {
		return
	}
	var m uint32
	for i := 0; i < len(b) && i < 3; i++ {
		m |= uint32(b[i]) << (8 * i)
	}
	pMidiOutShortMsg.Call(s.hout, uintptr(m))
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
		pMidiOutReset.Call(s.hout)
		pMidiOutClose.Call(s.hout)
	})
}
