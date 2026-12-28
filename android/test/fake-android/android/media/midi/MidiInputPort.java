package android.media.midi;
import java.io.*;
public class MidiInputPort extends MidiReceiver implements Closeable {
    final FakeDevice d; boolean closed;
    MidiInputPort(FakeDevice d) { this.d = d; d.openIn++; }
    public void onSend(byte[] m, int o, int c, long t) throws IOException { if (closed) throw new IOException("closed"); StringBuilder s = new StringBuilder(); for (int i = o; i < o + c; i++) s.append(String.format("%02x", m[i])); d.received.add(s.toString()); }
    public void close() { synchronized (d) { if (closed) return; closed = true; d.openIn--; } }
}
