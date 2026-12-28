package android.media.midi;
import java.io.*;
public class MidiOutputPort implements Closeable {
    final FakeDevice d; volatile MidiReceiver r; boolean closed;
    MidiOutputPort(FakeDevice d) { this.d = d; synchronized (d) { d.openOut++; } d.readers.add(this); }
    public void connect(MidiReceiver r) { this.r = r; }
    void deliver(byte[] b, int o, int c) { MidiReceiver x = r; if (x != null) try { x.send(b, o, c, 0); } catch (IOException e) { throw new RuntimeException(e); } }
    public void close() { synchronized (d) { if (closed) return; closed = true; d.openOut--; } d.readers.remove(this); }
}
