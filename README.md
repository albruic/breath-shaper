# Breath Shaper 2.1

Breath and velocity shaping **for all MIDI wind controllers**.

Designed with and for the Odisei Travel Clarinet. It works with any controller that sends breath as a MIDI CC.

```
wind controller  →  Breath Shaper  →  virtual MIDI port  →  your DAW / virtual instruments
```

**[Download the latest version](../../releases/latest)** Under *Assets*, take `Breath-Shaper-x.y.z-Windows-Linux.zip` or `Breath-Shaper-x.y.z-macOS.zip`.

Other languages: [Français](LISEZ-MOI.md) · [Español](LEEME.md)

## Why

Most virtual instruments and presets are made for keyboards. They react to **velocity** and ignore **breath** (CC2). With a wind controller this gives two problems:

- Notes started softly, especially detached notes, arrive with a very low velocity and sound too weak or are not heard at all.
- The usual fix is a **fixed velocity**. It makes every note playable, but every attack then sounds the same: the accent is lost.

Breath Shaper keeps the velocity variable, so you keep the accent. It also gives it a minimum (the **base**) and a curve. It reshapes the breath too (range, curve, smoothing) and can copy it to Expression (CC11), Volume (CC7) or Aftertouch for instruments that ignore CC2.

## What is in the package

There are two downloads, one for Windows and Linux and one for macOS. Both also contain the DAW scripts and the guides in English, French and Spanish.

| File | What it is |
|---|---|
| `Breath Shaper.exe` | Windows 10/11 (64-bit) app. Nothing to install. |
| `breath-shaper-linux-x86_64` | Linux (64-bit) app. |
| `Breath Shaper.app` | macOS 13 or later app (Apple silicon and Intel). |
| `breath-shaper-macos` | The same Mac program without the app wrapper, to start from Terminal. |
| `daw-scripts/Breath Shaper (Logic Scripter).js` | The same processing inside **Logic Pro** (Mac), with no app and no virtual port. |
| `daw-scripts/Breath Shaper.jsfx` | The same processing inside **REAPER** (Windows, Mac, Linux), with no app and no virtual port. |
| `app/` (GitHub) | Source code (Go), for developers. |

## Installation

### Windows 11 (version 24H2 or later, up to date)

Windows 11 now includes virtual MIDI ports ("loopbacks"), so **nothing else needs to be installed**.

1. Copy `Breath Shaper.exe` anywhere, for example to your Documents.
2. Double-click it. The first time, Windows may show "Windows protected your PC" because the app is not signed: click **More info › Run anyway**.
3. Two windows open: a small black one (keep it open while you play, close it to stop) and the Breath Shaper window.
4. **Input**: choose your controller (e.g. *Travel Clarinet*). **Output**: choose **Default App Loopback (A)**. Click **Start**.
5. In your DAW, enable the input **Default App Loopback (B)** and disable your controller itself (see *DAW setup* below).

If *Default App Loopback (A)* and *(B)* are not in the list, install the free **Windows MIDI Services Tools** from Microsoft (https://microsoft.github.io/MIDI/). Then open the **MIDI Settings** app and create the default loopback. If that is not possible, use loopMIDI as for Windows 10.

### Windows 10 (or Windows 11 without loopbacks)

1. Install **loopMIDI** (free, by Tobias Erichsen: https://www.tobias-erichsen.de/software/loopmidi.html), start it and create a port called *Breath Shaper*.
2. Start `Breath Shaper.exe` as above. Input: your controller. Output: the loopMIDI port *Breath Shaper*. Click **Start**.
3. In your DAW, enable the loopMIDI port *Breath Shaper* as input and disable your controller.

On Windows 10, a MIDI port can usually be opened by only one program at a time. So your DAW must not open the controller itself, or Breath Shaper will not be able to open it.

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

`breath-shaper-macos` is the same program for Terminal: `./breath-shaper-macos` (Ctrl+C to stop).

You can also do without the app: in **Logic Pro** use the Scripter script, in **REAPER** the JSFX script (see *Inside your DAW*).

### Android and iOS

Not available yet.

## The window

### MIDI ports

- **Input**: your wind controller.
- **Output**: the virtual port that your DAW will read.
- **Start / Restart**: connect. **Stop**: disconnect. The green light shows that it is running.
- Settings are saved automatically. Next time, Breath Shaper starts with the same ports.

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

Input min and Input max (🟢) are also used by *Velocity from breath*.

**Good starting point:** breath neutral, *Velocity from breath* or *Controller velocity, reshaped*, Velocity min about 8–20, Velocity curve about 0.75. Play soft detached notes and raise Velocity min until none are too weak. Stop before soft notes all sound the same.

**Softer attack:** the curve and smoothing also change the feel of a patch. With some smoothing (and a breath curve above 1), a plucky or very percussive patch gets a slower, pad-like attack, while fast and precise patches stay good for staccato.

### Monitor

The window shows the breath received and sent, the velocity of the last note (received → sent), and the curves: breath in orange, velocity in the colour of the selected mode.

## DAW setup

The principle is the same everywhere:

1. Enable the **other side** of the virtual port as a MIDI input: *Default App Loopback (B)*, the loopMIDI port, or *Breath Shaper Out* on macOS and Linux.
2. **Disable your controller itself** in the DAW. Otherwise every note arrives twice: once raw and once shaped.

Menu names may differ slightly between versions.

- **Ableton Live**: *Settings › Link, Tempo & MIDI*. In *MIDI Ports*, turn **Track** on for the virtual port input and off for your controller. Live's own devices do not react to CC2 by themselves: map CC2 with MIDI Map mode (Ctrl/Cmd+M) or use the *Also send as CC11* option.
- **Bitwig Studio**: *Settings › Controllers*. Add a *Generic MIDI Keyboard* whose input is the virtual port, and remove the one that uses your controller.
- **Cubase / Nuendo**: *Studio › Studio Setup › MIDI Port Setup*. Untick *In 'All MIDI Inputs'* for your controller and keep it for the virtual port.
- **FL Studio**: *Options › MIDI settings*. Enable the virtual port in the input list and disable your controller.
- **Logic Pro (Mac)**: either use the Scripter script below (no port setup is needed), or the app: in *Logic Pro › Settings › MIDI › Inputs*, keep **Breath Shaper Out** on and turn your controller off.
- **REAPER**: either use the JSFX script, or *Options › Preferences › MIDI Inputs*: enable the virtual port and disable your controller.
- **Reason**: *Edit › Preferences › MIDI*. Point the keyboard or surface that used your controller to the virtual port, and untick your controller in *Easy MIDI Inputs*.
- **Studio One**: *Options (Mac: Preferences) › External Devices*. Add a new keyboard that receives from the virtual port, and remove or disable the one that uses your controller.

## Inside your DAW (no app, no virtual port)

### Logic Pro: Scripter

1. On the software instrument track, click a **MIDI FX** slot and choose **Scripter**.
2. Click **Open Script in Editor**, replace everything with the contents of `Breath Shaper (Logic Scripter).js`, then click **Run Script**.
3. Save it as a Scripter preset to reuse it. All the settings of the app are available, except smoothing.

### REAPER: JSFX

1. *Options › Show REAPER resource path in explorer/finder*, then copy `Breath Shaper.jsfx` into the **Effects** folder.
2. On the instrument track, add **JS: Breath Shaper** as the first effect, before the instrument, or as input FX.

Both scripts were tested by a user in Logic Pro 13 and REAPER 7 on an Apple silicon Mac: their results match the app exactly. Feedback is welcome.

## Troubleshooting

- **No sound / nothing moves in the monitor**: check that the input is your controller and that it is started (green light). On Windows 10, close the DAW, start Breath Shaper first, then the DAW.
- **"cannot open input"**: another program is using the controller (often the DAW). Disable it there, or close that program.
- **Notes twice / flanging**: the DAW still receives your controller directly. Disable it in the DAW.
- **The window was closed**: start Breath Shaper again. It shows the window of the running copy.
- **Settings file**: Windows `%AppData%\Breath Shaper\settings.json`, Linux `~/.config/Breath Shaper/settings.json`, macOS `~/Library/Application Support/Breath Shaper/settings.json`.

## Technical notes

- Every other message (note off, pitch bend, other CCs, program change…) passes through unchanged. SysEx is not passed.
- Breath values are sent only when they change.
- *Velocity from breath* uses the last breath value received before the note, without smoothing.
- The window is a local page (`http://127.0.0.1:47290`). It accepts no connection from other computers or from web sites.
