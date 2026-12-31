// Reads a script of settings, MIDI messages and Bluetooth packets, and prints every message that
// engine.go sends. ios/test/run.sh runs it next to the Swift version and compares the two.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	p := NewProcessor(DefaultSettings())
	p.SetOutput(func(b []byte) { fmt.Fprintf(out, "%x\n", b) })
	var ble bleParser
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		l := sc.Text()
		var b []byte
		if l[0] == 'M' || l[0] == 'K' {
			for _, h := range strings.Fields(l[2:]) {
				var v int
				fmt.Sscanf(h, "%x", &v)
				b = append(b, byte(v))
			}
		}
		switch l[0] {
		case 'S':
			p.Update(func(s *Settings) { json.Unmarshal([]byte(l[2:]), s) })
		case 'M':
			p.Handle(b)
		case 'K':
			ble.parse(b, p.Handle)
		case 'T':
			var dt float64
			fmt.Sscanf(l[2:], "%g", &dt)
			p.Step(dt)
		}
		m, s := p.Monitor(), p.Settings()
		fmt.Fprintf(out, "= %d %d %d %d %d %d %d %d %d %s\n", m.BreathIn, m.BreathOut, m.VelIn, m.VelOut, m.Notes, m.Other, m.Note, s.KeepFrom, s.KeepTo, s.BlockCC)
	}
}
