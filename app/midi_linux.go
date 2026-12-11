//go:build linux

package main

/*
#cgo LDFLAGS: -lasound
#include <alsa/asoundlib.h>
#include <poll.h>
#include <stdlib.h>
#include <string.h>

// Lists readable (caps=1) or writable (caps=2) ports of other clients as
// "client:port\tClient name: Port name\n" into buf.
static int bs_list(snd_seq_t *seq, int want, char *buf, int size) {
	snd_seq_client_info_t *ci; snd_seq_port_info_t *pi;
	snd_seq_client_info_alloca(&ci); snd_seq_port_info_alloca(&pi);
	int self = snd_seq_client_id(seq), used = 0;
	buf[0] = 0;
	snd_seq_client_info_set_client(ci, -1);
	while (snd_seq_query_next_client(seq, ci) >= 0) {
		int c = snd_seq_client_info_get_client(ci);
		if (c == self || c == 0) continue; // skip ourselves and "System"
		snd_seq_port_info_set_client(pi, c);
		snd_seq_port_info_set_port(pi, -1);
		while (snd_seq_query_next_port(seq, pi) >= 0) {
			unsigned int cap = snd_seq_port_info_get_capability(pi);
			if (cap & SND_SEQ_PORT_CAP_NO_EXPORT) continue;
			int ok = want == 1 ? ((cap & SND_SEQ_PORT_CAP_READ) && (cap & SND_SEQ_PORT_CAP_SUBS_READ))
			                   : ((cap & SND_SEQ_PORT_CAP_WRITE) && (cap & SND_SEQ_PORT_CAP_SUBS_WRITE));
			if (!ok) continue;
			used += snprintf(buf + used, size - used, "%d:%d\t%s: %s\n", c,
				snd_seq_port_info_get_port(pi), snd_seq_client_info_get_name(ci),
				snd_seq_port_info_get_name(pi));
			if (used >= size - 1) return used;
		}
	}
	return used;
}

// Waits up to timeout_ms for one event and decodes it to raw MIDI bytes.
// Returns the number of bytes, 0 on timeout or an event without MIDI bytes.
static int bs_read(snd_seq_t *seq, snd_midi_event_t *dec, unsigned char *buf, int size, int timeout_ms) {
	if (snd_seq_event_input_pending(seq, 1) == 0) {
		int n = snd_seq_poll_descriptors_count(seq, POLLIN);
		struct pollfd fds[8];
		if (n > 8) n = 8;
		snd_seq_poll_descriptors(seq, fds, n, POLLIN);
		if (poll(fds, n, timeout_ms) <= 0) return 0;
	}
	snd_seq_event_t *ev = NULL;
	if (snd_seq_event_input(seq, &ev) < 0 || ev == NULL) return 0;
	long r = snd_midi_event_decode(dec, buf, size, ev);
	return r > 0 ? (int)r : 0;
}

static int bs_send(snd_seq_t *seq, snd_midi_event_t *enc, int port, unsigned char *buf, int len) {
	snd_seq_event_t ev;
	snd_seq_ev_clear(&ev);
	snd_midi_event_reset_encode(enc);
	if (snd_midi_event_encode(enc, buf, len, &ev) <= 0 || ev.type == SND_SEQ_EVENT_NONE) return -1;
	snd_seq_ev_set_source(&ev, port);
	snd_seq_ev_set_subs(&ev);
	snd_seq_ev_set_direct(&ev);
	snd_seq_event_output_direct(seq, &ev);
	return 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"unsafe"
)

// VirtualOut is the output choice that creates a port other programs connect to.
const VirtualOut = "Breath Shaper (virtual output)"

type alsaBackend struct{}

func newSystemBackend() Backend { return alsaBackend{} }

type alsaPort struct {
	name         string
	client, port int
}

func alsaOpenSeq(name string) (*C.snd_seq_t, error) {
	var seq *C.snd_seq_t
	dev := C.CString("default")
	defer C.free(unsafe.Pointer(dev))
	if C.snd_seq_open(&seq, dev, C.SND_SEQ_OPEN_DUPLEX, 0) < 0 {
		return nil, errors.New("cannot open the ALSA sequencer (is the snd-seq module loaded?)")
	}
	cn := C.CString(name)
	C.snd_seq_set_client_name(seq, cn)
	C.free(unsafe.Pointer(cn))
	return seq, nil
}

func alsaList(seq *C.snd_seq_t, want int) []alsaPort {
	buf := make([]byte, 16384)
	n := C.bs_list(seq, C.int(want), (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf)))
	var ports []alsaPort
	for _, line := range strings.Split(string(buf[:int(n)]), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		var p alsaPort
		fmt.Sscanf(parts[0], "%d:%d", &p.client, &p.port)
		p.name = fmt.Sprintf("%s [%s]", parts[1], parts[0])
		ports = append(ports, p)
	}
	return ports
}

func names(ps []alsaPort) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.name
	}
	return out
}

func (alsaBackend) Ports() ([]string, []string, error) {
	seq, err := alsaOpenSeq("Breath Shaper (scan)")
	if err != nil {
		return nil, nil, err
	}
	defer C.snd_seq_close(seq)
	ins := names(alsaList(seq, 1))
	var outs []string
	for _, n := range names(alsaList(seq, 2)) {
		if !strings.HasPrefix(n, "Breath Shaper") {
			outs = append(outs, n)
		}
	}
	var filtered []string
	for _, n := range ins {
		if !strings.HasPrefix(n, "Breath Shaper") {
			filtered = append(filtered, n)
		}
	}
	return filtered, append([]string{VirtualOut}, outs...), nil
}

type alsaSession struct {
	seq           *C.snd_seq_t
	dec, enc      *C.snd_midi_event_t
	inPort, outPt C.int
	mu            sync.Mutex
	stop          chan struct{}
	stopped       chan struct{}
	once          sync.Once
}

func (alsaBackend) Open(in, out string, recv func([]byte)) (Session, error) {
	seq, err := alsaOpenSeq("Breath Shaper")
	if err != nil {
		return nil, err
	}
	s := &alsaSession{seq: seq, stop: make(chan struct{}), stopped: make(chan struct{})}
	fail := func(e error) (Session, error) { C.snd_seq_close(seq); return nil, e }

	inName, outName := C.CString("Breath Shaper In"), C.CString("Breath Shaper Out")
	defer C.free(unsafe.Pointer(inName))
	defer C.free(unsafe.Pointer(outName))
	s.inPort = C.snd_seq_create_simple_port(seq, inName,
		C.SND_SEQ_PORT_CAP_WRITE|C.SND_SEQ_PORT_CAP_SUBS_WRITE,
		C.SND_SEQ_PORT_TYPE_MIDI_GENERIC|C.SND_SEQ_PORT_TYPE_APPLICATION)
	s.outPt = C.snd_seq_create_simple_port(seq, outName,
		C.SND_SEQ_PORT_CAP_READ|C.SND_SEQ_PORT_CAP_SUBS_READ,
		C.SND_SEQ_PORT_TYPE_MIDI_GENERIC|C.SND_SEQ_PORT_TYPE_APPLICATION)
	if s.inPort < 0 || s.outPt < 0 {
		return fail(errors.New("cannot create ALSA ports"))
	}
	srcs := alsaList(seq, 1)
	i := indexOf(names(srcs), in)
	if i < 0 {
		return fail(fmt.Errorf("input port not found: %s", in))
	}
	if C.snd_seq_connect_from(seq, s.inPort, C.int(srcs[i].client), C.int(srcs[i].port)) < 0 {
		return fail(fmt.Errorf("cannot connect from %s", in))
	}
	if out != VirtualOut {
		dsts := alsaList(seq, 2)
		j := indexOf(names(dsts), out)
		if j < 0 {
			return fail(fmt.Errorf("output port not found: %s", out))
		}
		if C.snd_seq_connect_to(seq, s.outPt, C.int(dsts[j].client), C.int(dsts[j].port)) < 0 {
			return fail(fmt.Errorf("cannot connect to %s", out))
		}
	}
	C.snd_midi_event_new(256, &s.dec)
	C.snd_midi_event_new(256, &s.enc)
	C.snd_midi_event_no_status(s.dec, 1) // always write the status byte
	go func() {
		defer close(s.stopped)
		buf := make([]byte, 256)
		for {
			select {
			case <-s.stop:
				return
			default:
			}
			n := C.bs_read(seq, s.dec, (*C.uchar)(unsafe.Pointer(&buf[0])), C.int(len(buf)), 100)
			if n > 0 {
				b := buf[:int(n)]
				// split possible multiple messages
				for len(b) > 0 {
					l := msgLen(b[0])
					if b[0] == 0xF0 { // SysEx: not handled
						break
					}
					if l > len(b) {
						break
					}
					m := make([]byte, l)
					copy(m, b[:l])
					recv(m)
					b = b[l:]
				}
			}
		}
	}()
	return s, nil
}

func (s *alsaSession) Send(b []byte) {
	if len(b) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.stopped:
		return
	default:
	}
	C.bs_send(s.seq, s.enc, s.outPt, (*C.uchar)(unsafe.Pointer(&b[0])), C.int(len(b)))
}

func (s *alsaSession) Close() {
	s.once.Do(func() {
		close(s.stop)
		<-s.stopped
		s.mu.Lock()
		C.snd_midi_event_free(s.dec)
		C.snd_midi_event_free(s.enc)
		C.snd_seq_close(s.seq)
		s.mu.Unlock()
	})
}
