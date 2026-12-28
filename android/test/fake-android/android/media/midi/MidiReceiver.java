package android.media.midi;
import java.io.IOException;
public abstract class MidiReceiver {
    public abstract void onSend(byte[] m, int o, int c, long t) throws IOException;
    public void send(byte[] m, int o, int c, long t) throws IOException { onSend(m, o, c, t); }
}
