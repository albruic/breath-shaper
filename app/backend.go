package main

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// Backend is the MIDI system of one OS.
type Backend interface {
	Ports() (inputs, outputs []string, err error)
	// Open connects input and output. recv is called with each complete MIDI message.
	Open(in, out string, recv func([]byte)) (Session, error)
}

type Session interface {
	Send(b []byte)
	Close()
}

// uniqueNames adds " #2", " #3"... to repeated names so each port can be told apart.
func uniqueNames(names []string) []string {
	seen := map[string]int{}
	out := make([]string, len(names))
	for i, n := range names {
		seen[n]++
		if seen[n] > 1 {
			out[i] = fmt.Sprintf("%s #%d", n, seen[n])
		} else {
			out[i] = n
		}
	}
	return out
}

func indexOf(list []string, name string) int {
	for i, n := range list {
		if n == name {
			return i
		}
	}
	// Fall back on the name without its " [client:port]" or " #n" suffix.
	base := func(s string) string {
		if i := strings.LastIndex(s, " ["); i > 0 {
			s = s[:i]
		}
		if i := strings.LastIndex(s, " #"); i > 0 {
			s = s[:i]
		}
		return s
	}
	for i, n := range list {
		if base(n) == base(name) {
			return i
		}
	}
	return -1
}

// ---------------------------------------------------------------------------
// Demo backend (-demo): plays breath swells and notes, for trying the window
// without a controller.
// ---------------------------------------------------------------------------
type demoBackend struct{}

func (demoBackend) Ports() ([]string, []string, error) {
	return []string{"Demo wind controller"}, []string{"Demo output"}, nil
}

type demoSession struct {
	stop chan struct{}
	once sync.Once
}

func (demoBackend) Open(in, out string, recv func([]byte)) (Session, error) {
	s := &demoSession{stop: make(chan struct{})}
	go func() {
		t0 := time.Now()
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		note, on := 60, false
		for {
			select {
			case <-s.stop:
				return
			case <-tick.C:
			}
			t := time.Since(t0).Seconds()
			phase := math.Mod(t, 2.0)
			b := 0.0
			if phase < 1.6 {
				b = math.Sin(phase / 1.6 * math.Pi)
			}
			recv([]byte{0xB0, 2, byte(math.Round(b * 120))})
			if phase < 0.05 && !on {
				recv([]byte{0x90, byte(note), byte(30 + int(t*37)%90)})
				on = true
			}
			if phase > 1.6 && on {
				recv([]byte{0x80, byte(note), 0})
				on = false
				note = 60 + (note-60+2)%12
			}
		}
	}()
	return s, nil
}

func (s *demoSession) Send(b []byte) {}
func (s *demoSession) Close()        { s.once.Do(func() { close(s.stop) }) }
