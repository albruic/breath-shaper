# Breath Shaper for iPhone and iPad - developer notes

*[En español](LEEME.md)*

Status: **first version, never tried on a real iPhone or iPad, nor with a real instrument.** It builds, and the tests below pass in the simulator. iOS 15 or later. No library, no network access. MIT licence, like the rest of the project: you may use all of it, or only the engine, in your own app, commercial or not, if you keep the licence notice.

```
instrument (USB: CoreMIDI, or Bluetooth: CoreBluetooth) -> Hub -> Processor -> virtual MIDI port "Breath Shaper" -> synth apps
```

| File (`BreathShaper/...`) | Role |
|---|---|
| `Engine.swift` | Port of `app/engine.go`: settings, shaping, `Processor`, its clock, and the MIDI parsers (stream and Bluetooth). Needs only Foundation. Keep it in step with the Go version: `test/run.sh` compares them. |
| `Hub.swift` | Settings files, port lists, connection, reconnection. |
| `MIDIPorts.swift` | CoreMIDI: lists, reading, sending, the virtual port. |
| `BluetoothMIDI.swift` | Finds and plays Bluetooth MIDI instruments with CoreBluetooth. |
| `KeepAlive.swift` | Keeps the app running behind the synth app, by playing silence. |
| `App.swift` | A web view with `app/ui/index.html`, the same page as the other versions. The page calls `webkit.messageHandlers.breathShaper` instead of the local web server. |

## Build

Open `BreathShaper.xcodeproj` with Xcode 16 or later, choose your team under Signing & Capabilities, and run. The project uses `../app/ui/index.html`, so clone the whole repository.

## Only the engine

`Engine.swift` is enough to put the processing in another app:

```swift
var settings = Settings()
settings.attack_ms = 15   // wait for the real attack
settings.vel_min = 65     // soft attacks stay audible
let processor = Processor(settings)
processor.setOutput { message in /* send [UInt8] to the synth */ }
ProcessorClock(processor).start()   // attack wait and smoothing

processor.handle([0xB0, 2, 80])     // each complete message from the instrument, from any thread
processor.update { $0.curve = 1.5 } // even in the middle of a note
```

`README-DEV.md`, at the top of the repository, explains what each setting does and why.

## Try these first on a real device

None of this can be seen in a simulator:

1. **A real instrument over Bluetooth.** Search, connect, play, switch the instrument off and on again.
2. **A real instrument over USB**, with Apple's Lightning to USB adapter on older devices.
3. **Playing in another app for a long time**, screen on and off. iOS suspends hidden apps. The app declares the `audio` background mode and plays silence, mixed with other apps, while an instrument is connected.
4. **Notes played twice.** With USB, a synth app that listens to every input hears both the instrument and Breath Shaper. If the app cannot choose its inputs, set another MIDI channel in Breath Shaper and in the app.
5. **CC7.** The ready-made examples also send the breath as Volume (CC7), as on Android, because many phone apps ignore CC2. This may not suit every iPad app.

## Choices worth discussing

- **Bluetooth without Apple's driver.** `CABTMIDICentralViewController` would be simpler, but it shows the instrument to every app, so notes could be played twice. With CoreBluetooth only Breath Shaper hears it, and it comes back by itself. The price: iOS chooses the time between two packets, and Apple's driver may get a shorter one. This needs measuring. An instrument connected with Apple's driver by another app still appears in the input list.
- **Silence to stay alive.** App Review may ask why the app plays audio in the background. An app that makes sound itself, such as the instrument maker's own, does not have this problem.
- **A web page as the window.** It keeps all versions identical. An app that takes only the engine does not need it.

## Tests

- `sh test/run.sh`: feeds the same random settings, messages and Bluetooth packets to the Go and Swift engines and compares the output. Needs Go, Python and Swift.
- `BreathShaperTests` (Xcode, simulator): real CoreMIDI between a virtual instrument, the app and a listener: playing, stopping, unplugging during a note, saved settings, the page.
- `sh test/background.sh`: does the app go on playing while another one is in front? In the simulator only. On 31 December 2026, after 30 seconds behind the Settings app, all 815 messages arrived, with a median delay of 0.3 ms. The same test without `KeepAlive.swift` received nothing any more after 4 seconds, so the silence is needed and it works there.

`.github/workflows/ios.yml` runs all of them on GitHub's Macs.
