//go:build windows && !amd64

package main

import (
	"errors"
	"time"
)

// Only the 64-bit Intel/AMD version creates its own port (it also runs on Windows on ARM).

type virtualPort struct{}

func getVirtualPort() *virtualPort { return &virtualPort{} }

func (*virtualPort) Available(time.Duration) (string, string) { return "old", "" }
func (*virtualPort) Open() error                              { return errors.New("no virtual output in this version") }
func (*virtualPort) Send([]byte)                              {}
func (*virtualPort) Close()                                   {}

func ownPort(name, path string) bool { return false }
