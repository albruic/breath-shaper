package android.media.midi;
import java.io.*;
public class MidiDevice implements Closeable {
    final FakeDevice d; boolean closed;
    MidiDevice(FakeDevice d) { this.d = d; synchronized (d) { d.openDevices++; } }
    public MidiDeviceInfo getInfo() { return d.info; }
    public MidiOutputPort openOutputPort(int n) { return new MidiOutputPort(d); }
    public MidiInputPort openInputPort(int n) { synchronized (d) { if (d.inputBusy || d.openIn > 0) return null; return new MidiInputPort(d); } }
    public void close() { synchronized (d) { if (closed) return; closed = true; d.openDevices--; } }
}
