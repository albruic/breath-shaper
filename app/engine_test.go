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
		p.Step(0.002)
	}
	mid := p.Monitor().BreathOut
	for i := 0; i < 100; i++ {
		p.Step(0.002)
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

// What a Travel Clarinet really sends (measured on a recording): the first note of a phrase
// comes with the breath at 3 or so, 127 follows at once, and small notes appear as it stops.
func TestAttackWait(t *testing.T) {
	notes := func(ms int) (on []int, off int) {
		p, r := newP(func(s *Settings) { s.InMin = 4; s.AttackMs = ms })
		wait := func(ms int) {
			for i := 0; i < ms; i += 2 {
				p.Step(0.002)
			}
		}
		p.Handle([]byte{0xB0, 2, 3})
		p.Handle([]byte{0x90, 60, 3}) // first note
		for _, b := range []byte{30, 80, 115} {
			p.Handle([]byte{0xB0, 2, b})
			wait(5)
		}
		wait(100)
		p.Handle([]byte{0xB0, 2, 105})
		p.Handle([]byte{0x80, 60, 0})
		p.Handle([]byte{0x90, 62, 105}) // tied note
		if ms > 0 && r.msgs[len(r.msgs)-1][0] != 0x90 {
			t.Fatal("a tied note must not wait")
		}
		p.Handle([]byte{0xB0, 2, 8})
		p.Handle([]byte{0x80, 62, 0})
		p.Handle([]byte{0x90, 60, 8}) // flutter at the end of the phrase
		p.Handle([]byte{0xB0, 2, 1})
		p.Handle([]byte{0x80, 60, 0})
		p.Handle([]byte{0x90, 62, 1})
		wait(200)
		p.Handle([]byte{0x80, 62, 0})
		for _, m := range r.msgs {
			if m[0] == 0x90 && m[2] > 0 {
				on = append(on, int(m[2]))
			} else if m[0] == 0x80 {
				off++
			}
		}
		return
	}
	if on, off := notes(0); len(on) != 4 || on[0] != 3 || off != 4 {
		t.Fatalf("off: %v %d", on, off)
	}
	if on, off := notes(20); len(on) != 2 || on[0] != 115 || on[1] != 105 || off != 2 {
		t.Fatalf("20 ms: %v %d", on, off)
	}
}

// A note shorter than the wait is still heard, and every note that starts also stops.
func TestAttackWaitShortNote(t *testing.T) {
	p, r := newP(func(s *Settings) { s.AttackMs = 20 })
	p.Handle([]byte{0xB0, 2, 90})
	p.Handle([]byte{0x90, 60, 2})
	p.Step(0.004)
	p.Handle([]byte{0x90, 60, 0})
	n := len(r.msgs)
	if n != 3 || r.msgs[1][2] != 90 || r.msgs[2][2] != 0 {
		t.Fatalf("%v", r.msgs)
	}
	// without any breath message (a keyboard), nothing waits
	p, r = newP(func(s *Settings) { s.AttackMs = 20 })
	p.Handle([]byte{0x90, 60, 70})
	p.Handle([]byte{0x80, 60, 0})
	if len(r.msgs) != 2 || r.msgs[0][2] != 70 {
		t.Fatalf("%v", r.msgs)
	}
}

// Second recording: the last breath message of a phrase may still say 31 when the breath has
// stopped. The small note that follows must not be played, and the next attack must wait.
func TestAttackWaitLateBreath(t *testing.T) {
	p, r := newP(func(s *Settings) { s.InMin = 4; s.AttackMs = 15 })
	wait := func(ms int) {
		for i := 0; i < ms; i += 2 {
			p.Step(0.002)
		}
	}
	ons := func() (v []int) {
		for _, m := range r.msgs {
			if m[0] == 0x90 {
				v = append(v, int(m[2]))
			}
		}
		return
	}
	phrase := func(first int, cc ...byte) {
		p.Handle([]byte{0x90, 60, byte(first)})
		for _, b := range cc {
			p.Handle([]byte{0xB0, 2, b})
			wait(6)
		}
		wait(200)
	}
	p.Handle([]byte{0xB0, 2, 2})
	phrase(15, 60, 127, 127)
	p.Handle([]byte{0xB0, 2, 31}) // last message
	p.Handle([]byte{0x80, 60, 0})
	p.Handle([]byte{0x90, 59, 1})
	wait(60)
	p.Handle([]byte{0x80, 59, 0})
	wait(700)
	phrase(69, 100, 126) // attack, while 31 was the last thing we heard
	p.Handle([]byte{0xB0, 2, 36})
	p.Handle([]byte{0x80, 60, 0})
	p.Handle([]byte{0x90, 59, 10})
	p.Handle([]byte{0xB0, 2, 20}) // late message, still falling
	wait(60)
	p.Handle([]byte{0x80, 59, 0})
	wait(400)
	phrase(22, 90, 125)
	p.Handle([]byte{0x80, 60, 0})
	p.Handle([]byte{0x90, 62, 124}) // tied
	if v := ons(); len(v) != 4 || v[0] != 127 || v[1] != 126 || v[2] != 125 || v[3] != 124 {
		t.Fatalf("%v", v)
	}
	if last := r.msgs[len(r.msgs)-1]; last[0] != 0x90 || last[1] != 62 {
		t.Fatal("a tied note must not wait")
	}
}

// Nothing to wait for once the breath is at its maximum.
func TestAttackWaitFullBreath(t *testing.T) {
	p, r := newP(func(s *Settings) { s.AttackMs = 30; s.InMax = 120 })
	p.Handle([]byte{0xB0, 2, 2})
	p.Handle([]byte{0x90, 60, 5})
	p.Handle([]byte{0xB0, 2, 80})
	p.Step(0.004)
	n := len(r.msgs)
	p.Handle([]byte{0xB0, 2, 122})
	if len(r.msgs) != n+2 || r.msgs[n][0] != 0xB0 || r.msgs[n+1][0] != 0x90 || r.msgs[n+1][2] != 122 {
		t.Fatalf("%v", r.msgs)
	}
	p.Handle([]byte{0x80, 60, 0})
	p.Handle([]byte{0x90, 61, 121}) // tied
	if m := r.msgs[len(r.msgs)-1]; m[1] != 61 || m[2] != 121 {
		t.Fatalf("%v", m)
	}
	// breath message ahead of the note
	p, r = newP(func(s *Settings) { s.AttackMs = 30 })
	p.Handle([]byte{0xB0, 2, 2})
	p.Handle([]byte{0xB0, 2, 127})
	p.Handle([]byte{0x90, 60, 9})
	if m := r.msgs[len(r.msgs)-1]; m[0] != 0x90 || m[2] != 127 {
		t.Fatalf("%v", r.msgs)
	}
}

func TestFilterAndChannel(t *testing.T) {
	p, r := newP(func(s *Settings) { s.BlockProgram = true; s.BlockCC = "64; 20 - 22 1,200"; s.CopyAftertouch = true })
	p.Update(func(*Settings) {})
	if p.S.BlockCC != "1, 20-22, 64" {
		t.Fatal(p.S.BlockCC)
	}
	sent := func(msg ...byte) int {
		n := len(r.msgs)
		p.Handle(msg)
		return len(r.msgs) - n
	}
	for _, m := range [][]byte{{0xC0, 5}, {0xB0, 0, 1}, {0xB0, 32, 1}, {0xB0, 64, 127}, {0xB0, 21, 3}} {
		if sent(m...) != 0 || p.Monitor().Other != [4]int{int(m[0]), int(m[1]), int(append(m, 0)[2]), 1} {
			t.Fatal("should be blocked", m, p.Monitor().Other)
		}
	}
	for _, m := range [][]byte{{0xE0, 0, 80}, {0xD0, 9}, {0xB0, 74, 9}, {0xB0, 123, 0}, {0xF8}, {0x90, 60, 90}} {
		if sent(m...) != 1 {
			t.Fatal("should pass", m)
		}
	}
	// blocking a bend in use centres it first; the breath still goes out as aftertouch
	n := len(r.msgs)
	p.Update(func(s *Settings) { s.BlockBend = true; s.BlockAftertouch = true })
	if g := r.msgs[n:]; len(g) != 2 || g[0][0] != 0xE0 || g[0][2] != 0x40 || g[1][0] != 0xD0 || g[1][1] != 0 {
		t.Fatalf("%v", g)
	}
	if sent(0xE0, 0, 80) != 0 || sent(0xD0, 9) != 0 || sent(0xB0, 2, 50) != 2 {
		t.Fatal("bend, aftertouch")
	}
	// changing the channel ends the note on the old one, then everything is on the new one
	n = len(r.msgs)
	p.Update(func(s *Settings) { s.OutChannel = 3 })
	p.Handle([]byte{0x90, 62, 100})
	p.Handle([]byte{0xF8})
	g := r.msgs[n:]
	want := [][]byte{{0x80, 60, 0}, {0xD0, 0}, {0xB2, 2, 50}, {0xD2, 50}, {0x92, 62, 100}, {0xF8}}
	if len(g) != len(want) {
		t.Fatalf("%v", g)
	}
	for i := range want {
		if string(g[i]) != string(want[i]) {
			t.Fatalf("%v", g)
		}
	}
}

// The settings of the "Neutral" button change nothing at all.
func TestNeutral(t *testing.T) {
	p, r := newP(func(s *Settings) { s.VelMin, s.VelMax, s.VelCurve, s.AttackMs = 1, 127, 1, 0 })
	for i := 1; i < 128; i++ {
		for _, m := range [][]byte{{0xB0, 2, byte(i)}, {0x90, 60, byte(i)}, {0x80, 60, byte(i)}, {0xE0, byte(i), 64}, {0xC0, byte(i)}, {0xB0, 11, byte(i)}} {
			p.Handle(m)
			if got := r.msgs[len(r.msgs)-1]; string(got) != string(m) {
				t.Fatalf("%v became %v", m, got)
			}
		}
	}
}

// The volume must not stay at the last breath, which may be 0, when the breath stops moving it.
func TestVolumeRests(t *testing.T) {
	p, r := newP(func(s *Settings) { s.CopyCC7 = true })
	p.Update(func(*Settings) {})
	p.Handle([]byte{0xB0, 2, 0})
	n := len(r.msgs)
	p.Update(func(s *Settings) { s.CopyCC7 = false })
	if g := r.msgs[n:]; len(g) != 2 || string(g[0]) != string([]byte{0xB0, 7, 100}) || string(g[1]) != string([]byte{0xB0, 2, 0}) {
		t.Fatalf("%v", g)
	}
	p.Update(func(s *Settings) { s.BreathCCOut = 11 })
	p.Handle([]byte{0x90, 60, 90})
	n = len(r.msgs)
	p.SetOutput(nil)
	if g := r.msgs[n:]; len(g) != 2 || g[0][0] != 0x80 || string(g[1]) != string([]byte{0xB0, 11, 127}) {
		t.Fatalf("%v", g)
	}
}

func TestTranspose(t *testing.T) {
	p, r := newP(func(s *Settings) {})
	p.Update(func(s *Settings) { s.Transpose, s.Octave, s.BlockNotes, s.KeepFrom, s.KeepTo = -2, -2, true, 20, 100 })
	for _, m := range [][]byte{{0x90, 52, 90}, {0xA0, 52, 9}, {0xB0, 74, 52}, {0xE0, 52, 52}, {0x90, 19, 90}, {0x90, 25, 90}, {0x80, 25, 0}, {0x90, 64, 90}} {
		p.Handle(m)
	}
	if n := p.Monitor().Note; n != [2]int{64, 0} {
		t.Fatal(n)
	}
	p.Update(func(s *Settings) { s.Octave = 1 }) // the notes that sound end where they were
	p.Handle([]byte{0x80, 52, 0})
	p.Handle([]byte{0x90, 100, 90})
	p.Handle([]byte{0x80, 100, 0})
	want := [][]byte{{0x90, 26, 90}, {0xA0, 26, 9}, {0xB0, 74, 52}, {0xE0, 52, 52}, {0x90, 38, 90}, {0x80, 26, 0}, {0x80, 38, 0},
		{0x80, 62, 0}, {0x90, 110, 90}, {0x80, 110, 0}}
	if len(r.msgs) != len(want) {
		t.Fatalf("%v", r.msgs)
	}
	for i := range want {
		if string(r.msgs[i]) != string(want[i]) {
			t.Fatalf("%d: %v", i, r.msgs)
		}
	}
	p.Update(func(s *Settings) { s.Octave = 4 })
	p.Handle([]byte{0x90, 100, 90})
	if n := p.Monitor().Note; n != [2]int{100, 2} || len(r.msgs) != len(want) {
		t.Fatal(n, r.msgs)
	}
}
