package main

import (
	"math"
	"sync"
)

// Settings are saved as JSON. Keys match the first (Python) version of Breath Shaper.
type Settings struct {
	InPort         string  `json:"in_port"`
	OutPort        string  `json:"out_port"`
	BreathCCIn     int     `json:"breath_cc_in"`
	BreathCCOut    int     `json:"breath_cc_out"`
	InMin          int     `json:"in_min"`
	InMax          int     `json:"in_max"`
	OutMin         int     `json:"out_min"`
	OutMax         int     `json:"out_max"`
	Curve          float64 `json:"curve"`
	SmoothingMs    int     `json:"smoothing_ms"`
	CopyCC11       bool    `json:"copy_cc11"`
	CopyCC7        bool    `json:"copy_cc7"`
	CopyAftertouch bool    `json:"copy_aftertouch"`
	VelMode        string  `json:"vel_mode"` // "curve" | "fixed" | "breath"
	VelFixed       int     `json:"vel_fixed"`
	VelMin         int     `json:"vel_min"`
	VelMax         int     `json:"vel_max"`
	VelCurve       float64 `json:"vel_curve"`
	Lang           string  `json:"lang"`
}

func DefaultSettings() Settings {
	return Settings{
		BreathCCIn: 2, BreathCCOut: 2,
		InMin: 0, InMax: 127, OutMin: 0, OutMax: 127,
		Curve: 1.0, VelMode: "curve", VelFixed: 100, VelMin: 1, VelMax: 127, VelCurve: 1.0,
		Lang: "",
	}
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampf(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// Sanitize keeps every value in a valid range.
func (s *Settings) Sanitize() {
	s.BreathCCIn = clampi(s.BreathCCIn, 0, 127)
	s.BreathCCOut = clampi(s.BreathCCOut, 0, 127)
	s.InMin = clampi(s.InMin, 0, 127)
	s.InMax = clampi(s.InMax, 0, 127)
	s.OutMin = clampi(s.OutMin, 0, 127)
	s.OutMax = clampi(s.OutMax, 0, 127)
	s.Curve = clampf(s.Curve, 0.05, 8)
	s.SmoothingMs = clampi(s.SmoothingMs, 0, 1000)
	if s.VelMode != "fixed" && s.VelMode != "breath" {
		s.VelMode = "curve"
	}
	s.VelFixed = clampi(s.VelFixed, 1, 127)
	s.VelMin = clampi(s.VelMin, 1, 127)
	s.VelMax = clampi(s.VelMax, 1, 127)
	s.VelCurve = clampf(s.VelCurve, 0.05, 8)
}

// shapeValue maps a 0..127 value through input range, power curve and output range.
func shapeValue(raw float64, inMin, inMax int, curve float64, outMin, outMax int) float64 {
	var x float64
	if inMax <= inMin {
		if raw >= float64(inMax) {
			x = 1
		}
	} else {
		x = (clampf(raw, float64(inMin), float64(inMax)) - float64(inMin)) / float64(inMax-inMin)
	}
	y := math.Pow(x, math.Max(0.05, curve))
	return float64(outMin) + float64(outMax-outMin)*y
}

// shapeVelocity gives the outgoing note-on velocity (1..127) for an incoming velocity > 0.
func shapeVelocity(vel int, s *Settings, breathRaw int) int {
	var out float64
	switch s.VelMode {
	case "fixed":
		out = float64(s.VelFixed)
	case "breath":
		out = shapeValue(float64(breathRaw), s.InMin, s.InMax, s.VelCurve, s.VelMin, s.VelMax)
	default:
		out = shapeValue(float64(vel), 1, 127, s.VelCurve, s.VelMin, s.VelMax)
	}
	return clampi(int(math.Round(out)), 1, 127)
}

type sentKey struct{ kind, num, ch int }

// Monitor holds what the window displays.
type Monitor struct {
	BreathIn  int `json:"in"`
	BreathOut int `json:"out"`
	VelIn     int `json:"vel_in"`
	VelOut    int `json:"vel_out"`
	Notes     int `json:"notes"`
}

// Processor transforms incoming MIDI messages. All fields are guarded by mu.
type Processor struct {
	mu         sync.Mutex
	S          Settings
	out        func([]byte)
	rawBreath  int
	haveBreath bool
	current    float64
	channel    int
	lastSent   map[sentKey]int
	mon        Monitor
}

func NewProcessor(s Settings) *Processor {
	return &Processor{S: s, lastSent: map[sentKey]int{}}
}

func (p *Processor) SetOutput(f func([]byte)) {
	p.mu.Lock()
	p.out = f
	p.lastSent = map[sentKey]int{}
	p.mu.Unlock()
}

func (p *Processor) send(b []byte) {
	if p.out != nil {
		p.out(b)
	}
}

func (p *Processor) Settings() Settings {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.S
}

// Update changes the settings and, without smoothing, re-sends the breath at once
// so that a change is heard while holding a note.
func (p *Processor) Update(fn func(*Settings)) Settings {
	p.mu.Lock()
	defer p.mu.Unlock()
	fn(&p.S)
	p.S.Sanitize()
	if p.haveBreath && p.S.SmoothingMs <= 0 {
		p.current = p.target()
		p.sendBreath()
	}
	return p.S
}

func (p *Processor) Monitor() Monitor {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mon
}

func (p *Processor) target() float64 {
	s := &p.S
	return shapeValue(float64(p.rawBreath), s.InMin, s.InMax, s.Curve, s.OutMin, s.OutMax)
}

// Handle processes one complete MIDI message.
func (p *Processor) Handle(msg []byte) {
	if len(msg) == 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	status := int(msg[0])
	if status >= 0xF0 || len(msg) < 3 {
		p.send(msg)
		return
	}
	kind, ch := status&0xF0, status&0x0F
	d1, d2 := int(msg[1]), int(msg[2])
	if kind == 0xB0 && d1 == p.S.BreathCCIn {
		p.rawBreath, p.channel, p.haveBreath = d2, ch, true
		p.mon.BreathIn = d2
		if p.S.SmoothingMs <= 0 {
			p.current = p.target()
			p.sendBreath()
		}
		return
	}
	if kind == 0x90 && d2 > 0 {
		v := shapeVelocity(d2, &p.S, p.rawBreath)
		p.mon.VelIn, p.mon.VelOut = d2, v
		p.mon.Notes++
		p.send([]byte{byte(status), byte(d1), byte(v)})
		return
	}
	p.send(msg)
}

func (p *Processor) sendBreath() {
	v := clampi(int(math.Round(p.current)), 0, 127)
	ch := p.channel
	type o struct{ kind, num int }
	outs := []o{{0xB0, p.S.BreathCCOut}}
	if p.S.CopyCC11 {
		outs = append(outs, o{0xB0, 11})
	}
	if p.S.CopyCC7 {
		outs = append(outs, o{0xB0, 7})
	}
	if p.S.CopyAftertouch {
		outs = append(outs, o{0xD0, -1})
	}
	for _, x := range outs {
		k := sentKey{x.kind, x.num, ch}
		if last, ok := p.lastSent[k]; ok && last == v {
			continue
		}
		p.lastSent[k] = v
		if x.kind == 0xB0 {
			p.send([]byte{byte(0xB0 | ch), byte(x.num), byte(v)})
		} else {
			p.send([]byte{byte(0xD0 | ch), byte(v)})
		}
	}
	p.mon.BreathOut = v
}

// SmoothStep moves the output toward the target (one-pole filter). dt in seconds.
func (p *Processor) SmoothStep(dt float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	ms := p.S.SmoothingMs
	if ms <= 0 || !p.haveBreath {
		return
	}
	target := p.target()
	alpha := 1 - math.Exp(-dt*1000/float64(ms))
	p.current += (target - p.current) * alpha
	if math.Abs(target-p.current) < 0.05 {
		p.current = target
	}
	p.sendBreath()
}

// msgLen gives the length of a channel/system message from its status byte.
func msgLen(status byte) int {
	switch status & 0xF0 {
	case 0xC0, 0xD0:
		return 2
	case 0x80, 0x90, 0xA0, 0xB0, 0xE0:
		return 3
	}
	switch status {
	case 0xF1, 0xF3:
		return 2
	case 0xF2:
		return 3
	}
	return 1
}
