//go:build darwin

package main

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// When started from "Breath Shaper.app" (Finder, Dock, Launchpad), the program
// restarts itself in the background and this first copy exits at once. macOS
// then does not see the app as still open, so opening the app again starts a
// new copy, which finds the running one and shows its window (see main).
func init() {
	exe, err := os.Executable()
	if err != nil || !strings.Contains(exe, ".app/Contents/MacOS/") || os.Getenv("BREATH_SHAPER_BG") != "" {
		return
	}
	var args []string
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "-psn_") { // process serial number added by older macOS
			args = append(args, a)
		}
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), "BREATH_SHAPER_BG=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // not tied to this process
	if cmd.Start() == nil {
		os.Exit(0)
	}
}
