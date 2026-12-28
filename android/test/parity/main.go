// Reads a script of settings and MIDI messages, prints every message that engine.go sends.
// android/test/run.sh runs it next to the Java version and compares the two.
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
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		l := sc.Text()
		switch l[0] {
		case 'S':
			p.Update(func(s *Settings) { json.Unmarshal([]byte(l[2:]), s) })
		case 'M':
			var b []byte
			for _, h := range strings.Fields(l[2:]) {
				var v int
				fmt.Sscanf(h, "%x", &v)
				b = append(b, byte(v))
			}
			p.Handle(b)
		case 'T':
			var dt float64
			fmt.Sscanf(l[2:], "%g", &dt)
			p.Step(dt)
		}
		m := p.Monitor()
		fmt.Fprintf(out, "= %d %d %d %d %d %d %d %d %d %s\n", m.BreathIn, m.BreathOut, m.VelIn, m.VelOut, m.Notes, m.Other, m.Note, p.Settings().KeepFrom, p.Settings().KeepTo, p.Settings().BlockCC)
	}
}
