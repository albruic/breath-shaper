package android.media.midi;
import android.os.Bundle;
public class MidiDeviceInfo {
    public static final int TYPE_USB = 1, TYPE_VIRTUAL = 2, TYPE_BLUETOOTH = 3;
    public static final String PROPERTY_NAME = "name", PROPERTY_MANUFACTURER = "manufacturer", PROPERTY_PRODUCT = "product", PROPERTY_BLUETOOTH_DEVICE = "bluetooth_device";
    static int ids;
    final int id = ++ids, type, in, out; final Bundle props = new Bundle();
    public MidiDeviceInfo(int type, String name, int in, int out) { this.type = type; this.in = in; this.out = out; if (name != null) props.put("name", name); }
    public int getType() { return type; } public int getId() { return id; }
    public int getInputPortCount() { return in; } public int getOutputPortCount() { return out; }
    public Bundle getProperties() { return props; }
    public PortInfo[] getPorts() {
        PortInfo[] p = new PortInfo[in + out];
        for (int i = 0; i < p.length; i++) p[i] = i < in ? new PortInfo(1, i) : new PortInfo(2, i - in);
        return p;
    }
    public static class PortInfo {
        public static final int TYPE_INPUT = 1, TYPE_OUTPUT = 2; final int t, n;
        PortInfo(int t, int n) { this.t = t; this.n = n; }
        public int getType() { return t; } public int getPortNumber() { return n; } public String getName() { return ""; }
    }
}
