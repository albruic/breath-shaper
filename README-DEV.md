# Breath Shaper - developer notes

Go 1.22+, standard library only. The code is in `app/`. The MIDI processing is in `engine.go` (tested in `engine_test.go`). The window is a web page in `ui/index.html`, embedded in the binary and served on `127.0.0.1:47290`.

| File | Role |
|---|---|
| `engine.go` | Settings, breath/velocity shaping, `Processor` (thread-safe). |
| `backend.go` | `Backend` / `Session` interfaces, demo backend (`-demo`). |
| `midi_windows.go` | winmm (no cgo). Works with loopMIDI and Windows MIDI Services loopbacks. |
| `midi_windows_virtual.go` | Breath Shaper's own port on Windows 11, through Windows MIDI Services (see below). |
| `midi_windows_ble.go` | Bluetooth LE MIDI instruments on Windows (see below). |
| `midi_windows_other.go` | Stub of the two files above for Windows that is not amd64. |
| `blemidi.go` | Decoder of Bluetooth MIDI packets, for any system. |
| `midi_linux.go` | ALSA sequencer (cgo, `libasound2-dev`). Creates its own virtual output port. |
| `midi_darwin.go` | CoreMIDI (cgo, Apple frameworks only). Creates its own virtual source "Breath Shaper Out". |
| `midi_darwin_test.go` | Tests of the CoreMIDI packet splitter (macOS only). |
| `app_darwin.go` | When started from `Breath Shaper.app`, moves the program to the background (see below). |
| `midi_other.go` | Stub for other systems. |
| `main.go` | Local HTTP server, settings file, opens the window (Edge/Chrome `--app`, else default browser). |

## Build

```
cd app
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "Breath Shaper.exe" .
CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o breath-shaper-linux-x86_64 .      # on Linux
sh build-macos.sh                                                                           # on a Mac
```

`build-macos.sh` needs the Xcode Command Line Tools (`xcode-select --install`). It builds `breath-shaper-macos`, a universal binary (arm64 + x86_64, joined with `lipo`), and a minimal `Breath Shaper.app` around it, both with an ad-hoc signature (`codesign -s -`). It sets `-mmacosx-version-min=13.0` for the C parts: without it the binary would require the macOS version of the SDK used to build. 13.0 is the minimum of Go 1.25 and later; an older Go can target older macOS versions.

The Windows download also contains `Windows.Devices.Midi2.dll` (see below).

Run `-demo` to try the window without MIDI hardware, and `-no-window` to stop it from opening a browser.

## Windows notes

`midi_windows_virtual.go` and `midi_windows_ble.go` call the Windows Runtime directly through COM: `comObj.call(slot, …)` runs function number `slot` of an interface, in the order of Microsoft's metadata (`.winmd`), and `eventHandler` is a COM object made in Go for the events. The interface identifiers come from the same metadata. Long operations are polled through `IAsyncInfo`.

**Own port.** Only the API `Windows.Devices.Midi2` can create one. `RoGetActivationFactory` finds it when Windows has it; otherwise `DllGetActivationFactory` of `Windows.Devices.Midi2.dll`, next to the program, is used. That file is `runtimes/win-x64/native/Windows.Devices.Midi2.dll` of Microsoft's NuGet package `Windows.Devices.Midi2` 0.99.107-preview.15, from the [release inbox-preview-15](https://github.com/microsoft/MIDI/releases/tag/inbox-preview-15) (SHA-256 of the DLL: `3fffebb5809c2621c27d21acea5f778e5a691850189d8750ad5cfbe218a24d94`). Microsoft's conditions for shipping it: only on Windows 11 25H2 (build 26200) or later (`virtualMinBuild`), tell the users that it is a preview (the page and the README do), follow newer previews, and remove it once Windows has the API.

- The port is created the first time it is chosen and lives until the program ends, because a DAW looks for ports only when it starts.
- `tearDown` must finish before the program exits, or the MIDI service can stay stuck until the next restart. All calls have a time limit.
- `virtual-port.starting`, in the settings folder, exists only during the creation. If the program finds it at launch, the last try ended the program, and the port is left out once.

**Bluetooth.** `scan` finds instruments that advertise the MIDI service, `bleLink.open` connects (device, `GattSession` with `MaintainConnection`, service, characteristic, notifications) and `bleInput.run` connects again when the instrument comes back. Known instruments are in `bluetooth.json`, next to the settings. The instrument is not paired; one that insists on pairing is not supported yet. `ThroughputOptimized` (Windows 11) shortens the time between packets, to about 15 ms with the Travel Clarinet.

Both files write to `virtual-port.log` next to the program, if that file already exists.

## macOS notes

`midi_darwin.go` follows `midi_linux.go`:

- `Ports()`: inputs are the CoreMIDI sources, outputs are **Breath Shaper (virtual output)** followed by the destinations, by display name (`kMIDIPropertyDisplayName`). Ports whose name starts with "Breath Shaper" are left out, so the program cannot be connected to itself.
- One `MIDIClientRef` for the whole program. It is created on its own OS thread, which then runs a `CFRunLoop`: CoreMIDI updates the device list of a program through that run loop, so without it a controller plugged in after launch would not appear. Apple advises against disposing clients; input ports, output ports and the virtual source are created and disposed for each session.
- Input uses the legacy `MIDIInputPortCreate` with a C read callback that calls the exported Go function `bsMIDIRead`. The session is passed as an integer id, not a Go pointer. `midiParser` splits packets into single messages with `msgLen`, drops SysEx (which may span several packets) and passes realtime bytes on their own.
- The virtual output is `MIDISourceCreate` + `MIDIReceived`, with a fixed `kMIDIPropertyUniqueID` so DAWs recognise the port after a restart. A real destination uses `MIDIOutputPortCreate` + `MIDISend`.
- `Close()` can be called twice and races safely with `Send` and with the read callback: `recv` is never called after `Close()` returns. Like `midiOutReset` on Windows, it sends All Notes Off (CC123) on the 16 channels before disposing the ports.
- The legacy calls are deprecated since macOS 11 but still supported; `-Wno-deprecated-declarations` keeps the build quiet.

`Breath Shaper.app` has `LSUIElement` (no Dock icon). Started from the app, `app_darwin.go` restarts the program in the background and the first copy exits: macOS then does not consider the app open, so opening it again starts a copy that finds the running one and shows its window. The window's **Quit** button stops the program.

## Android / iOS

The Android app is in `android/` (see its [README](android/README.md)). It uses the same page and a Java copy of `engine.go`; `android/test/run.sh` checks that both give the same result. iOS: not started. A CoreMIDI virtual source or an AUv3 MIDI processor would do.
