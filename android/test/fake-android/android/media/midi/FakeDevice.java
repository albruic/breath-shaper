package android.media.midi;
import java.util.*;
import java.util.concurrent.CopyOnWriteArrayList;
/** An instrument or a synth, with what the test wants to know about it. */
public class FakeDevice {
    public enum Mode { OK, REFUSE, SILENT }
    public final MidiDeviceInfo info; public volatile Mode mode = Mode.OK; public volatile long openDelayMs = 1;
    public volatile boolean inputBusy; public volatile int openDevices, openIn, openOut;
    public final List<MidiOutputPort> readers = new CopyOnWriteArrayList<>();
    public final List<String> received = Collections.synchronizedList(new ArrayList<>());
    public FakeDevice(int type, String name, int in, int out) { info = new MidiDeviceInfo(type, name, in, out); }
    /** The instrument plays. */
    public void play(int... bytes) { byte[] b = new byte[bytes.length + 2]; for (int i = 0; i < bytes.length; i++) b[i + 1] = (byte) bytes[i];
        for (MidiOutputPort p : readers) p.deliver(b, 1, bytes.length); }
}
