package main

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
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
	AttackMs       int     `json:"attack_ms"` // 0 = off
	Lang           string  `json:"lang"`

	Transpose       int    `json:"transpose"`   // semitones, -11..11
	Octave          int    `json:"octave"`      // -4..4
	OutChannel      int    `json:"out_channel"` // 0 = same as the instrument, 1..16
	BlockProgram    bool   `json:"block_program"`
	BlockBend       bool   `json:"block_bend"`
	BlockAftertouch bool   `json:"block_aftertouch"`
	BlockCC         string `json:"block_cc"` // "1, 64, 102-119"
	BlockNotes      bool   `json:"block_notes"`
	KeepFrom        int    `json:"keep_from"` // these notes pass even so; -1 = none
	KeepTo          int    `json:"keep_to"`

	Presets json.RawMessage `json:"presets,omitempty"` // [{name, values}], used by the window only
}

func DefaultSettings() Settings {
	return Settings{
		BreathCCIn: 2, BreathCCOut: 2,
		InMin: 0, InMax: 127, OutMin: 0, OutMax: 127,
		Curve: 1.0, VelMode: "curve", VelFixed: 100, VelMin: 1, VelMax: 127, VelCurve: 1.0,
		Lang: "", KeepFrom: -1, KeepTo: -1,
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
	s.AttackMs = clampi(s.AttackMs, 0, 200)
	s.Transpose = clampi(s.Transpose, -11, 11)
	s.Octave = clampi(s.Octave, -4, 4)
	s.OutChannel = clampi(s.OutChannel, 0, 16)
	s.BlockCC = formatCCs(parseCCs(s.BlockCC))
	s.KeepFrom, s.KeepTo = clampi(s.KeepFrom, -1, 127), clampi(s.KeepTo, -1, 127)
	if s.KeepFrom < 0 {
		s.KeepTo = -1
	} else if s.KeepTo < 0 {
		s.KeepTo = s.KeepFrom
	} else if s.KeepTo < s.KeepFrom {
		s.KeepFrom, s.KeepTo = s.KeepTo, s.KeepFrom
	}
}

var ccRange = regexp.MustCompile(`([0-9]{1,3})(?:\s*[-–]\s*([0-9]{1,3}))?`)

// parseCCs reads "1, 64, 102-119". From 120 on they are not controllers but orders such as All
// Notes Off, which always pass.
func parseCCs(text string) (set [120]bool) {
	for _, m := range ccRange.FindAllStringSubmatch(text, -1) {
		a, _ := strconv.Atoi(m[1])
		b := a
		if m[2] != "" {
			b, _ = strconv.Atoi(m[2])
		}
		for n := min(a, b); n <= max(a, b) && n < 120; n++ {
			set[n] = true
		}
	}
	return
}

func formatCCs(set [120]bool) string {
	var parts []string
	for n := 0; n < 120; n++ {
		if !set[n] {
			continue
		}
		last := n
		for last < 119 && set[last+1] {
			last++
		}
		if last < n+2 {
			parts = append(parts, strconv.Itoa(n))
			continue
		}
		parts = append(parts, fmt.Sprintf("%d-%d", n, last))
		n = last
	}
	return strings.Join(parts, ", ")
}

// outFilter is the output channel and what does not go through, ready for use.
type outFilter struct {
	channel                   int
	shift                     int // semitones
	program, bend, aftertouch bool
	cc                        [120]bool
	notes                     bool
	keepFrom, keepTo          int
	moved                     [len(restCCs)]bool // which of restCCs the breath moves
	pressure                  bool               // the breath is also sent as aftertouch
}

// restCCs are the controllers that would silence or colour a sound if they stayed where the
// breath left them, with their resting value: volume, expression, modulation.
var restCCs = [...][2]int{{7, 100}, {11, 127}, {1, 0}}

func (f *outFilter) note(n int) bool {
	return f.notes && (n < f.keepFrom || n > f.keepTo || f.keepFrom < 0)
}

// heldCCs are the controllers that would stay stuck if they were blocked while in use:
// modulation wheel and pedals.
var heldCCs = [...]int{1, 64, 65, 66, 67, 68, 69}

// silenceMs without any note makes the next one the first of a phrase.
const silenceMs = 10

// gate is the breath from which a note may start when the attack wait is on: a little above
// what counts as silence, so that the last flutter of a phrase does not play a note.
func (s *Settings) gate() int { return clampi(s.InMin+12, 1, 127) }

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

	Note  [2]int `json:"note"`  // last note received (-1: none yet), 1 = blocked, 2 = out of range once transposed
	Other [4]int `json:"other"` // last message that is neither a note nor the breath: status, 2 values, blocked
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

	// Attack wait: many wind controllers send the first note of a phrase when the breath has only
	// just started, with an almost random velocity. The note is held back until the breath has
	// been above the gate for AttackMs, then gets the velocity of the real attack.
	pending [][3]byte
	level   int     // the breath as far as we know: breath messages can be late, see handleBreath
	openMs  float64 // time since the breath went above the gate
	peak    int     // highest breath since then
	idleMs  float64 // time since the last note ended, up to silenceMs
	playing map[[2]byte]bool

	// Output channel and filter, with what the instrument has left in use, by its own channel
	filter  outFilter
	bent    [16]bool
	pressed [16]bool
	heldCC  [16][120]bool
}

func NewProcessor(s Settings) *Processor {
	p := &Processor{S: s, lastSent: map[sentKey]int{}, playing: map[[2]byte]bool{}}
	p.mon.Note[0] = -1
	p.updateFilter()
	return p
}

func (p *Processor) SetOutput(f func([]byte)) {
	p.mu.Lock()
	if p.out != nil { // leave the synth as it was
		for ch := 0; ch < 16; ch++ {
			for n := 0; n < 128; n++ {
				if p.playing[[2]byte{byte(ch), byte(n)}] {
					p.send([]byte{byte(0x80 | ch), byte(n), 0})
				}
			}
		}
		p.restBreath(&outFilter{}, true)
	}
	p.out = f
	p.lastSent = map[sentKey]int{}
	p.pending = nil
	p.playing = map[[2]byte]bool{}
	p.bent, p.pressed, p.heldCC = [16]bool{}, [16]bool{}, [16][120]bool{}
	p.mu.Unlock()
}

func (p *Processor) send(b []byte) {
	if p.out == nil {
		return
	}
	if kind := b[0] & 0xF0; p.filter.shift != 0 && (kind == 0x80 || kind == 0x90 || kind == 0xA0) {
		n := int(b[1]) + p.filter.shift
		if n < 0 || n > 127 {
			return
		}
		b = []byte{b[0], byte(n), b[2]}
	}
	if p.filter.channel > 0 && b[0] < 0xF0 {
		b = append([]byte{b[0]&0xF0 | byte(p.filter.channel-1)}, b[1:]...)
	}
	p.out(b)
}

// updateFilter applies new filter settings. Whatever they would leave stuck is released first:
// notes and controllers on the old channel, a bend that is now blocked...
func (p *Processor) updateFilter() {
	s := &p.S
	next := outFilter{s.OutChannel, s.Transpose + 12*s.Octave, s.BlockProgram, s.BlockBend, s.BlockAftertouch, parseCCs(s.BlockCC), s.BlockNotes, s.KeepFrom, s.KeepTo, [len(restCCs)]bool{}, s.CopyAftertouch}
	for i, r := range restCCs {
		next.moved[i] = s.BreathCCOut == r[0] || r[0] == 7 && s.CopyCC7 || r[0] == 11 && s.CopyCC11
	}
	if next == p.filter {
		return
	}
	moved, shifted := next.channel != p.filter.channel, next.shift != p.filter.shift
	for ch := 0; ch < 16; ch++ {
		for n := 0; n < 128; n++ {
			if k := [2]byte{byte(ch), byte(n)}; p.playing[k] && (moved || shifted || next.note(n)) {
				p.send([]byte{byte(0x80 | ch), byte(n), 0})
				delete(p.playing, k)
			}
		}
		if p.bent[ch] && (moved || next.bend) {
			p.send([]byte{byte(0xE0 | ch), 0, 0x40})
			p.bent[ch] = false
		}
		if p.pressed[ch] && (moved || next.aftertouch) {
			p.send([]byte{byte(0xD0 | ch), 0})
			p.pressed[ch] = false
		}
		for _, n := range heldCCs {
			if p.heldCC[ch][n] && (moved || next.cc[n]) {
				p.send([]byte{byte(0xB0 | ch), byte(n), 0})
				p.heldCC[ch][n] = false
			}
		}
	}
	p.restBreath(&next, moved)
	if moved || next.notes {
		p.pending = nil
	}
	p.filter = next
	p.lastSent = map[sentKey]int{}
}

// restBreath puts back the controllers that the breath no longer moves.
func (p *Processor) restBreath(next *outFilter, all bool) {
	if !p.haveBreath {
		return
	}
	for i, r := range restCCs {
		if p.filter.moved[i] && (all || !next.moved[i]) {
			p.send([]byte{byte(0xB0 | p.channel), byte(r[0]), byte(r[1])})
		}
	}
	if p.filter.pressure && (all || !next.pressure) {
		p.send([]byte{byte(0xD0 | p.channel), 0})
	}
}

// blocked filters what is neither a note nor the breath.
func (p *Processor) blocked(kind, ch, d1, d2 int) bool {
	f, b := &p.filter, false
	switch kind {
	case 0xA0, 0xD0:
		b = f.aftertouch || kind == 0xA0 && f.note(d1)
	case 0xB0:
		b = d1 < 120 && (f.cc[d1] || f.program && (d1 == 0 || d1 == 32)) // 0 and 32: bank
	case 0xC0:
		b = f.program
	case 0xE0:
		b = f.bend
	default:
		return false
	}
	p.mon.Other = [4]int{kind | ch, d1, d2, 0}
	if b {
		p.mon.Other[3] = 1
		return true
	}
	switch {
	case kind == 0xE0:
		p.bent[ch] = d1 != 0 || d2 != 0x40
	case kind == 0xD0:
		p.pressed[ch] = d1 > 0
	case kind == 0xB0 && d1 < 120:
		p.heldCC[ch][d1] = d2 > 0
	}
	return false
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
	if p.S.AttackMs <= 0 {
		p.pending = nil
	}
	p.updateFilter()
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
	if status >= 0xF0 || len(msg) < 2 {
		p.send(msg)
		return
	}
	kind, ch := status&0xF0, status&0x0F
	d1, d2 := int(msg[1]), 0
	if len(msg) > 2 {
		d2 = int(msg[2])
	}
	if kind == 0xB0 && d1 == p.S.BreathCCIn {
		g := p.S.gate()
		if d2 < g {
			p.level, p.openMs, p.peak = d2, 0, 0
		} else if p.level >= g {
			p.level, p.peak = d2, max(p.peak, d2)
		} else if d2 > p.rawBreath { // a lower value would be a late one, from a breath that stops
			p.level, p.openMs, p.peak = d2, 0, d2
		}
		p.rawBreath, p.channel, p.haveBreath = d2, ch, true
		p.mon.BreathIn = d2
		if p.S.SmoothingMs <= 0 {
			p.current = p.target()
			p.sendBreath()
		}
		p.fullBreath()
		return
	}
	if kind == 0x90 && d2 > 0 {
		p.mon.Note = [2]int{d1, 0}
		if p.filter.note(d1) {
			p.mon.Note[1] = 1
			return
		}
		if n := d1 + p.filter.shift; n < 0 || n > 127 {
			p.mon.Note[1] = 2
		}
		if p.mustWait(d2) {
			p.pending = append(p.pending, [3]byte{msg[0], msg[1], msg[2]})
			p.fullBreath()
			return
		}
		p.noteOn(msg[0], msg[1], d2, shapeVelocity(d2, &p.S, p.rawBreath))
		return
	}
	if kind == 0x80 || kind == 0x90 {
		if p.filter.note(d1) {
			return
		}
		key := [2]byte{byte(ch), byte(d1)}
		if !p.dropPending(key) && !p.playing[key] && p.S.AttackMs > 0 && p.haveBreath {
			return // this note never started
		}
		delete(p.playing, key)
	}
	if p.blocked(kind, ch, d1, d2) {
		return
	}
	if kind == 0xB0 && d1 >= 120 { // all sound off, all notes off...
		p.pending = nil
		p.playing = map[[2]byte]bool{}
	}
	p.send(msg)
}

// mustWait tells whether a new note is held back. The velocity of a wind controller is its breath
// at this very moment, so it also tells what the latest breath message does not say yet.
func (p *Processor) mustWait(vel int) bool {
	if p.S.AttackMs <= 0 || !p.haveBreath {
		return false
	}
	g := p.S.gate()
	if vel < g {
		if p.level >= g && p.openMs < float64(p.S.AttackMs) {
			return true // the attack is under way
		}
		p.level, p.openMs, p.peak = vel, 0, 0
		return true
	}
	if p.level < g || (len(p.playing) == 0 && p.idleMs >= silenceMs && p.openMs >= float64(p.S.AttackMs)) {
		p.level, p.openMs, p.peak = vel, 0, vel
	}
	return p.openMs < float64(p.S.AttackMs)
}

func (p *Processor) noteOn(status, note byte, velIn, velOut int) {
	p.mon.VelIn, p.mon.VelOut = velIn, velOut
	p.mon.Notes++
	p.playing[[2]byte{status & 0x0F, note}] = true
	p.idleMs = 0
	p.send([]byte{status, note, byte(velOut)})
}

// fullBreath ends the wait early when the breath is already at its maximum: waiting longer
// would only delay the note.
func (p *Processor) fullBreath() {
	g, top := p.S.gate(), p.S.InMax
	if top <= g {
		top = 127
	}
	if len(p.pending) > 0 && p.level >= g && p.openMs < float64(p.S.AttackMs) && p.peak >= top {
		p.openMs = float64(p.S.AttackMs)
		p.flushPending()
	}
}

// flushPending starts the notes held back, with the velocity of the attack measured meanwhile.
func (p *Processor) flushPending() {
	for _, n := range p.pending {
		p.noteOn(n[0], n[1], int(n[2]), shapeVelocity(max(int(n[2]), p.peak), &p.S, p.peak))
	}
	p.pending = nil
}

// dropPending handles the end of a note that is still held back. A very short but real note
// starts now, so that it is heard; anything else is forgotten. It tells whether it started.
func (p *Processor) dropPending(key [2]byte) bool {
	for i, n := range p.pending {
		if n[0]&0x0F != key[0] || n[1] != key[1] {
			continue
		}
		if len(p.pending) == 1 && p.level >= p.S.gate() {
			p.flushPending()
			return true
		}
		p.pending = append(p.pending[:i:i], p.pending[i+1:]...)
		return false
	}
	return false
}

func (p *Processor) sendBreath() {
	v := clampi(int(math.Round(p.current)), 0, 127)
	ch := p.channel
	if p.filter.channel > 0 {
		ch = p.filter.channel - 1
	}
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

// Step does what depends on time: smoothing, then the attack wait. dt in seconds.
func (p *Processor) Step(dt float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.smoothStep(dt)
	if p.S.AttackMs <= 0 || !p.haveBreath {
		return
	}
	if len(p.playing) == 0 && p.idleMs < silenceMs {
		p.idleMs += dt * 1000
	}
	if p.level < p.S.gate() || p.openMs >= float64(p.S.AttackMs) {
		return
	}
	p.openMs += dt * 1000
	if p.openMs >= float64(p.S.AttackMs) {
		p.flushPending()
	}
}

// smoothStep moves the output toward the target (one-pole filter).
func (p *Processor) smoothStep(dt float64) {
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
