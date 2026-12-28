package main

import (
	"bytes"
	"testing"
)

func TestBleParser(t *testing.T) {
	for _, c := range []struct {
		name    string
		packets [][]byte
		want    []byte // messages one after the other
	}{
		{"travel clarinet", [][]byte{{0x98, 0x95, 0x92, 0x43, 0x01}, {0x98, 0x9B, 0xB2, 0x02, 0x01}, {0xB8, 0x8F, 0x82, 0x43, 0x00}},
			[]byte{0x92, 0x43, 0x01, 0xB2, 0x02, 0x01, 0x82, 0x43, 0x00}},
		{"several messages", [][]byte{{0x80, 0x81, 0x90, 60, 100, 0x82, 0xB0, 2, 50, 0x83, 0xD0, 7}},
			[]byte{0x90, 60, 100, 0xB0, 2, 50, 0xD0, 7}},
		{"running status with and without time stamp", [][]byte{{0x80, 0x81, 0xB0, 2, 50, 0x82, 2, 51, 2, 52}},
			[]byte{0xB0, 2, 50, 0xB0, 2, 51, 0xB0, 2, 52}},
		{"clock keeps the running status", [][]byte{{0x80, 0x81, 0xB0, 2, 50, 0x82, 0xF8, 0x83, 2, 51}},
			[]byte{0xB0, 2, 50, 0xF8, 0xB0, 2, 51}},
		{"system exclusive over two packets, then a note", [][]byte{{0x80, 0x81, 0xF0, 1, 2, 3}, {0x80, 4, 5, 0x82, 0xF7, 0x83, 0x90, 60, 1}},
			[]byte{0x90, 60, 1}},
		{"cut and damaged", [][]byte{{0x80}, {}, {0x10, 0x81, 0x90, 60, 1}, {0x80, 0x81, 0x90, 60}, {0x80, 0x81}, {0x80, 0x81, 0x90, 60, 0x85}}, nil},
	} {
		var p bleParser
		var got []byte
		for _, b := range c.packets {
			p.parse(b, func(m []byte) { got = append(got, m...) })
		}
		if !bytes.Equal(got, c.want) {
			t.Errorf("%s: % X, want % X", c.name, got, c.want)
		}
	}
}

func FuzzBleParser(f *testing.F) {
	f.Add([]byte{0x80, 0x81, 0x90, 60, 100, 0xF0, 0xF7})
	f.Fuzz(func(t *testing.T, b []byte) {
		var p bleParser
		p.parse(b, func(m []byte) {
			if len(m) != msgLen(m[0]) || m[0] < 0x80 {
				t.Fatalf("% X", m)
			}
		})
	})
}

func TestHeldNotes(t *testing.T) {
	h := newHeldNotes()
	for _, m := range [][]byte{{0x92, 60, 90}, {0x92, 62, 90}, {0x92, 60, 0}, {0xB2, 2, 80}, {0xB1, 2, 0}, {0xD2, 5}} {
		h.see(m)
	}
	var got []byte
	for _, m := range h.end() {
		got = append(got, m...)
	}
	if want := []byte{0xB2, 2, 0, 0x82, 62, 0}; !bytes.Equal(got, want) || h.end() != nil {
		t.Errorf("% X", got)
	}
}
