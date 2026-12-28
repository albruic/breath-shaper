package main

// bleParser takes the MIDI messages out of the packets of Bluetooth MIDI (BLE-MIDI 1.0).
// A packet starts with a header; each message follows a time stamp, and may leave out its
// status when it is the same as before. The time stamps are not used, and System
// Exclusive messages are skipped: a wind controller has no use for them here.
type bleParser struct {
	status byte
	sysex  bool
}

func (p *bleParser) parse(packet []byte, emit func([]byte)) {
	if len(packet) < 2 || packet[0]&0x80 == 0 {
		return
	}
	for i := 1; i < len(packet); {
		if packet[i]&0x80 != 0 { // time stamp
			if i++; i >= len(packet) {
				return
			}
			if st := packet[i]; st&0x80 != 0 { // status
				i++
				switch {
				case st >= 0xF8: // clock and the like, allowed anywhere
					emit([]byte{st})
					continue
				case st == 0xF0 || st == 0xF7:
					p.sysex, p.status = st == 0xF0, 0
					continue
				}
				p.sysex, p.status = false, st
			}
		}
		if p.sysex || p.status == 0 { // data that belongs to nothing we follow
			i++
			continue
		}
		n := msgLen(p.status) - 1
		if i+n > len(packet) {
			return
		}
		m := append([]byte{p.status}, packet[i:i+n]...)
		for _, b := range m[1:] {
			if b&0x80 != 0 { // damaged packet
				p.status = 0
				return
			}
		}
		i += n
		if p.status >= 0xF0 {
			p.status = 0
		}
		emit(m)
	}
}

// heldNotes remembers what the instrument was doing, to end it if the connection breaks.
type heldNotes struct {
	notes  map[[2]byte]bool
	breath map[byte]byte // last CC2 value of each channel
}

func newHeldNotes() *heldNotes {
	return &heldNotes{map[[2]byte]bool{}, map[byte]byte{}}
}

func (h *heldNotes) see(m []byte) {
	if len(m) != 3 {
		return
	}
	ch := m[0] & 0x0F
	switch {
	case m[0]&0xF0 == 0x90 && m[2] > 0:
		h.notes[[2]byte{ch, m[1]}] = true
	case m[0]&0xF0 == 0x80 || m[0]&0xF0 == 0x90:
		delete(h.notes, [2]byte{ch, m[1]})
	case m[0]&0xF0 == 0xB0 && m[1] == 2:
		h.breath[ch] = m[2]
	}
}

// end gives the messages that stop everything.
func (h *heldNotes) end() (out [][]byte) {
	for ch, v := range h.breath {
		if v > 0 {
			out = append(out, []byte{0xB0 | ch, 2, 0})
		}
	}
	for n := range h.notes {
		out = append(out, []byte{0x80 | n[0], n[1], 0})
	}
	h.notes, h.breath = map[[2]byte]bool{}, map[byte]byte{}
	return out
}
