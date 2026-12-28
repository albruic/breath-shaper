package io.github.albruic.breathshaper;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Breath and velocity processing. This is a line-by-line port of app/engine.go: same settings,
 * same formulas, same order of messages. Plain Java, no Android class, so that it can be tested
 * against the Go version (see android/test).
 */
final class Engine {
    private Engine() {}

    /** Field names are the JSON keys of the desktop versions. */
    static final class Settings {
        String in_port = "", out_port = "", lang = "", vel_mode = "curve"; // "curve" | "fixed" | "breath"
        int breath_cc_in = 2, breath_cc_out = 2;
        int in_min = 0, in_max = 127, out_min = 0, out_max = 127;
        double curve = 1.0, vel_curve = 1.0;
        int smoothing_ms = 0;
        boolean copy_cc11, copy_cc7, copy_aftertouch;
        int vel_fixed = 100, vel_min = 1, vel_max = 127;
        int attack_ms = 0; // 0 = off
        int transpose = 0, octave = 0; // semitones -11..11, octaves -4..4
        int out_channel = 0; // 0 = same as the instrument, 1..16
        boolean block_program, block_bend, block_aftertouch;
        String block_cc = ""; // "1, 64, 102-119"
        boolean block_notes;
        int keep_from = -1, keep_to = -1; // these notes pass even so; -1 = none
        String presets = "[]"; // [{name, values}], used by the window only

        /** Keeps every value in a valid range. */
        void sanitize() {
            breath_cc_in = clamp(breath_cc_in, 0, 127);
            breath_cc_out = clamp(breath_cc_out, 0, 127);
            in_min = clamp(in_min, 0, 127);
            in_max = clamp(in_max, 0, 127);
            out_min = clamp(out_min, 0, 127);
            out_max = clamp(out_max, 0, 127);
            curve = clamp(curve, 0.05, 8);
            smoothing_ms = clamp(smoothing_ms, 0, 1000);
            if (!"fixed".equals(vel_mode) && !"breath".equals(vel_mode)) vel_mode = "curve";
            vel_fixed = clamp(vel_fixed, 1, 127);
            vel_min = clamp(vel_min, 1, 127);
            vel_max = clamp(vel_max, 1, 127);
            vel_curve = clamp(vel_curve, 0.05, 8);
            attack_ms = clamp(attack_ms, 0, 200);
            transpose = clamp(transpose, -11, 11);
            octave = clamp(octave, -4, 4);
            out_channel = clamp(out_channel, 0, 16);
            block_cc = formatCCs(parseCCs(block_cc));
            keep_from = clamp(keep_from, -1, 127);
            keep_to = clamp(keep_to, -1, 127);
            if (keep_from < 0) {
                keep_to = -1;
            } else if (keep_to < 0) {
                keep_to = keep_from;
            } else if (keep_to < keep_from) {
                int n = keep_from;
                keep_from = keep_to;
                keep_to = n;
            }
        }

        /** The breath from which a note may start when the attack wait is on: a little above
         * what counts as silence, so that the last flutter of a phrase does not play a note. */
        int gate() {
            return clamp(in_min + 12, 1, 127);
        }
    }

    private static final Pattern CC_RANGE = Pattern.compile("([0-9]{1,3})(?:\\s*[-\u2013]\\s*([0-9]{1,3}))?");

    /** Reads "1, 64, 102-119". From 120 on they are not controllers but orders such as All Notes
     * Off, which always pass. */
    static boolean[] parseCCs(String text) {
        boolean[] set = new boolean[120];
        Matcher m = CC_RANGE.matcher(text);
        while (m.find()) {
            int a = Integer.parseInt(m.group(1));
            int b = m.group(2) == null ? a : Integer.parseInt(m.group(2));
            for (int n = Math.min(a, b); n <= Math.max(a, b) && n < 120; n++) set[n] = true;
        }
        return set;
    }

    static String formatCCs(boolean[] set) {
        StringBuilder b = new StringBuilder();
        for (int n = 0; n < 120; n++) {
            if (!set[n]) continue;
            int last = n;
            while (last < 119 && set[last + 1]) last++;
            if (b.length() > 0) b.append(", ");
            b.append(n);
            if (last < n + 2) continue;
            b.append('-').append(last);
            n = last;
        }
        return b.toString();
    }

    /** Controllers that would stay stuck if they were blocked while in use: modulation wheel and
     * pedals. */
    private static final int[] HELD_CCS = {1, 64, 65, 66, 67, 68, 69};

    /** Controllers that would silence or colour a sound if they stayed where the breath left them,
     * with their resting value: volume, expression, modulation. */
    private static final int[][] REST_CCS = {{7, 100}, {11, 127}, {1, 0}};

    /** This long without any note makes the next one the first of a phrase. */
    private static final double SILENCE_MS = 10;

    interface Out {
        void send(byte[] msg);
    }

    static int clamp(int v, int lo, int hi) {
        return v < lo ? lo : v > hi ? hi : v;
    }

    static double clamp(double v, double lo, double hi) {
        return Math.max(lo, Math.min(hi, v));
    }

    /** Maps a 0..127 value through input range, power curve and output range. */
    static double shapeValue(double raw, int inMin, int inMax, double curve, int outMin, int outMax) {
        double x = 0;
        if (inMax <= inMin) {
            if (raw >= inMax) x = 1;
        } else {
            x = (clamp(raw, (double) inMin, (double) inMax) - inMin) / (inMax - inMin);
        }
        return outMin + (outMax - outMin) * Math.pow(x, Math.max(0.05, curve));
    }

    /** Outgoing note-on velocity (1..127) for an incoming velocity above 0. */
    static int shapeVelocity(int vel, Settings s, int breathRaw) {
        double out;
        if ("fixed".equals(s.vel_mode)) {
            out = s.vel_fixed;
        } else if ("breath".equals(s.vel_mode)) {
            out = shapeValue(breathRaw, s.in_min, s.in_max, s.vel_curve, s.vel_min, s.vel_max);
        } else {
            out = shapeValue(vel, 1, 127, s.vel_curve, s.vel_min, s.vel_max);
        }
        return clamp((int) Math.round(out), 1, 127);
    }

    /** Length of a message from its status byte. */
    static int msgLen(int status) {
        switch (status & 0xF0) {
            case 0xC0: case 0xD0: return 2;
            case 0x80: case 0x90: case 0xA0: case 0xB0: case 0xE0: return 3;
            default:
        }
        switch (status) {
            case 0xF1: case 0xF3: return 2;
            case 0xF2: return 3;
            default: return 1;
        }
    }

    /** What the window displays. */
    static final class Monitor {
        int breathIn, breathOut, velIn, velOut, notes;
        /** Last message that is neither a note nor the breath: status, 2 values, blocked. */
        int[] other = new int[4];
        /** Last note received (-1: none yet), 1 = blocked, 2 = out of range once transposed. */
        int[] note = {-1, 0};
    }

    /** Transforms incoming MIDI messages. Thread-safe. */
    static final class Processor {
        final Settings s;
        private Out out;
        private int rawBreath, channel;
        private boolean haveBreath;
        private boolean stale; // smoothing: something to send even if the breath does not move
        private double current;
        private final Map<Integer, Integer> lastSent = new HashMap<Integer, Integer>();
        private final Monitor mon = new Monitor();

        // Attack wait: many wind controllers send the first note of a phrase when the breath has
        // only just started, with an almost random velocity. The note is held back until the breath
        // has been above the gate for attack_ms, then gets the velocity of the real attack.
        private final List<byte[]> pending = new ArrayList<byte[]>();
        private int level; // the breath as far as we know: breath messages can be late
        private double openMs; // time since the breath went above the gate
        private int peak; // highest breath since then
        private double idleMs; // time since the last note ended, up to SILENCE_MS
        private final Set<Integer> playing = new HashSet<Integer>(); // channel << 8 | note

        // Output channel and filter as applied, with what the instrument has left in use, by its
        // own channel
        private int outChannel, shift; // shift in semitones
        private boolean noProgram, noBend, noAftertouch;
        private boolean[] noCC = new boolean[120];
        private boolean noNotes;
        private int keepFrom = -1, keepTo = -1;
        private boolean[] breathMoves = new boolean[REST_CCS.length]; // which of REST_CCS
        private boolean breathPresses; // the breath is also sent as aftertouch
        private boolean[] bent = new boolean[16], pressed = new boolean[16];
        private boolean[][] heldCC = new boolean[16][120];

        Processor(Settings s) {
            this.s = s;
            s.sanitize();
            updateFilter();
        }

        synchronized void setOutput(Out o) {
            if (out != null) { // leave the synth as it was
                for (int key = 0; key < 16 << 8; key++) {
                    if (playing.contains(key)) send((byte) (0x80 | key >> 8), (byte) key, (byte) 0);
                }
                restBreath(new boolean[REST_CCS.length], false, true);
            }
            out = o;
            lastSent.clear();
            pending.clear();
            playing.clear();
            bent = new boolean[16];
            pressed = new boolean[16];
            heldCC = new boolean[16][120];
            wakeSmoothing();
        }

        /** Call after changing {@link #s} (while holding this object's lock). */
        synchronized void settingsChanged() {
            s.sanitize();
            if (s.attack_ms <= 0) pending.clear();
            updateFilter();
            if (haveBreath && s.smoothing_ms <= 0) {
                current = target();
                sendBreath();
            }
            wakeSmoothing();
        }

        /** Sends the current breath again, for an app that has just connected. */
        synchronized void resendBreath() {
            lastSent.clear();
            if (haveBreath) sendBreath();
        }

        private void wakeSmoothing() {
            stale = true;
            notifyAll();
        }

        synchronized Monitor monitor() {
            Monitor m = new Monitor();
            m.breathIn = mon.breathIn;
            m.breathOut = mon.breathOut;
            m.velIn = mon.velIn;
            m.velOut = mon.velOut;
            m.notes = mon.notes;
            m.other = mon.other.clone();
            m.note = mon.note.clone();
            return m;
        }

        private void send(byte... b) {
            if (out == null) return;
            int kind = b[0] & 0xF0;
            if (shift != 0 && (kind == 0x80 || kind == 0x90 || kind == 0xA0)) {
                int n = (b[1] & 0xFF) + shift;
                if (n < 0 || n > 127) return;
                b = b.clone();
                b[1] = (byte) n;
            }
            if (outChannel > 0 && (b[0] & 0xFF) < 0xF0) {
                b = b.clone();
                b[0] = (byte) (b[0] & 0xF0 | outChannel - 1);
            }
            out.send(b);
        }

        /** Applies new filter settings. Whatever they would leave stuck is released first: notes
         * and controllers on the old channel, a bend that is now blocked... */
        private void updateFilter() {
            boolean[] cc = parseCCs(s.block_cc);
            boolean moved = s.out_channel != outChannel;
            boolean[] moves = new boolean[REST_CCS.length];
            for (int i = 0; i < moves.length; i++) {
                int n = REST_CCS[i][0];
                moves[i] = s.breath_cc_out == n || n == 7 && s.copy_cc7 || n == 11 && s.copy_cc11;
            }
            int newShift = s.transpose + 12 * s.octave;
            boolean shifted = newShift != shift;
            if (!moved && !shifted && s.block_program == noProgram && s.block_bend == noBend
                    && s.block_aftertouch == noAftertouch && Arrays.equals(cc, noCC)
                    && Arrays.equals(moves, breathMoves) && s.copy_aftertouch == breathPresses
                    && s.block_notes == noNotes && s.keep_from == keepFrom && s.keep_to == keepTo) return;
            for (int ch = 0; ch < 16; ch++) {
                for (int n = 0; n < 128; n++) {
                    if ((moved || shifted || noteBlocked(n, s.block_notes, s.keep_from, s.keep_to)) && playing.remove(ch << 8 | n)) {
                        send((byte) (0x80 | ch), (byte) n, (byte) 0);
                    }
                }
                if (bent[ch] && (moved || s.block_bend)) {
                    send((byte) (0xE0 | ch), (byte) 0, (byte) 0x40);
                    bent[ch] = false;
                }
                if (pressed[ch] && (moved || s.block_aftertouch)) {
                    send((byte) (0xD0 | ch), (byte) 0);
                    pressed[ch] = false;
                }
                for (int n : HELD_CCS) {
                    if (heldCC[ch][n] && (moved || cc[n])) {
                        send((byte) (0xB0 | ch), (byte) n, (byte) 0);
                        heldCC[ch][n] = false;
                    }
                }
            }
            restBreath(moves, s.copy_aftertouch, moved);
            if (moved || s.block_notes) pending.clear();
            breathMoves = moves;
            breathPresses = s.copy_aftertouch;
            outChannel = s.out_channel;
            shift = newShift;
            noProgram = s.block_program;
            noBend = s.block_bend;
            noAftertouch = s.block_aftertouch;
            noCC = cc;
            noNotes = s.block_notes;
            keepFrom = s.keep_from;
            keepTo = s.keep_to;
            lastSent.clear();
        }

        /** Puts back the controllers that the breath no longer moves. */
        private void restBreath(boolean[] moves, boolean presses, boolean all) {
            if (!haveBreath) return;
            for (int i = 0; i < REST_CCS.length; i++) {
                if (breathMoves[i] && (all || !moves[i])) {
                    send((byte) (0xB0 | channel), (byte) REST_CCS[i][0], (byte) REST_CCS[i][1]);
                }
            }
            if (breathPresses && (all || !presses)) send((byte) (0xD0 | channel), (byte) 0);
        }

        private static boolean noteBlocked(int n, boolean block, int from, int to) {
            return block && (n < from || n > to || from < 0);
        }

        /** Filters what is neither a note nor the breath. */
        private boolean blocked(int kind, int ch, int d1, int d2) {
            boolean b;
            switch (kind) {
                case 0xA0: b = noAftertouch || noteBlocked(d1, noNotes, keepFrom, keepTo); break;
                case 0xD0: b = noAftertouch; break;
                case 0xB0: b = d1 < 120 && (noCC[d1] || noProgram && (d1 == 0 || d1 == 32)); break; // 0 and 32: bank
                case 0xC0: b = noProgram; break;
                case 0xE0: b = noBend; break;
                default: return false;
            }
            mon.other = new int[] {kind | ch, d1, d2, b ? 1 : 0};
            if (b) return true;
            if (kind == 0xE0) bent[ch] = d1 != 0 || d2 != 0x40;
            else if (kind == 0xD0) pressed[ch] = d1 > 0;
            else if (kind == 0xB0 && d1 < 120) heldCC[ch][d1] = d2 > 0;
            return false;
        }

        private double target() {
            return shapeValue(rawBreath, s.in_min, s.in_max, s.curve, s.out_min, s.out_max);
        }

        /** Processes one complete MIDI message. */
        synchronized void handle(byte[] msg) {
            if (msg.length == 0) return;
            int status = msg[0] & 0xFF;
            if (status >= 0xF0 || msg.length < 2) {
                send(msg);
                return;
            }
            int kind = status & 0xF0, d1 = msg[1] & 0xFF, d2 = msg.length > 2 ? msg[2] & 0xFF : 0;
            if (kind == 0xB0 && d1 == s.breath_cc_in) {
                int g = s.gate();
                if (d2 < g) {
                    setLevel(d2, 0);
                } else if (level >= g) {
                    level = d2;
                    peak = Math.max(peak, d2);
                } else if (d2 > rawBreath) { // a lower value would be a late one, from a breath that stops
                    setLevel(d2, d2);
                }
                rawBreath = d2;
                channel = status & 0x0F;
                haveBreath = true;
                mon.breathIn = d2;
                if (s.smoothing_ms <= 0) {
                    current = target();
                    sendBreath();
                } else {
                    wakeSmoothing();
                }
                fullBreath();
                return;
            }
            if (kind == 0x90 && d2 > 0) {
                boolean b = noteBlocked(d1, noNotes, keepFrom, keepTo);
                mon.note = new int[] {d1, b ? 1 : d1 + shift < 0 || d1 + shift > 127 ? 2 : 0};
                if (b) return;
                if (mustWait(d2)) {
                    pending.add(new byte[] {msg[0], msg[1], msg[2]});
                    fullBreath();
                    return;
                }
                noteOn(msg[0], msg[1], d2, shapeVelocity(d2, s, rawBreath));
                return;
            }
            if (kind == 0x80 || kind == 0x90) {
                if (noteBlocked(d1, noNotes, keepFrom, keepTo)) return;
                int key = (status & 0x0F) << 8 | d1;
                if (!dropPending(key) && !playing.contains(key) && s.attack_ms > 0 && haveBreath) {
                    return; // this note never started
                }
                playing.remove(key);
                wakeSmoothing(); // measures the silence
            }
            if (blocked(kind, status & 0x0F, d1, d2)) return;
            if (kind == 0xB0 && d1 >= 120) { // all sound off, all notes off...
                pending.clear();
                playing.clear();
            }
            send(msg);
        }

        /** The breath has just passed the gate, or fallen below it. */
        private void setLevel(int newLevel, int newPeak) {
            level = newLevel;
            openMs = 0;
            peak = newPeak;
            if (newPeak > 0) wakeSmoothing();
        }

        /** Tells whether a new note is held back. The velocity of a wind controller is its breath
         * at this very moment, so it also tells what the latest breath message does not say yet. */
        private boolean mustWait(int vel) {
            if (s.attack_ms <= 0 || !haveBreath) return false;
            int g = s.gate();
            if (vel < g) {
                if (level >= g && openMs < s.attack_ms) return true; // the attack is under way
                setLevel(vel, 0);
                return true;
            }
            if (level < g || (playing.isEmpty() && idleMs >= SILENCE_MS && openMs >= s.attack_ms)) {
                setLevel(vel, vel);
            }
            return openMs < s.attack_ms;
        }

        private void noteOn(byte status, byte note, int velIn, int velOut) {
            mon.velIn = velIn;
            mon.velOut = velOut;
            mon.notes++;
            playing.add((status & 0x0F) << 8 | note & 0xFF);
            idleMs = 0;
            send(status, note, (byte) velOut);
        }

        /** Ends the wait early when the breath is already at its maximum: waiting longer would only
         * delay the note. */
        private void fullBreath() {
            int g = s.gate(), top = s.in_max <= g ? 127 : s.in_max;
            if (!pending.isEmpty() && attackRunning() && peak >= top) {
                openMs = s.attack_ms;
                flushPending();
            }
        }

        /** Starts the notes held back, with the velocity of the attack measured meanwhile. */
        private void flushPending() {
            for (byte[] n : pending) {
                int in = n[2] & 0xFF;
                noteOn(n[0], n[1], in, shapeVelocity(Math.max(in, peak), s, peak));
            }
            pending.clear();
        }

        /** Handles the end of a note that is still held back. A very short but real note starts
         * now, so that it is heard; anything else is forgotten. Tells whether it started. */
        private boolean dropPending(int key) {
            for (int i = 0; i < pending.size(); i++) {
                byte[] n = pending.get(i);
                if (((n[0] & 0x0F) << 8 | n[1] & 0xFF) != key) continue;
                if (pending.size() == 1 && level >= s.gate()) {
                    flushPending();
                    return true;
                }
                pending.remove(i);
                return false;
            }
            return false;
        }

        private void sendBreath() {
            int v = clamp((int) Math.round(current), 0, 127);
            sendOnce(0xB0, s.breath_cc_out, v);
            if (s.copy_cc11) sendOnce(0xB0, 11, v);
            if (s.copy_cc7) sendOnce(0xB0, 7, v);
            if (s.copy_aftertouch) sendOnce(0xD0, 0, v);
            mon.breathOut = v;
        }

        private void sendOnce(int kind, int num, int v) {
            int ch = outChannel > 0 ? outChannel - 1 : channel;
            int key = (kind | ch) << 8 | num;
            Integer last = lastSent.get(key);
            if (last != null && last == v) return;
            lastSent.put(key, v);
            if (kind == 0xB0) send((byte) (kind | ch), (byte) num, (byte) v);
            else send((byte) (kind | ch), (byte) v);
        }

        /** Does what depends on time: smoothing, then the attack wait. dt in seconds. */
        synchronized void step(double dt) {
            smoothStep(dt);
            if (silenceRunning()) idleMs += dt * 1000;
            if (!attackRunning()) return;
            openMs += dt * 1000;
            if (openMs >= s.attack_ms) flushPending();
        }

        private boolean attackRunning() {
            return s.attack_ms > 0 && haveBreath && level >= s.gate() && openMs < s.attack_ms;
        }

        private boolean silenceRunning() {
            return s.attack_ms > 0 && haveBreath && playing.isEmpty() && idleMs < SILENCE_MS;
        }

        /** Moves the output toward the target (one-pole filter). */
        private void smoothStep(double dt) {
            if (s.smoothing_ms <= 0 || !haveBreath) return;
            double t = target();
            current += (t - current) * (1 - Math.exp(-dt * 1000 / s.smoothing_ms));
            if (Math.abs(t - current) < 0.05) current = t;
            stale = false;
            sendBreath();
        }

        /** Waits until step() has something to do, so that an idle phone does no work. */
        synchronized void awaitWork() throws InterruptedException {
            while (!attackRunning() && !silenceRunning()
                    && (s.smoothing_ms <= 0 || !haveBreath || (!stale && current == target()))) wait();
        }
    }

    /**
     * Cuts a MIDI byte stream into complete messages. Android may deliver several messages, or a
     * part of one, in a single buffer. Handles running status, passes real-time bytes at once and
     * drops SysEx, like the desktop versions.
     */
    static final class Parser {
        private final Out out;
        private final byte[] buf = new byte[3];
        private int have, need, running;
        private boolean sysex;

        Parser(Out out) {
            this.out = out;
        }

        void feed(byte[] data, int offset, int count) {
            for (int i = offset; i < offset + count; i++) {
                int b = data[i] & 0xFF;
                if (b >= 0xF8) { // real time, allowed anywhere
                    out.send(new byte[] {(byte) b});
                } else if (b >= 0x80) {
                    have = 0;
                    need = 0;
                    sysex = b == 0xF0;
                    running = b < 0xF0 ? b : 0;
                    if (sysex || b == 0xF7) continue;
                    begin(b);
                } else if (!sysex) {
                    if (have == 0) {
                        if (running == 0) continue; // stray data byte
                        begin(running);
                    }
                    buf[have++] = (byte) b;
                    flush();
                }
            }
        }

        private void begin(int status) {
            buf[0] = (byte) status;
            have = 1;
            need = msgLen(status);
            flush();
        }

        private void flush() {
            if (have < need) return;
            byte[] m = new byte[need];
            System.arraycopy(buf, 0, m, 0, need);
            have = 0;
            out.send(m);
        }
    }
}
