import Foundation

// Breath and velocity processing. This is a line-by-line port of app/engine.go: same settings, same
// formulas, same order of messages. It uses no iOS class, so it can be tested against the Go version
// (see ios/test/run.sh) and reused in another app: create a Processor, give it an output, call
// handle() for each incoming message and run its clock (see ProcessorClock below).

/// Field names are the JSON keys of the other versions, so that settings files can be exchanged.
struct Settings {
    var in_port = "", out_port = "", lang = ""
    var vel_mode = "curve" // "curve" | "fixed" | "breath"
    var breath_cc_in = 2, breath_cc_out = 2
    var in_min = 0, in_max = 127, out_min = 0, out_max = 127
    var curve = 1.0, vel_curve = 1.0
    var smoothing_ms = 0
    var copy_cc11 = false, copy_cc7 = false, copy_aftertouch = false
    var vel_fixed = 100, vel_min = 1, vel_max = 127
    var attack_ms = 0 // 0 = off
    var transpose = 0, octave = 0 // semitones -11..11, octaves -4..4
    var out_channel = 0 // 0 = same as the instrument, 1..16
    var block_program = false, block_bend = false, block_aftertouch = false
    var block_cc = "" // "1, 64, 102-119"
    var block_notes = false
    var keep_from = -1, keep_to = -1 // these notes pass even so; -1 = none
    var presets: [Any] = [] // [{name, values}], used by the window only

    /// Keeps every value in a valid range.
    mutating func sanitize() {
        breath_cc_in = clamp(breath_cc_in, 0, 127)
        breath_cc_out = clamp(breath_cc_out, 0, 127)
        in_min = clamp(in_min, 0, 127)
        in_max = clamp(in_max, 0, 127)
        out_min = clamp(out_min, 0, 127)
        out_max = clamp(out_max, 0, 127)
        curve = clamp(curve, 0.05, 8)
        smoothing_ms = clamp(smoothing_ms, 0, 1000)
        if vel_mode != "fixed" && vel_mode != "breath" { vel_mode = "curve" }
        vel_fixed = clamp(vel_fixed, 1, 127)
        vel_min = clamp(vel_min, 1, 127)
        vel_max = clamp(vel_max, 1, 127)
        vel_curve = clamp(vel_curve, 0.05, 8)
        attack_ms = clamp(attack_ms, 0, 200)
        transpose = clamp(transpose, -11, 11)
        octave = clamp(octave, -4, 4)
        out_channel = clamp(out_channel, 0, 16)
        block_cc = formatCCs(parseCCs(block_cc))
        keep_from = clamp(keep_from, -1, 127)
        keep_to = clamp(keep_to, -1, 127)
        if keep_from < 0 {
            keep_to = -1
        } else if keep_to < 0 {
            keep_to = keep_from
        } else if keep_to < keep_from {
            swap(&keep_from, &keep_to)
        }
    }

    /// The breath from which a note may start when the attack wait is on: a little above what
    /// counts as silence, so that the last flutter of a phrase does not play a note.
    var gate: Int { clamp(in_min + 12, 1, 127) }

    /// Changes the settings named in a JSON object; the others stay as they are.
    mutating func apply(_ json: [String: Any]) {
        func set(_ key: String, _ field: inout String) { if let v = json[key] as? String { field = v } }
        func set(_ key: String, _ field: inout Int) {
            if let v = json[key] as? NSNumber { field = Int(clamp(v.doubleValue, -1e6, 1e6)) }
        }
        func set(_ key: String, _ field: inout Double) { if let v = json[key] as? NSNumber { field = v.doubleValue } }
        func set(_ key: String, _ field: inout Bool) { if let v = json[key] as? NSNumber { field = v.boolValue } }
        set("in_port", &in_port); set("out_port", &out_port); set("lang", &lang); set("vel_mode", &vel_mode)
        set("breath_cc_in", &breath_cc_in); set("breath_cc_out", &breath_cc_out)
        set("in_min", &in_min); set("in_max", &in_max); set("out_min", &out_min); set("out_max", &out_max)
        set("curve", &curve); set("smoothing_ms", &smoothing_ms); set("attack_ms", &attack_ms)
        set("copy_cc11", &copy_cc11); set("copy_cc7", &copy_cc7); set("copy_aftertouch", &copy_aftertouch)
        set("vel_fixed", &vel_fixed); set("vel_min", &vel_min); set("vel_max", &vel_max); set("vel_curve", &vel_curve)
        set("transpose", &transpose); set("octave", &octave); set("out_channel", &out_channel)
        set("block_program", &block_program); set("block_bend", &block_bend)
        set("block_aftertouch", &block_aftertouch); set("block_cc", &block_cc)
        set("block_notes", &block_notes); set("keep_from", &keep_from); set("keep_to", &keep_to)
        if let v = json["presets"] as? [Any] { presets = v }
    }

    var json: [String: Any] {
        ["in_port": in_port, "out_port": out_port, "lang": lang, "vel_mode": vel_mode,
         "breath_cc_in": breath_cc_in, "breath_cc_out": breath_cc_out,
         "in_min": in_min, "in_max": in_max, "out_min": out_min, "out_max": out_max,
         "curve": curve, "smoothing_ms": smoothing_ms, "attack_ms": attack_ms,
         "copy_cc11": copy_cc11, "copy_cc7": copy_cc7, "copy_aftertouch": copy_aftertouch,
         "vel_fixed": vel_fixed, "vel_min": vel_min, "vel_max": vel_max, "vel_curve": vel_curve,
         "transpose": transpose, "octave": octave, "out_channel": out_channel,
         "block_program": block_program, "block_bend": block_bend, "block_aftertouch": block_aftertouch,
         "block_cc": block_cc, "block_notes": block_notes, "keep_from": keep_from, "keep_to": keep_to,
         "presets": presets]
    }
}

func clamp<T: Comparable>(_ v: T, _ lo: T, _ hi: T) -> T { v < lo ? lo : v > hi ? hi : v }

private let ccRange = try! NSRegularExpression(pattern: "([0-9]{1,3})(?:[ \\t\\n\\f\\r]*[-\u{2013}][ \\t\\n\\f\\r]*([0-9]{1,3}))?")

/// Reads "1, 64, 102-119". From 120 on they are not controllers but orders such as All Notes Off,
/// which always pass.
func parseCCs(_ text: String) -> [Bool] {
    var set = [Bool](repeating: false, count: 120)
    for m in ccRange.matches(in: text, range: NSRange(text.startIndex..., in: text)) {
        guard let r = Range(m.range(at: 1), in: text), let a = Int(text[r]) else { continue }
        let b = Range(m.range(at: 2), in: text).flatMap { Int(text[$0]) } ?? a
        for n in min(a, b)...max(a, b) where n < 120 { set[n] = true }
    }
    return set
}

func formatCCs(_ set: [Bool]) -> String {
    var parts: [String] = []
    var n = 0
    while n < 120 {
        if set[n] {
            var last = n
            while last < 119 && set[last + 1] { last += 1 }
            if last < n + 2 {
                parts.append(String(n))
            } else {
                parts.append("\(n)-\(last)")
                n = last
            }
        }
        n += 1
    }
    return parts.joined(separator: ", ")
}

/// Maps a 0..127 value through input range, power curve and output range.
func shapeValue(_ raw: Int, _ inMin: Int, _ inMax: Int, _ curve: Double, _ outMin: Int, _ outMax: Int) -> Double {
    var x = 0.0
    if inMax <= inMin {
        if raw >= inMax { x = 1 }
    } else {
        x = Double(clamp(raw, inMin, inMax) - inMin) / Double(inMax - inMin)
    }
    return Double(outMin) + Double(outMax - outMin) * pow(x, max(0.05, curve))
}

/// Outgoing note-on velocity (1..127) for an incoming velocity above 0.
func shapeVelocity(_ vel: Int, _ s: Settings, _ breathRaw: Int) -> Int {
    let out: Double
    switch s.vel_mode {
    case "fixed": out = Double(s.vel_fixed)
    case "breath": out = shapeValue(breathRaw, s.in_min, s.in_max, s.vel_curve, s.vel_min, s.vel_max)
    default: out = shapeValue(vel, 1, 127, s.vel_curve, s.vel_min, s.vel_max)
    }
    return clamp(Int(out.rounded()), 1, 127)
}

/// Length of a message from its status byte.
func messageLength(_ status: UInt8) -> Int {
    switch status {
    case 0xC0...0xDF, 0xF1, 0xF3: return 2
    case 0x80...0xBF, 0xE0...0xEF, 0xF2: return 3
    default: return 1
    }
}

/// Controllers that would stay stuck if they were blocked while in use: modulation wheel and pedals.
private let heldCCs = [1, 64, 65, 66, 67, 68, 69]

/// Controllers that would silence or colour a sound if they stayed where the breath left them, with
/// their resting value: volume, expression, modulation.
private let restCCs = [(7, 100), (11, 127), (1, 0)]

/// This long without any note makes the next one the first of a phrase.
private let silenceMs = 10.0

/// What the window displays.
struct Monitor {
    var breathIn = 0, breathOut = 0, velIn = 0, velOut = 0, notes = 0
    /// Last message that is neither a note nor the breath: status, 2 values, blocked.
    var other = [0, 0, 0, 0]
    /// Last note received (-1: none yet); 1 = blocked, 2 = out of range once transposed.
    var note = [-1, 0]
}

/// Transforms incoming MIDI messages. Thread-safe: the public methods take the lock, the private
/// ones are called with the lock held.
final class Processor {
    typealias Output = ([UInt8]) -> Void

    private let lock = NSCondition()
    private var s: Settings
    private var out: Output?
    private var rawBreath = 0, channel = 0
    private var haveBreath = false
    private var stale = false // smoothing: something to send even if the breath does not move
    private var current = 0.0
    private var lastSent: [Int: Int] = [:]
    private var mon = Monitor()

    // Attack wait: many wind controllers send the first note of a phrase when the breath has only
    // just started, with an almost random velocity. The note is held back until the breath has been
    // above the gate for attack_ms, then gets the velocity of the real attack.
    private var pending: [[UInt8]] = []
    private var level = 0 // the breath as far as we know: breath messages can be late
    private var openMs = 0.0 // time since the breath went above the gate
    private var peak = 0 // highest breath since then
    private var idleMs = 0.0 // time since the last note ended, up to silenceMs
    private var playing = Set<Int>() // channel << 8 | note

    // Output channel and filter as applied, with what the instrument has left in use, by its own channel
    private var outChannel = 0, shift = 0 // shift in semitones
    private var noProgram = false, noBend = false, noAftertouch = false
    private var noCC = [Bool](repeating: false, count: 120)
    private var noNotes = false
    private var keepFrom = -1, keepTo = -1
    private var breathMoves = [Bool](repeating: false, count: restCCs.count) // which of restCCs
    private var breathPresses = false // the breath is also sent as aftertouch
    private var bent = [Bool](repeating: false, count: 16), pressed = [Bool](repeating: false, count: 16)
    private var heldCC = [[Bool]](repeating: [Bool](repeating: false, count: 120), count: 16)

    init(_ settings: Settings) {
        s = settings
        s.sanitize()
        updateFilter()
    }

    private func locked<T>(_ body: () -> T) -> T {
        lock.lock()
        defer { lock.unlock() }
        return body()
    }

    var settings: Settings { locked { s } }
    var monitor: Monitor { locked { mon } }

    func setOutput(_ o: Output?) {
        locked {
            if out != nil { // leave the synth as it was
                for key in playing.sorted() { send([0x80 | UInt8(key >> 8), UInt8(key & 0xFF), 0]) }
                restBreath([Bool](repeating: false, count: restCCs.count), false, true)
            }
            out = o
            lastSent = [:]
            pending = []
            playing = []
            bent = [Bool](repeating: false, count: 16)
            pressed = bent
            heldCC = [[Bool]](repeating: [Bool](repeating: false, count: 120), count: 16)
            wakeClock()
        }
    }

    /// Changes the settings, even in the middle of a note.
    func update(_ change: (inout Settings) -> Void) {
        locked {
            change(&s)
            s.sanitize()
            if s.attack_ms <= 0 { pending = [] }
            updateFilter()
            if haveBreath && s.smoothing_ms <= 0 {
                current = target()
                sendBreath()
            }
            wakeClock()
        }
    }

    private func wakeClock() {
        stale = true
        lock.broadcast()
    }

    private func send(_ message: [UInt8]) {
        guard let out = out else { return }
        var b = message
        let kind = b[0] & 0xF0
        if shift != 0 && (kind == 0x80 || kind == 0x90 || kind == 0xA0) {
            let n = Int(b[1]) + shift
            if n < 0 || n > 127 { return }
            b[1] = UInt8(n)
        }
        if outChannel > 0 && b[0] < 0xF0 { b[0] = b[0] & 0xF0 | UInt8(outChannel - 1) }
        out(b)
    }

    /// Applies new filter settings. Whatever they would leave stuck is released first: notes and
    /// controllers on the old channel, a bend that is now blocked...
    private func updateFilter() {
        let cc = parseCCs(s.block_cc)
        let moved = s.out_channel != outChannel
        let moves = restCCs.map { n, _ in s.breath_cc_out == n || n == 7 && s.copy_cc7 || n == 11 && s.copy_cc11 }
        let newShift = s.transpose + 12 * s.octave
        let shifted = newShift != shift
        if !moved && !shifted && s.block_program == noProgram && s.block_bend == noBend
            && s.block_aftertouch == noAftertouch && cc == noCC
            && moves == breathMoves && s.copy_aftertouch == breathPresses
            && s.block_notes == noNotes && s.keep_from == keepFrom && s.keep_to == keepTo { return }
        for ch in 0..<16 {
            let c = UInt8(ch)
            for n in 0..<128 {
                if (moved || shifted || noteBlocked(n, s.block_notes, s.keep_from, s.keep_to)) && playing.remove(ch << 8 | n) != nil {
                    send([0x80 | c, UInt8(n), 0])
                }
            }
            if bent[ch] && (moved || s.block_bend) {
                send([0xE0 | c, 0, 0x40])
                bent[ch] = false
            }
            if pressed[ch] && (moved || s.block_aftertouch) {
                send([0xD0 | c, 0])
                pressed[ch] = false
            }
            for n in heldCCs where heldCC[ch][n] && (moved || cc[n]) {
                send([0xB0 | c, UInt8(n), 0])
                heldCC[ch][n] = false
            }
        }
        restBreath(moves, s.copy_aftertouch, moved)
        if moved || s.block_notes { pending = [] }
        breathMoves = moves
        breathPresses = s.copy_aftertouch
        outChannel = s.out_channel
        shift = newShift
        noProgram = s.block_program
        noBend = s.block_bend
        noAftertouch = s.block_aftertouch
        noCC = cc
        noNotes = s.block_notes
        keepFrom = s.keep_from
        keepTo = s.keep_to
        lastSent = [:]
    }

    /// Puts back the controllers that the breath no longer moves.
    private func restBreath(_ moves: [Bool], _ presses: Bool, _ all: Bool) {
        if !haveBreath { return }
        for (i, (n, rest)) in restCCs.enumerated() where breathMoves[i] && (all || !moves[i]) {
            send([0xB0 | UInt8(channel), UInt8(n), UInt8(rest)])
        }
        if breathPresses && (all || !presses) { send([0xD0 | UInt8(channel), 0]) }
    }

    private func noteBlocked(_ n: Int, _ block: Bool, _ from: Int, _ to: Int) -> Bool {
        block && (n < from || n > to || from < 0)
    }

    /// Filters what is neither a note nor the breath.
    private func blocked(_ kind: Int, _ ch: Int, _ d1: Int, _ d2: Int) -> Bool {
        let b: Bool
        switch kind {
        case 0xA0: b = noAftertouch || noteBlocked(d1, noNotes, keepFrom, keepTo)
        case 0xD0: b = noAftertouch
        case 0xB0: b = d1 < 120 && (noCC[d1] || noProgram && (d1 == 0 || d1 == 32)) // 0 and 32: bank
        case 0xC0: b = noProgram
        case 0xE0: b = noBend
        default: return false
        }
        mon.other = [kind | ch, d1, d2, b ? 1 : 0]
        if b { return true }
        if kind == 0xE0 {
            bent[ch] = d1 != 0 || d2 != 0x40
        } else if kind == 0xD0 {
            pressed[ch] = d1 > 0
        } else if kind == 0xB0 && d1 < 120 {
            heldCC[ch][d1] = d2 > 0
        }
        return false
    }

    private func target() -> Double {
        shapeValue(rawBreath, s.in_min, s.in_max, s.curve, s.out_min, s.out_max)
    }

    /// Processes one complete MIDI message.
    func handle(_ msg: [UInt8]) {
        locked { process(msg) }
    }

    private func process(_ msg: [UInt8]) {
        guard let first = msg.first else { return }
        if first >= 0xF0 || msg.count < 2 {
            send(msg)
            return
        }
        let status = Int(first), kind = status & 0xF0, ch = status & 0x0F
        let d1 = Int(msg[1] & 0x7F), d2 = msg.count > 2 ? Int(msg[2] & 0x7F) : 0
        if kind == 0xB0 && d1 == s.breath_cc_in {
            let g = s.gate
            if d2 < g {
                setLevel(d2, 0)
            } else if level >= g {
                level = d2
                peak = max(peak, d2)
            } else if d2 > rawBreath { // a lower value would be a late one, from a breath that stops
                setLevel(d2, d2)
            }
            rawBreath = d2
            channel = ch
            haveBreath = true
            mon.breathIn = d2
            if s.smoothing_ms <= 0 {
                current = target()
                sendBreath()
            } else {
                wakeClock()
            }
            fullBreath()
            return
        }
        if kind == 0x90 && d2 > 0 {
            let b = noteBlocked(d1, noNotes, keepFrom, keepTo)
            mon.note = [d1, b ? 1 : d1 + shift < 0 || d1 + shift > 127 ? 2 : 0]
            if b { return }
            if mustWait(d2) {
                pending.append(msg)
                fullBreath()
                return
            }
            noteOn(first, msg[1], d2, shapeVelocity(d2, s, rawBreath))
            return
        }
        if kind == 0x80 || kind == 0x90 {
            if noteBlocked(d1, noNotes, keepFrom, keepTo) { return }
            let key = ch << 8 | d1
            if !dropPending(key) && !playing.contains(key) && s.attack_ms > 0 && haveBreath {
                return // this note never started
            }
            playing.remove(key)
            wakeClock() // measures the silence
        }
        if blocked(kind, ch, d1, d2) { return }
        if kind == 0xB0 && d1 >= 120 { // all sound off, all notes off...
            pending = []
            playing = []
        }
        send(msg)
    }

    /// The breath has just passed the gate, or fallen below it.
    private func setLevel(_ newLevel: Int, _ newPeak: Int) {
        level = newLevel
        openMs = 0
        peak = newPeak
        if newPeak > 0 { wakeClock() }
    }

    /// Tells whether a new note is held back. The velocity of a wind controller is its breath at
    /// this very moment, so it also tells what the latest breath message does not say yet.
    private func mustWait(_ vel: Int) -> Bool {
        if s.attack_ms <= 0 || !haveBreath { return false }
        let g = s.gate, wait = Double(s.attack_ms)
        if vel < g {
            if level >= g && openMs < wait { return true } // the attack is under way
            setLevel(vel, 0)
            return true
        }
        if level < g || (playing.isEmpty && idleMs >= silenceMs && openMs >= wait) {
            setLevel(vel, vel)
        }
        return openMs < wait
    }

    private func noteOn(_ status: UInt8, _ note: UInt8, _ velIn: Int, _ velOut: Int) {
        mon.velIn = velIn
        mon.velOut = velOut
        mon.notes += 1
        playing.insert(Int(status & 0x0F) << 8 | Int(note))
        idleMs = 0
        send([status, note, UInt8(velOut)])
    }

    /// Ends the wait early when the breath is already at its maximum: waiting longer would only
    /// delay the note.
    private func fullBreath() {
        let g = s.gate, top = s.in_max <= g ? 127 : s.in_max
        if !pending.isEmpty && attackRunning && peak >= top {
            openMs = Double(s.attack_ms)
            flushPending()
        }
    }

    /// Starts the notes held back, with the velocity of the attack measured meanwhile.
    private func flushPending() {
        for n in pending {
            let vel = Int(n[2])
            noteOn(n[0], n[1], vel, shapeVelocity(max(vel, peak), s, peak))
        }
        pending = []
    }

    /// Handles the end of a note that is still held back. A very short but real note starts now, so
    /// that it is heard; anything else is forgotten. Tells whether it started.
    private func dropPending(_ key: Int) -> Bool {
        for (i, n) in pending.enumerated() where Int(n[0] & 0x0F) << 8 | Int(n[1]) == key {
            if pending.count == 1 && level >= s.gate {
                flushPending()
                return true
            }
            pending.remove(at: i)
            return false
        }
        return false
    }

    private func sendBreath() {
        let v = clamp(Int(current.rounded()), 0, 127)
        sendOnce(0xB0, s.breath_cc_out, v)
        if s.copy_cc11 { sendOnce(0xB0, 11, v) }
        if s.copy_cc7 { sendOnce(0xB0, 7, v) }
        if s.copy_aftertouch { sendOnce(0xD0, 0, v) }
        mon.breathOut = v
    }

    private func sendOnce(_ kind: Int, _ num: Int, _ v: Int) {
        let ch = outChannel > 0 ? outChannel - 1 : channel
        let key = (kind | ch) << 8 | num
        if lastSent[key] == v { return }
        lastSent[key] = v
        let status = UInt8(kind | ch)
        send(kind == 0xB0 ? [status, UInt8(num), UInt8(v)] : [status, UInt8(v)])
    }

    /// Does what depends on time: smoothing, then the attack wait. dt in seconds.
    func step(_ dt: Double) {
        locked {
            smoothStep(dt)
            if silenceRunning { idleMs += dt * 1000 }
            if !attackRunning { return }
            openMs += dt * 1000
            if openMs >= Double(s.attack_ms) { flushPending() }
        }
    }

    private var attackRunning: Bool {
        s.attack_ms > 0 && haveBreath && level >= s.gate && openMs < Double(s.attack_ms)
    }

    private var silenceRunning: Bool {
        s.attack_ms > 0 && haveBreath && playing.isEmpty && idleMs < silenceMs
    }

    /// Moves the output toward the target (one-pole filter).
    private func smoothStep(_ dt: Double) {
        if s.smoothing_ms <= 0 || !haveBreath { return }
        let t = target()
        current += (t - current) * (1 - exp(-dt * 1000 / Double(s.smoothing_ms)))
        if abs(t - current) < 0.05 { current = t }
        stale = false
        sendBreath()
    }

    /// Waits until step() has something to do, so that an idle device does no work.
    func awaitWork() {
        lock.lock()
        while !attackRunning && !silenceRunning
            && (s.smoothing_ms <= 0 || !haveBreath || (!stale && current == target())) { lock.wait() }
        lock.unlock()
    }
}

/// Calls step() every 2 ms while there is something to do. Runs for as long as the app does.
final class ProcessorClock: Thread {
    private let processor: Processor

    init(_ p: Processor) {
        processor = p
        super.init()
        name = "Breath Shaper clock"
        qualityOfService = .userInteractive // a first note may be waiting for it
    }

    override func main() {
        while true {
            processor.awaitWork()
            let t0 = ProcessInfo.processInfo.systemUptime
            Thread.sleep(forTimeInterval: 0.002)
            processor.step(ProcessInfo.processInfo.systemUptime - t0)
        }
    }
}

/// Cuts a MIDI byte stream (one CoreMIDI packet may hold several messages) into complete messages.
/// Handles running status, passes real-time bytes at once and drops System Exclusive messages, like
/// the other versions.
struct StreamParser {
    private var message: [UInt8] = []
    private var need = 0
    private var running: UInt8 = 0
    private var sysex = false

    mutating func feed<S: Sequence>(_ bytes: S, _ emit: ([UInt8]) -> Void) where S.Element == UInt8 {
        for b in bytes {
            if b >= 0xF8 { // real time, allowed anywhere
                emit([b])
            } else if b >= 0x80 {
                message = []
                need = 0
                sysex = b == 0xF0
                running = b < 0xF0 ? b : 0
                if sysex || b == 0xF7 { continue }
                begin(b, emit)
            } else if !sysex {
                if message.isEmpty {
                    if running == 0 { continue } // stray data byte
                    begin(running, emit)
                }
                message.append(b)
                flush(emit)
            }
        }
    }

    private mutating func begin(_ status: UInt8, _ emit: ([UInt8]) -> Void) {
        message = [status]
        need = messageLength(status)
        flush(emit)
    }

    private mutating func flush(_ emit: ([UInt8]) -> Void) {
        if message.count < need { return }
        let m = message
        message = []
        emit(m)
    }
}

/// Takes the MIDI messages out of the packets of Bluetooth MIDI (BLE-MIDI 1.0). Port of
/// app/blemidi.go. A packet starts with a header; each message follows a time stamp, and may leave
/// out its status when it is the same as before. The time stamps are not used, and System Exclusive
/// messages are skipped: a wind controller has no use for them here.
struct BluetoothParser {
    private var status: UInt8 = 0
    private var sysex = false

    mutating func feed(_ packet: [UInt8], _ emit: ([UInt8]) -> Void) {
        if packet.count < 2 || packet[0] & 0x80 == 0 { return }
        var i = 1
        while i < packet.count {
            if packet[i] & 0x80 != 0 { // time stamp
                i += 1
                if i >= packet.count { return }
                let st = packet[i]
                if st & 0x80 != 0 { // status
                    i += 1
                    if st >= 0xF8 { // clock and the like, allowed anywhere
                        emit([st])
                        continue
                    }
                    if st == 0xF0 || st == 0xF7 {
                        sysex = st == 0xF0
                        status = 0
                        continue
                    }
                    sysex = false
                    status = st
                }
            }
            if sysex || status == 0 { // data that belongs to nothing we follow
                i += 1
                continue
            }
            let n = messageLength(status) - 1
            if i + n > packet.count { return }
            let data = packet[i..<(i + n)]
            if data.contains(where: { $0 & 0x80 != 0 }) { // damaged packet
                status = 0
                return
            }
            let m = [status] + data
            i += n
            if status >= 0xF0 { status = 0 }
            emit(m)
        }
    }
}
