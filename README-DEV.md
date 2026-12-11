# Breath Shaper - developer notes

Go 1.22+, standard library only. The code is in `app/`. The MIDI processing is in `engine.go` (tested in `engine_test.go`). The window is a web page in `ui/index.html`, embedded in the binary and served on `127.0.0.1:47290`.

| File | Role |
|---|---|
| `engine.go` | Settings, breath/velocity shaping, `Processor` (thread-safe). |
| `backend.go` | `Backend` / `Session` interfaces, demo backend (`-demo`). |
| `midi_windows.go` | winmm (no cgo). Works with loopMIDI and Windows MIDI Services loopbacks. |
| `midi_linux.go` | ALSA sequencer (cgo, `libasound2-dev`). Creates its own virtual output port. |
| `midi_other.go` | Stub for other systems. |
| `main.go` | Local HTTP server, settings file, opens the window (Edge/Chrome `--app`, else default browser). |

## Build

```
cd app
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "Breath Shaper.exe" .
CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o breath-shaper-linux-x86_64 .      # on Linux
```

Run `-demo` to try the window without MIDI hardware, and `-no-window` to stop it from opening a browser.

## Adding macOS

Write `midi_darwin.go` (`//go:build darwin`, cgo with `-framework CoreMIDI -framework CoreFoundation`), and change the build tag of `midi_other.go` to `!windows && !linux && !darwin`. It must provide `newSystemBackend()` returning a `Backend`:

- `Ports()`: list sources (`MIDIGetNumberOfSources` / `MIDIGetSource`) and destinations, plus a first output choice for a virtual source.
- `Open()`: `MIDIClientCreate`, `MIDIInputPortCreate` (or `MIDIInputPortCreateWithProtocol`) + `MIDIPortConnectSource`; for the virtual output `MIDISourceCreate` and `MIDIReceived`, otherwise `MIDIOutputPortCreate` + `MIDISend`. Call `recv` with one complete MIDI 1.0 message at a time (`msgLen` helps to split packets).

DAWs on macOS then see the virtual source directly: no IAC bus is needed.

## Android / iOS

The processing (`engine.go`) is short and easy to port. Android: `MidiManager` + a `MidiDeviceService` for a virtual device. iOS: a CoreMIDI virtual source or an AUv3 MIDI processor.
