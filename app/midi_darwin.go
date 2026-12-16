//go:build darwin

package main

/*
#cgo CFLAGS: -Wno-deprecated-declarations
#cgo LDFLAGS: -framework CoreMIDI -framework CoreFoundation
#include <CoreMIDI/CoreMIDI.h>
#include <stdint.h>

// Implemented in Go below (//export). Because this file uses //export, cgo
// compiles this preamble twice: every function here must stay static.
extern void bsMIDIRead(uintptr_t ref, unsigned char *data, int len);

// Read callback of the legacy MIDIInputPortCreate API (MIDI 1.0 byte stream).
// CoreMIDI calls it on its own high-priority thread, one call per packet list.
static void bs_read_proc(const MIDIPacketList *pl, void *readRef, void *srcRef) {
	const MIDIPacket *p = &pl->packet[0];
	for (UInt32 i = 0; i < pl->numPackets; i++) {
		bsMIDIRead((uintptr_t)readRef, (unsigned char *)p->data, (int)p->length);
		p = MIDIPacketNext(p);
	}
}

static CFStringRef bs_cfstr(const char *s) {
	return CFStringCreateWithCString(NULL, s, kCFStringEncodingUTF8);
}

// Writes the display name of an endpoint ("Device Port", or just "Port") as UTF-8.
static int bs_name(MIDIEndpointRef e, char *buf, int size) {
	CFStringRef s = NULL;
	buf[0] = 0;
	if (MIDIObjectGetStringProperty(e, kMIDIPropertyDisplayName, &s) != noErr || s == NULL) {
		if (MIDIObjectGetStringProperty(e, kMIDIPropertyName, &s) != noErr || s == NULL) return 0;
	}
	Boolean ok = CFStringGetCString(s, buf, size, kCFStringEncodingUTF8);
	CFRelease(s);
	return ok ? 1 : 0;
}

static OSStatus bs_client(MIDIClientRef *c) {
	CFStringRef n = bs_cfstr("Breath Shaper");
	OSStatus r = MIDIClientCreate(n, NULL, NULL, c);
	CFRelease(n);
	return r;
}

static void bs_timer(CFRunLoopTimerRef t, void *info) {}

// CoreMIDI updates this program's list of devices (plugged in, removed, renamed)
// through the run loop of the thread that created the client. Without a running
// run loop the list stays as it was at launch. Never returns.
static void bs_run_loop(void) {
	// A far-off timer keeps the run loop alive even if CoreMIDI added no source.
	CFRunLoopTimerRef t = CFRunLoopTimerCreate(NULL, CFAbsoluteTimeGetCurrent() + 1e9, 1e9, 0, 0, bs_timer, NULL);
	CFRunLoopAddTimer(CFRunLoopGetCurrent(), t, kCFRunLoopDefaultMode);
	for (;;) CFRunLoopRun();
}

// The session id travels to the callback as readRef (an integer, not a Go pointer).
static OSStatus bs_input_port(MIDIClientRef c, uintptr_t ref, MIDIPortRef *p) {
	CFStringRef n = bs_cfstr("Breath Shaper In");
	OSStatus r = MIDIInputPortCreate(c, n, bs_read_proc, (void *)ref, p);
	CFRelease(n);
	return r;
}

static OSStatus bs_output_port(MIDIClientRef c, MIDIPortRef *p) {
	CFStringRef n = bs_cfstr("Breath Shaper Out");
	OSStatus r = MIDIOutputPortCreate(c, n, p);
	CFRelease(n);
	return r;
}

// Virtual source: DAWs see it as a MIDI input named "Breath Shaper Out". A fixed
// unique ID lets them recognise it again after a restart (if another instance
// already uses the ID, CoreMIDI keeps a random one: harmless).
static OSStatus bs_virtual_source(MIDIClientRef c, MIDIEndpointRef *e) {
	CFStringRef n = bs_cfstr("Breath Shaper Out");
	OSStatus r = MIDISourceCreate(c, n, e);
	CFRelease(n);
	if (r == noErr) MIDIObjectSetIntegerProperty(*e, kMIDIPropertyUniqueID, 0x42536F75); // "BSou"
	return r;
}

// Sends one message now. A virtual source "receives" what it emits (MIDIReceived);
// a real destination is sent to through an output port (MIDISend).
static OSStatus bs_send(MIDIPortRef port, MIDIEndpointRef dst, int virtual, const unsigned char *data, int len) {
	Byte buf[256];
	MIDIPacketList *pl = (MIDIPacketList *)buf;
	MIDIPacket *p = MIDIPacketListInit(pl);
	p = MIDIPacketListAdd(pl, sizeof(buf), p, 0, (ByteCount)len, data);
	if (p == NULL) return -1;
	return virtual ? MIDIReceived(dst, pl) : MIDISend(port, dst, pl);
}
*/
import "C"

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

// VirtualOut is the output choice that creates a port other programs connect to.
const VirtualOut = "Breath Shaper (virtual output)"

type coreBackend struct{}

func newSystemBackend() Backend { return coreBackend{} }

// One CoreMIDI client for the whole program, created on its own OS thread that
// then runs a CFRunLoop (see bs_run_loop). Apple advises against disposing
// clients (the system does it when the program ends); ports and the virtual
// source are still created and disposed per session.
var (
	clientOnce sync.Once
	client     C.MIDIClientRef
	clientErr  error
)

func coreClient() (C.MIDIClientRef, error) {
	clientOnce.Do(func() {
		ready := make(chan struct{})
		go func() {
			runtime.LockOSThread() // this thread belongs to CoreMIDI from now on
			if r := C.bs_client(&client); r != C.noErr {
				clientErr = fmt.Errorf("cannot connect to CoreMIDI (error %d)", int(r))
				close(ready)
				return
			}
			close(ready)
			C.bs_run_loop()
		}()
		<-ready
	})
	return client, clientErr
}

type endpoint struct {
	name string
	ref  C.MIDIEndpointRef
}

// endpoints lists sources (src=true) or destinations, leaving out Breath
// Shaper's own ports so it cannot be connected to itself.
func endpoints(src bool) []endpoint {
	var n C.ItemCount
	if src {
		n = C.MIDIGetNumberOfSources()
	} else {
		n = C.MIDIGetNumberOfDestinations()
	}
	var eps []endpoint
	buf := make([]byte, 512)
	for i := C.ItemCount(0); i < n; i++ {
		var e C.MIDIEndpointRef
		if src {
			e = C.MIDIGetSource(i)
		} else {
			e = C.MIDIGetDestination(i)
		}
		if e == 0 {
			continue
		}
		name := fmt.Sprintf("MIDI port %d", int(i)+1)
		if C.bs_name(e, (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf))) != 0 {
			name = C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
		}
		if strings.HasPrefix(name, "Breath Shaper") {
			continue
		}
		eps = append(eps, endpoint{name, e})
	}
	names := make([]string, len(eps))
	for i, e := range eps {
		names[i] = e.name
	}
	for i, n := range uniqueNames(names) {
		eps[i].name = n
	}
	return eps
}

func epNames(eps []endpoint) []string {
	out := make([]string, len(eps))
	for i, e := range eps {
		out[i] = e.name
	}
	return out
}

func (coreBackend) Ports() ([]string, []string, error) {
	// The client (and its run loop) must exist for the device list to be current.
	if _, err := coreClient(); err != nil {
		return nil, nil, err
	}
	return epNames(endpoints(true)), append([]string{VirtualOut}, epNames(endpoints(false))...), nil
}

// Sessions by id, for the read callback (cgo cannot hand Go pointers to C to keep).
var (
	sessMu   sync.Mutex
	sessions         = map[uintptr]*coreSession{}
	nextID   uintptr = 1
)

type coreSession struct {
	id      uintptr
	recv    func([]byte)
	inPort  C.MIDIPortRef
	src     C.MIDIEndpointRef // input source we listen to
	outPort C.MIDIPortRef     // real destination only
	dst     C.MIDIEndpointRef // virtual source or real destination
	virtual bool
	parser  midiParser // used only on the CoreMIDI read thread

	// rmu is held (read) while a message is delivered to recv, and taken by Close,
	// so recv is never called after Close returns. smu guards Send. Close takes
	// rmu then smu, the same order as recv -> Processor -> Send: no deadlock.
	rmu    sync.RWMutex
	smu    sync.Mutex
	closed bool
	once   sync.Once
}

//export bsMIDIRead
func bsMIDIRead(ref C.uintptr_t, data *C.uchar, n C.int) {
	sessMu.Lock()
	s := sessions[uintptr(ref)]
	sessMu.Unlock()
	if s == nil || n <= 0 {
		return
	}
	// The packet memory belongs to CoreMIDI: the parser copies each message.
	b := unsafe.Slice((*byte)(unsafe.Pointer(data)), int(n))
	s.rmu.RLock()
	defer s.rmu.RUnlock()
	if !s.closed {
		s.parser.feed(b, s.recv)
	}
}

func (coreBackend) Open(in, out string, recv func([]byte)) (Session, error) {
	c, err := coreClient()
	if err != nil {
		return nil, err
	}
	srcs := endpoints(true)
	i := indexOf(epNames(srcs), in)
	if i < 0 {
		return nil, fmt.Errorf("input port not found: %s", in)
	}
	s := &coreSession{recv: recv, src: srcs[i].ref}
	if out == VirtualOut {
		if r := C.bs_virtual_source(c, &s.dst); r != C.noErr {
			return nil, fmt.Errorf("cannot create the virtual output (error %d)", int(r))
		}
		s.virtual = true
	} else {
		dsts := endpoints(false)
		j := indexOf(epNames(dsts), out)
		if j < 0 {
			return nil, fmt.Errorf("output port not found: %s", out)
		}
		if r := C.bs_output_port(c, &s.outPort); r != C.noErr {
			return nil, fmt.Errorf("cannot create an output port (error %d)", int(r))
		}
		s.dst = dsts[j].ref
	}

	sessMu.Lock()
	s.id = nextID
	nextID++
	sessions[s.id] = s
	sessMu.Unlock()
	if r := C.bs_input_port(c, C.uintptr_t(s.id), &s.inPort); r != C.noErr {
		s.Close()
		return nil, fmt.Errorf("cannot create an input port (error %d)", int(r))
	}
	if r := C.MIDIPortConnectSource(s.inPort, s.src, nil); r != C.noErr {
		s.Close()
		return nil, fmt.Errorf("cannot connect from %s (error %d)", in, int(r))
	}
	return s, nil
}

func (s *coreSession) Send(b []byte) {
	if len(b) == 0 {
		return
	}
	s.smu.Lock()
	defer s.smu.Unlock()
	if s.closed {
		return
	}
	s.send(b)
}

func (s *coreSession) send(b []byte) {
	virt := C.int(0)
	if s.virtual {
		virt = 1
	}
	C.bs_send(s.outPort, s.dst, virt, (*C.uchar)(unsafe.Pointer(&b[0])), C.int(len(b)))
}

func (s *coreSession) Close() {
	s.once.Do(func() {
		s.rmu.Lock()
		s.smu.Lock()
		s.closed = true
		// All Notes Off on every channel, like midiOutReset on Windows, so a note
		// held while stopping does not hang in the DAW.
		if s.dst != 0 {
			for ch := byte(0); ch < 16; ch++ {
				s.send([]byte{0xB0 | ch, 123, 0})
			}
		}
		s.smu.Unlock()
		s.rmu.Unlock()
		// Dispose outside the locks: CoreMIDI may wait for a read callback in progress.
		if s.inPort != 0 {
			C.MIDIPortDisconnectSource(s.inPort, s.src)
			C.MIDIPortDispose(s.inPort)
		}
		if s.virtual && s.dst != 0 {
			C.MIDIEndpointDispose(s.dst)
		}
		if s.outPort != 0 {
			C.MIDIPortDispose(s.outPort)
		}
		sessMu.Lock()
		delete(sessions, s.id)
		sessMu.Unlock()
	})
}

// midiParser splits CoreMIDI packets into single MIDI 1.0 messages. A SysEx can
// span several packets, so its state is kept between calls; SysEx is dropped.
// Realtime bytes (0xF8-0xFF) may appear anywhere and are passed on their own.
type midiParser struct{ inSysex bool }

func (p *midiParser) feed(b []byte, recv func([]byte)) {
	for len(b) > 0 {
		c := b[0]
		switch {
		case c >= 0xF8: // realtime
			recv([]byte{c})
			b = b[1:]
			continue
		case c == 0xF0:
			p.inSysex = true
			b = b[1:]
			continue
		case c == 0xF7:
			p.inSysex = false
			b = b[1:]
			continue
		case c < 0x80: // SysEx data, or a stray data byte
			b = b[1:]
			continue
		}
		p.inSysex = false // any other status byte ends an unterminated SysEx
		l := msgLen(c)
		if l > len(b) {
			return // incomplete message: CoreMIDI does not split these
		}
		ok := true
		for _, d := range b[1:l] {
			if d >= 0x80 {
				ok = false
			}
		}
		if !ok { // broken message: resync on the next status byte
			b = b[1:]
			continue
		}
		m := make([]byte, l)
		copy(m, b[:l])
		recv(m)
		b = b[l:]
	}
}
