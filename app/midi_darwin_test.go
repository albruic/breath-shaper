//go:build darwin

package main

import (
	"fmt"
	"testing"
)

func TestMIDIParser(t *testing.T) {
	cases := []struct {
		name    string
		packets [][]byte
		want    string
	}{
		{"several messages in one packet",
			[][]byte{{0x90, 60, 100, 0xB0, 2, 64, 0xC0, 5, 0xE0, 0, 64}},
			"[90 3c 64] [b0 02 40] [c0 05] [e0 00 40]"},
		{"realtime alone and inside a message stream",
			[][]byte{{0xF8, 0x80, 60, 0, 0xFE}},
			"[f8] [80 3c 00] [fe]"},
		{"SysEx dropped, even across packets, realtime inside it kept",
			[][]byte{{0xB0, 1, 2, 0xF0, 0x7E, 0x7F}, {0x01, 0xF8, 0x02}, {0x03, 0xF7, 0x90, 64, 1}},
			"[b0 01 02] [f8] [90 40 01]"},
		{"unterminated SysEx ended by a status byte",
			[][]byte{{0xF0, 1, 2, 0xD0, 99}},
			"[d0 63]"},
		{"stray data bytes and a broken message are skipped",
			[][]byte{{5, 6, 0x90, 60, 0x80, 61, 0}},
			"[80 3d 00]"},
		{"incomplete message at the end is dropped",
			[][]byte{{0xB0, 2}},
			""},
		{"system common",
			[][]byte{{0xF2, 1, 2, 0xF3, 4, 0xF6}},
			"[f2 01 02] [f3 04] [f6]"},
	}
	for _, c := range cases {
		var p midiParser
		got := ""
		for _, pk := range c.packets {
			p.feed(pk, func(m []byte) {
				if got != "" {
					got += " "
				}
				got += fmt.Sprintf("[% x]", m)
			})
		}
		if got != c.want {
			t.Errorf("%s:\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

func TestMIDIParserCopies(t *testing.T) {
	var p midiParser
	buf := []byte{0x90, 60, 100}
	var kept []byte
	p.feed(buf, func(m []byte) { kept = m })
	buf[1] = 0
	if kept[1] != 60 {
		t.Fatal("parser must copy each message before calling recv")
	}
}
