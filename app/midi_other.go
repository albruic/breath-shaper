//go:build !windows && !linux

package main

import "errors"

// macOS and other systems: not written yet. A CoreMIDI backend (MIDIClientCreate,
// MIDIInputPortCreate, MIDISourceCreate for a virtual output) only needs to
// implement the Backend interface in backend.go.
type unsupportedBackend struct{}

func (unsupportedBackend) Ports() ([]string, []string, error) {
	return nil, nil, errors.New("this system is not supported yet")
}
func (unsupportedBackend) Open(in, out string, recv func([]byte)) (Session, error) {
	return nil, errors.New("this system is not supported yet")
}

func newSystemBackend() Backend { return unsupportedBackend{} }
