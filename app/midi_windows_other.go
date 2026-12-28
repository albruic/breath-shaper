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
func (*virtualPort) Open() (bool, error) {
	return false, errors.New("no virtual output in this version")
}
func (*virtualPort) Send([]byte) {}
func (*virtualPort) Close()      {}

func ownPort(name, path string) bool { return false }

func virtualLog(string, ...any) {}

// Bluetooth instruments: only in the 64-bit Intel/AMD version too.

type bluetoothDevice struct{}
type bluetoothList struct{}
type bleInput struct{}

var bluetooth bluetoothList

func (bluetoothList) ports() []string                          { return nil }
func (bluetoothList) find(string) (d bluetoothDevice, ok bool) { return }
func newBleInput(bluetoothDevice, func([]byte)) *bleInput      { return &bleInput{} }
func (*bleInput) Link() string                                 { return "" }
func (*bleInput) Close()                                       {}
