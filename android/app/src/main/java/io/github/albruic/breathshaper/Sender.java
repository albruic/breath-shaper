package io.github.albruic.breathshaper;

import android.media.midi.MidiReceiver;
import android.os.Process;
import android.util.Log;

import java.io.Closeable;
import java.io.IOException;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.TimeUnit;

/**
 * Sends messages from its own thread. Writing to another app's port can block when that app hangs,
 * and this must not freeze the instrument's thread or the window.
 */
final class Sender extends Thread implements Engine.Out {
    private static final byte[] END = new byte[0];

    private final ArrayBlockingQueue<byte[]> queue = new ArrayBlockingQueue<byte[]>(2048);
    private final MidiReceiver port; // null = the virtual device
    private final Closeable[] closeAtEnd;
    private final boolean[] held = new boolean[16 * 128];

    /** port: a real device's input port, or null for the virtual device. */
    Sender(MidiReceiver port, Closeable... closeAtEnd) {
        super("Breath Shaper out");
        this.port = port;
        this.closeAtEnd = closeAtEnd;
        setDaemon(true);
    }

    @Override
    public void send(byte[] msg) {
        queue.offer(msg); // full queue: the other app hangs, drop rather than wait
    }

    @Override
    public void run() {
        Process.setThreadPriority(Process.THREAD_PRIORITY_URGENT_AUDIO);
        try {
            for (byte[] m = queue.take(); m != END; m = queue.take()) {
                track(m);
                write(m);
            }
            // Leave nothing sounding: some synths ignore All Notes Off, so end each held note too.
            for (int i = 0; i < held.length; i++) {
                if (held[i]) write(new byte[] {(byte) (0x80 | i >> 7), (byte) (i & 127), 0});
            }
            for (int ch = 0; ch < 16; ch++) write(new byte[] {(byte) (0xB0 | ch), 123, 0});
        } catch (InterruptedException e) {
            // closing anyway
        }
        for (Closeable c : closeAtEnd) Hub.closeQuietly(c);
    }

    private void track(byte[] m) {
        if (m.length != 3) return;
        int kind = m[0] & 0xF0;
        if (kind == 0x90 || kind == 0x80) {
            held[(m[0] & 0x0F) << 7 | m[1] & 127] = kind == 0x90 && m[2] != 0;
        }
    }

    private void write(byte[] m) {
        MidiReceiver r = port != null ? port : VirtualDevice.receiver;
        if (r == null) return;
        try {
            r.send(m, 0, m.length, System.nanoTime());
        } catch (IOException e) {
            Log.w(Hub.TAG, "MIDI message not sent: " + e.getMessage());
        }
    }

    /** Ends held notes, closes the port and waits a moment for that to be done. */
    void finish() {
        try {
            if (!queue.offer(END, 200, TimeUnit.MILLISECONDS)) interrupt();
            join(400);
            if (isAlive()) interrupt();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }
}
