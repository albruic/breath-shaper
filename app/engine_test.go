package main

import (
	"math"
	"testing"
)

type rec struct{ msgs [][]byte }

func (r *rec) f(b []byte) { c := append([]byte(nil), b...); r.msgs = append(r.msgs, c) }

func newP(mod func(*Settings)) (*Processor, *rec) {
	s := DefaultSettings()
	if mod != nil {
		mod(&s)
	}
	p := NewProcessor(s)
	r := &rec{}
	p.SetOutput(r.f)
	return p, r
}

func TestIdentity(t *testing.T) {
	p, r := newP(nil)
	for v := 0; v <= 127; v++ {
		p.Handle([]byte{0xB0, 2, byte(v)})
	}
	if len(r.msgs) != 128 {
		t.Fatalf("got %d msgs", len(r.msgs))
	}
	for v, m := range r.msgs {
		if m[0] != 0xB0 || m[1] != 2 || int(m[2]) != v {
			t.Fatalf("v=%d got %v", v, m)
		}
	}
}

func TestCurveAndRanges(t *testing.T) {
	if y := shapeValue(32, 0, 127, 0.5, 0, 127); math.Round(y) != 64 {
		t.Fatalf("curve 0.5: %v", y)
	}
	if y := shapeValue(10, 20, 100, 1, 0, 127); y != 0 {
		t.Fatalf("below in_min: %v", y)
	}
	if y := shapeValue(120, 20, 100, 1, 10, 90); y != 90 {
		t.Fatalf("above in_max: %v", y)
	}
	if y := shapeValue(60, 20, 100, 1, 0, 100); y != 50 {
		t.Fatalf("mid: %v", y)
	}
}

func TestDedupeAndCopies(t *testing.T) {
	p, r := newP(func(s *Settings) { s.CopyCC11 = true; s.CopyAftertouch = true })
	p.Handle([]byte{0xB3, 2, 50})
	p.Handle([]byte{0xB3, 2, 50})
	if len(r.msgs) != 3 {
		t.Fatalf("want 3 msgs, got %v", r.msgs)
	}
	if r.msgs[1][1] != 11 || r.msgs[2][0] != 0xD3 || len(r.msgs[2]) != 2 || r.msgs[2][1] != 50 {
		t.Fatalf("copies wrong: %v", r.msgs)
	}
}

func TestVelocityModes(t *testing.T) {
	p, r := newP(func(s *Settings) { s.VelMin = 20 })
	p.Handle([]byte{0x90, 60, 1})
	if r.msgs[0][2] != 20 {
		t.Fatalf("vel_min: %v", r.msgs[0])
	}
	p.Handle([]byte{0x90, 60, 127})
	if r.msgs[1][2] != 127 {
		t.Fatalf("max: %v", r.msgs[1])
	}
	p, r = newP(func(s *Settings) { s.VelMode = "fixed"; s.VelFixed = 90 })
	p.Handle([]byte{0x90, 60, 10})
	if r.msgs[0][2] != 90 {
		t.Fatalf("fixed: %v", r.msgs[0])
	}
	p, r = newP(func(s *Settings) { s.VelMode = "breath"; s.VelMin = 8 })
	p.Handle([]byte{0xB0, 2, 0})
	p.Handle([]byte{0x90, 60, 100})
	if r.msgs[1][2] != 8 {
		t.Fatalf("breath 0 -> min: %v", r.msgs)
	}
	p.Handle([]byte{0xB0, 2, 127})
	p.Handle([]byte{0x90, 61, 5})
	if r.msgs[3][2] != 127 {
		t.Fatalf("breath 127 -> max: %v", r.msgs)
	}
}

func TestPassthrough(t *testing.T) {
	p, r := newP(nil)
	in := [][]byte{{0x90, 60, 0}, {0x80, 60, 40}, {0xE0, 0, 64}, {0xB0, 1, 33}, {0xC0, 5}, {0xF8}}
	for _, m := range in {
		p.Handle(m)
	}
	for i, m := range in {
		if string(r.msgs[i]) != string(m) {
			t.Fatalf("%d: got %v want %v", i, r.msgs[i], m)
		}
	}
}

func TestSmoothing(t *testing.T) {
	p, r := newP(func(s *Settings) { s.SmoothingMs = 20 })
	p.Handle([]byte{0xB0, 2, 127})
	if len(r.msgs) != 0 {
		t.Fatal("smoothing should not send at once")
	}
	for i := 0; i < 5; i++ { // 10 ms
		p.SmoothStep(0.002)
	}
	mid := p.Monitor().BreathOut
	for i := 0; i < 100; i++ {
		p.SmoothStep(0.002)
	}
	if mid < 30 || mid > 70 || p.Monitor().BreathOut != 127 {
		t.Fatalf("mid=%d end=%d", mid, p.Monitor().BreathOut)
	}
}

func TestUpdateResends(t *testing.T) {
	p, r := newP(nil)
	p.Handle([]byte{0xB0, 2, 100})
	p.Update(func(s *Settings) { s.OutMax = 50 })
	last := r.msgs[len(r.msgs)-1]
	if last[2] != byte(math.Round(100.0/127*50)) {
		t.Fatalf("resend: %v", last)
	}
}
