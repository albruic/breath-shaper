# Breath Shaper 2.2

Breath and velocity shaping **for all MIDI wind controllers**.

Designed with and for the Odisei Travel Clarinet. It works with any controller that sends breath as a MIDI CC.

```
wind controller  →  Breath Shaper  →  virtual MIDI port  →  your DAW / virtual instruments
```

**[Download the latest version](../../releases/latest)** Under *Assets*, take the file for your system: `Windows`, `Linux`, `macOS` or `Android`. If a system is missing there, its last version is in the [older releases](../../releases).

Other languages: [Français](LISEZ-MOI.md) · [Español](LEEME.md)

<img src="docs/breath-shaper-en.png" width="640" alt="The Breath Shaper window: MIDI ports, saved settings, pitch, breath, velocity, output filter and monitor">

## New in 2.2

- **Windows 11 (25H2 or later): Breath Shaper creates its own MIDI port.** loopMIDI is no longer needed.
- **Bluetooth instruments on Windows**, without any other program.
- **Android app** (USB and Bluetooth).
- **Attack wait**: detached notes get the strength of the real attack instead of an almost random one, and stray notes at the end of a note disappear.
- **18 examples** to start from (piano, bass, wind, strings, synth…), and **your own settings saved** as buttons, one per sound.
- **Octave and transposition**.
- **Output channel and filter**: choose the MIDI channel, and block notes, program changes, pitch bend, aftertouch or CC numbers.

## Why

Most virtual instruments and presets are made for keyboards. They react to **velocity** and ignore **breath** (CC2). With a wind controller this gives two problems:

- Notes started softly, especially detached notes, arrive with a very low velocity and sound too weak or are not heard at all.
- The usual fix is a **fixed velocity**. It makes every note playable, but every attack then sounds the same: the accent is lost.

Breath Shaper keeps the velocity variable, so you keep the accent. It also gives it a minimum (the **base**) and a curve. It reshapes the breath too (range, curve, smoothing) and can copy it to Expression (CC11), Volume (CC7) or Aftertouch for instruments that ignore CC2.

## What is in the package

There is one download for each system. Those for computers also contain the DAW scripts and the guides in English, French and Spanish.

| File | What it is |
|---|---|
| `Breath Shaper.exe` | Windows 10/11 (64-bit) app. Nothing to install. |
| `Windows.Devices.Midi2.dll` | Microsoft's MIDI software, needed for Breath Shaper's own port on Windows 11. Keep it next to `Breath Shaper.exe`. |
| `Breath-Shaper-x.y.z-Android.apk` | App for Android 8 or later. |
| `breath-shaper-linux-x86_64` | Linux (64-bit) app. |
| `Breath Shaper.app` | macOS 13 or later app (Apple silicon and Intel). |
| `breath-shaper-macos` | The same Mac program without the app wrapper, to start from Terminal. |
| `daw-scripts/Breath Shaper (Logic Scripter).js` | The same processing inside **Logic Pro** (Mac), with no app and no virtual port. |
| `daw-scripts/Breath Shaper.jsfx` | The same processing inside **REAPER** (Windows, Mac, Linux), with no app and no virtual port. |
| `app/` (GitHub) | Source code (Go), for developers. |

## Installation

### Windows 11 (version 25H2 or later)

Breath Shaper creates its own MIDI port, so **nothing else needs to be installed**.

1. Unzip the download anywhere, for example in your Documents. Keep `Breath Shaper.exe` and `Windows.Devices.Midi2.dll` together.
2. Double-click `Breath Shaper.exe`. The first time, Windows may show "Windows protected your PC" because the app is not signed: click **More info › Run anyway**.
3. Two windows open: a small black one (keep it open while you play, close it to stop) and the Breath Shaper window.
4. **Input**: choose your controller (e.g. *Travel Clarinet*). **Output**: choose **Breath Shaper (virtual output)**. Click **Start**.
5. **Then** start your DAW: most DAWs look for MIDI ports only when they start. Enable the input **Breath Shaper** and disable your controller itself (see *DAW setup* below).

To see your version of Windows, press Windows+R, type `winver` and press Enter.

This port uses a **preview** of Microsoft's new MIDI software (Windows MIDI Services), which Microsoft lets apps include until it is part of Windows. If MIDI stops working in all your programs, restart the computer and install the latest Windows updates: Microsoft has fixed a fault that could freeze MIDI when a program closed its port.

### Windows 10, or an older Windows 11

1. Install **loopMIDI** (free, by Tobias Erichsen: https://www.tobias-erichsen.de/software/loopmidi.html), start it and create a port called *Breath Shaper*.
2. Start `Breath Shaper.exe` as above. Input: your controller. Output: the loopMIDI port *Breath Shaper*. Click **Start**.
3. In your DAW, enable the loopMIDI port *Breath Shaper* as input and disable your controller.

On Windows 11, the "loopback" ports of Windows also work if you have them: output **Default App Loopback (A)** in Breath Shaper, input **Default App Loopback (B)** in the DAW.

On Windows 10, a MIDI port can usually be opened by only one program at a time. So your DAW must not open the controller itself, or Breath Shaper will not be able to open it.

### Bluetooth on Windows

Windows does not show Bluetooth MIDI instruments to most music programs, so Breath Shaper connects to them itself. Your computer needs Bluetooth; you do not have to pair the instrument in the Windows settings.

1. Switch the instrument on, and disconnect it from your phone, your tablet and any other app.
2. Click **Search for a Bluetooth instrument**. After a few seconds it appears in the **Input** list with "(Bluetooth)" after its name.
3. Click **Start** and wait for the green light.

The instrument stays in the list for next time. If it is switched off or goes out of range, Breath Shaper ends the held notes and connects again when it comes back. Bluetooth adds a small delay: for recording, a USB cable is safer. Tested with the Travel Clarinet on Windows 11.

### Linux

1. Make the file executable: `chmod +x breath-shaper-linux-x86_64`, then start it: `./breath-shaper-linux-x86_64`.
2. The window opens in Chrome/Chromium/Edge if one of them is installed, otherwise in your default browser.
3. **Input**: your controller. **Output**: **Breath Shaper (virtual output)**. Click **Start**.
4. In your DAW, use the MIDI input **Breath Shaper Out**. It is an ALSA sequencer port: REAPER and Bitwig see ALSA ports directly. For JACK-only applications, the port must be bridged to JACK (PipeWire usually does it; otherwise use a2jmidid).

### macOS (13 Ventura or later, Apple silicon or Intel)

Breath Shaper creates its own virtual MIDI port, so **nothing else needs to be installed** (no IAC bus).

1. Unzip the download and move **Breath Shaper.app** to your Applications folder.
2. The first time, macOS blocks the app because it is not notarized by Apple:
   - **macOS 15 Sequoia and later**: double-click the app and click **Done**. Open **System Settings › Privacy & Security**, scroll down to *"Breath Shaper" was blocked* and click **Open Anyway**, then confirm.
   - **macOS 13 and 14**: right-click (or Control-click) the app, choose **Open**, then click **Open**.
   - Or, in Terminal: `xattr -dr com.apple.quarantine "/Applications/Breath Shaper.app"`.
3. The window opens in Chrome or Edge if one of them is installed, otherwise in Safari. The app has no Dock icon: click **Quit** in the window to stop it. If you close the window, open the app again to get it back.
4. **Input**: your controller. **Output**: **Breath Shaper (virtual output)**. Click **Start**.
5. In your DAW, use the MIDI input **Breath Shaper Out** and disable your controller itself (see *DAW setup* below). Logic Pro sees new MIDI inputs automatically.

**Bluetooth instruments**: connect them first in **Audio MIDI Setup** (in *Applications › Utilities*). They then appear in the **Input** list like the others.

`breath-shaper-macos` is the same program for Terminal: `./breath-shaper-macos` (Ctrl+C to stop).

You can also do without the app: in **Logic Pro** use the Scripter script, in **REAPER** the JSFX script (see *Inside your DAW*).

### Android (8 or later)

1. On your phone or tablet, download `Breath-Shaper-x.y.z-Android.apk` and open it. Android asks for permission to install apps from this source (your browser or file manager), because the app does not come from the Play Store.
2. Connect your instrument with a USB cable, or tap **Search for a Bluetooth instrument**. Choose it as **Input**, keep **Breath Shaper (virtual output)** as output and tap **Start**.
3. In your music app, choose **Breath Shaper** as the MIDI input. Breath Shaper keeps running in the background.

Tested with **BandLab**. **Cubasis** does not work: it does not see the MIDI ports of other apps. The app needs no Internet access and sends nothing.

### iOS

Not available yet.

## The window

### MIDI ports

- **Input**: your wind controller.
- **Output**: the virtual port that your DAW will read.
- **Search for a Bluetooth instrument** (Windows and Android): adds it to the input list.
- **Start / Restart**: connect. **Stop**: disconnect. The green light shows that it is running.
- Settings are saved automatically. Next time, Breath Shaper starts with the same ports.

### Saved settings and examples

- **Start from an example**: choose the kind of sound you play (piano, electric bass, wind, strings, pad…). Breath Shaper loads settings that suit it. Over Bluetooth the notes wait a little less, to make up for the delay. The examples are starting points: try several and adjust them **by ear**.
- **Save**: type a name and press **Save**. Your settings become a button, one per sound. After a change, press **Update** to keep it.
- **Neutral**: breath and velocity go through unchanged. Use it for synths already made for wind controllers. Even there, the example *Presets made for wind controllers* is worth a try: many of them respond better with it.

### Pitch

- **Octave**: moves everything up or down, for example −2 for an electric bass. Saved with each sound.
- **When you play a C, you hear**: transposes everything, for example to B♭ to read B♭ clarinet parts. It stays the same when you change sound.

### Breath

| Setting | Neutral | What it does |
|---|---|---|
| Breath CC in | 2 | CC on which your controller sends breath (Travel Clarinet: 2). |
| Breath CC out | 2 | CC sent to the DAW. Keep 2 (Breath) unless an instrument needs another. |
| Input min 🟢 | 0 | Breath below this counts as silence. Raise it to ignore a small leak or noise. |
| Input max 🟢 | 127 | Breath that gives full output. Lower it if you cannot reach the top without forcing. |
| Curve | 1.00 | 1 = unchanged. Below 1, soft breath already gives more; above 1, you must blow harder. |
| Output min | 0 | Keep 0 so that the sound can close completely. |
| Output max | 127 | Lower it to limit the maximum level or brightness. |
| Smoothing (ms) | 0 | Smooths quick breath changes. Does not delay velocity. |
| Also send as CC11 / CC7 / Aftertouch | off | Copies the shaped breath for instruments that ignore CC2. CC7 moves the track volume: usually leave it off. |

The **Reset breath to neutral** link puts all of these back to the neutral values, so the breath passes unchanged.

### Velocity: three modes, three colours

| Mode | Colour | What it does |
|---|---|---|
| Controller velocity, reshaped | 🔵 blue | Keeps the velocity of your controller (the accent) and reshapes it with min, max and curve. |
| Fixed velocity | 🟠 orange | Every note gets the same velocity. |
| Velocity from breath | 🟢 green | Velocity is the breath value at the moment the note starts, scaled between min and max. |

The coloured dots next to each setting show which modes use it. Settings that the selected mode does not use are greyed out.

| Setting | Used by | What it does |
|---|---|---|
| Fixed value | 🟠 | Velocity of every note in fixed mode. |
| Velocity min (base) | 🔵 🟢 | No note will be softer than this. **This is the main fix for weak or silent attacks.** |
| Velocity max | 🔵 🟢 | No note will be louder than this. |
| Velocity curve | 🔵 🟢 | 1 = linear. Below 1, moderate playing already gives strong velocities. |
| Attack wait (ms) | 🔵 🟠 🟢 | Holds the first note for a few milliseconds, until the breath shows how strong the attack really is. 0 = off. |

**Why wait?** A wind controller often sends the note when the breath has barely started, so the velocity of a detached note is almost random. With a wait of 5 to 15 ms, Breath Shaper gives the note the strength of the real attack, and removes the tiny stray notes that some controllers send at the end of a note. Slurred notes are never delayed. If the delay bothers you, lower it.

Input min and Input max (🟢) are also used by *Velocity from breath*.

**Good starting point:** the example that is closest to your sound. Then play soft detached notes: raise Velocity min until none are too weak, and stop before soft notes all sound the same. If strong and soft attacks do not differ enough, lower Velocity min or raise the Velocity curve.

**Softer attack:** the curve and smoothing also change the feel of a patch. With some smoothing (and a breath curve above 1), a plucky or very percussive patch gets a slower, pad-like attack, while fast and precise patches stay good for staccato.

### Output channel and filter

- **MIDI channel**: sends everything on one channel. Useful when an app listens to your controller and to Breath Shaper at the same time and plays each note twice: set the app to this channel only.
- **Do not pass on from the instrument**: blocks notes, program and bank changes, pitch bend, aftertouch or the CC numbers you list (for example `1, 64, 102-119`).
- **Notes › except from… to…**: lets a range of notes through. Block all notes to send only the breath (for example to play the notes on a keyboard), or let your real range through to get rid of stray low notes.
- **Examples from users**: an Artinoise Zefiro that sends only the breath, while the notes come from another instrument. Or a foot controller whose program changes also switched the sounds of the Cherry Audio plugins: one filter here replaces a filter in every patch of the live host (Cantabile).
- The last note and the last other message received are shown there, so that you can see what your instrument sends.

### Monitor

The window shows the breath received and sent, the velocity of the last note (received → sent), and the curves: breath in orange, velocity in the colour of the selected mode.

## DAW setup

The principle is the same everywhere:

1. Enable the virtual port as a MIDI input: *Breath Shaper* on Windows 11 and Android, *Breath Shaper Out* on macOS and Linux, or the loopMIDI port.
2. **Disable your controller itself** in the DAW. Otherwise every note arrives twice: once raw and once shaped.

Menu names may differ slightly between versions.

- **Ableton Live**: *Settings › Link, Tempo & MIDI*. In *MIDI Ports*, turn **Track** on for the virtual port input and off for your controller. Live's own devices do not react to CC2 by themselves: map CC2 with MIDI Map mode (Ctrl/Cmd+M) or use the *Also send as CC11* option.
- **Bitwig Studio**: *Settings › Controllers*. Add a *Generic MIDI Keyboard* whose input is the virtual port, and remove the one that uses your controller.
- **Cubase / Nuendo**: *Studio › Studio Setup › MIDI Port Setup*. Untick *In 'All MIDI Inputs'* for your controller and keep it for the virtual port.
- **FL Studio**: *Options › MIDI settings*. Enable the virtual port in the input list and disable your controller. If a sound ignores the breath, tick *Also send as CC7*: a user links it to the volume this way.
- **GarageBand (Mac, 10.4 or later)**: *GarageBand › Settings › Audio/MIDI*. In *MIDI Controller*, choose **Breath Shaper Out**. This comes from Apple's guide and has not been tried with Breath Shaper yet: tell us if it works.
- **Logic Pro (Mac)**: either use the Scripter script below (no port setup is needed), or the app: in *Logic Pro › Settings › MIDI › Inputs*, keep **Breath Shaper Out** on and turn your controller off.
- **REAPER**: either use the JSFX script, or *Options › Preferences › MIDI Inputs*: enable the virtual port and disable your controller.
- **Reason**: *Edit › Preferences › MIDI*. Point the keyboard or surface that used your controller to the virtual port, and untick your controller in *Easy MIDI Inputs*. Leave *Also send as CC7* off: in Reason it also changes the metronome volume.
- **Studio One**: *Options (Mac: Preferences) › External Devices*. Add a new keyboard that receives from the virtual port, and remove or disable the one that uses your controller.

### Synths and presets

Most wind presets listen to CC2. In a synth with macros (Serum 2, Vital, Massive…), assign CC2 to the macro that opens the sound, often Macro 1 ("breath").

Played with Breath Shaper so far: Serum 2, Nefesynth1, Airtek, Arturia Analog V, and in Reason: Objekt, Friktion, Radical Piano, Algoritm, Polytone, Thor, Europa, Grain and Subtractor.

## Inside your DAW (no app, no virtual port)

The scripts do the same breath and velocity shaping as the app. They do not have the novelties of version 2.2 yet (attack wait, pitch, saved settings, filter).

### Logic Pro: Scripter

1. On the software instrument track, click a **MIDI FX** slot and choose **Scripter**.
2. Click **Open Script in Editor**, replace everything with the contents of `Breath Shaper (Logic Scripter).js`, then click **Run Script**.
3. Save it as a Scripter preset to reuse it. The breath and velocity settings are all there, except smoothing.

### REAPER: JSFX

1. *Options › Show REAPER resource path in explorer/finder*, then copy `Breath Shaper.jsfx` into the **Effects** folder.
2. On the instrument track, add **JS: Breath Shaper** as the first effect, before the instrument, or as input FX.

Both scripts were tested by a user in Logic Pro 13 and REAPER 7 on an Apple silicon Mac: their results match version 2.1 of the app exactly. Feedback is welcome.

## Troubleshooting

- **No sound / nothing moves in the monitor**: check that the input is your controller and that it is started (green light). On Windows 10, close the DAW, start Breath Shaper first, then the DAW.
- **"cannot open input"**: another program is using the controller (often the DAW). Disable it there, or close that program.
- **Notes twice / flanging**: the DAW still receives your controller directly. Disable it in the DAW.
- **The DAW does not list "Breath Shaper"** (Windows 11): check that the output is *Breath Shaper (virtual output)*. After an update from 2.1, it stays on loopMIDI until you change it. Then restart the DAW. Look among the MIDI inputs: Breath Shaper is not a plugin. If the page says that it cannot create its own port, the reason is written under the ports.
- **Bluetooth: nothing found**: switch the instrument on and disconnect it from your phone and from any other app, then search again.
- **An old version opens**: click **Quit** in its window first. Closing the window with the cross does not stop the program.
- **The metronome of Reason follows the breath**: untick *Also send as CC7*.
- **Something else on Windows**: create an empty file named `virtual-port.log` next to `Breath Shaper.exe`, start again and reproduce the problem. Breath Shaper writes what happens there; send it with your report.
- **The window was closed**: start Breath Shaper again. It shows the window of the running copy.
- **Settings file**: Windows `%AppData%\Breath Shaper\settings.json`, Linux `~/.config/Breath Shaper/settings.json`, macOS `~/Library/Application Support/Breath Shaper/settings.json`.

## Technical notes

- Every other message (note off, pitch bend, other CCs, program change…) passes through unchanged, unless you block it. SysEx is not passed.
- Breath values are sent only when they change.
- *Velocity from breath* uses the last breath value received before the note, without smoothing.
- The window is a local page (`http://127.0.0.1:47290`). It accepts no connection from other computers or from web sites.

## Thanks

To Shawn, Julien, MusicTeam365 and everyone who sent ideas, tests and feedback. The Bluetooth connection on Windows follows the order of steps worked out by [Perfect Bluetooth MIDI for Windows](https://github.com/mayerwin/Perfect-Bluetooth-MIDI-For-Windows) (Erwin Mayer, MIT licence). `Windows.Devices.Midi2.dll` is part of [Windows MIDI Services](https://aka.ms/midi) (Microsoft, MIT licence).
