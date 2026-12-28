# Breath Shaper for Android - developer notes

Status: first public version (2.2.0), tested on one Samsung tablet. Android 8 or later. No library, no Internet permission.

```
USB or Bluetooth LE instrument -> Hub -> Engine.Processor -> Sender -> virtual MIDI device -> synth apps
```

| File (`app/src/main/java/...`) | Role |
|---|---|
| `Engine.java` | Port of `app/engine.go` (settings, shaping, `Processor`) and the MIDI stream parser. No Android class. Keep the two in step: `test/run.sh` compares them. |
| `Hub.java` | One per process: settings, port lists, connection, reconnection. |
| `Sender.java` | Sends from its own thread, because writing to an app that hangs blocks. Ends held notes when closing. |
| `VirtualDevice.java` | The MIDI device "Breath Shaper" that other apps open (`MidiDeviceService`). Opening it starts Breath Shaper with the last ports. |
| `PlayService.java` | Foreground service: keeps the app alive behind the synth app. |
| `BluetoothSearch.java` | Finds Bluetooth LE MIDI instruments. |
| `MainActivity.java` | A WebView with `app/ui/index.html`, the same page as the desktop versions. The page calls `BreathShaperAndroid.call(path, json)` instead of the local web server. |

The version number is in `AndroidManifest.xml`; raise `versionCode` for every release.

## Build

- **Android Studio or Gradle** with Google's SDK: open this folder. (These Gradle files have not been tried yet: releases so far come from the script below.)
- **Ubuntu without Google's SDK**: `sh build-ubuntu.sh`, or `sh build-ubuntu.sh release.p12 password.txt` for a signed release. The packages it needs are listed in the script.

All releases must be signed with the same key, or Android refuses to update the app. The key is kept by the project owner and must never be committed.

## Tests

`sh test/run.sh` needs no phone: it feeds the same random messages to `engine.go` and `Engine.java` and compares the output, then runs the connection code on a small fake Android (unplugging during a note, an app that hangs, Bluetooth dropping, thousands of random starts and stops).

To see MIDI on a phone, Google's [MidiScope](https://github.com/android/midi-samples) shows what "Breath Shaper" sends.
