package android.media.midi;
import android.bluetooth.BluetoothDevice;
import android.os.Handler;
import java.util.*;
import java.util.concurrent.*;
public class MidiManager {
    public static final MidiManager INSTANCE = new MidiManager();
    public interface OnDeviceOpenedListener { void onDeviceOpened(MidiDevice d); }
    public static class DeviceCallback { public void onDeviceAdded(MidiDeviceInfo i) {} public void onDeviceRemoved(MidiDeviceInfo i) {} }
    public final List<FakeDevice> devices = new CopyOnWriteArrayList<>();
    /** Bluetooth instruments in range, by address. */
    public final Map<String, FakeDevice> air = new ConcurrentHashMap<>();
    final List<DeviceCallback> callbacks = new CopyOnWriteArrayList<>(); Handler handler;
    public void registerDeviceCallback(DeviceCallback c, Handler h) { callbacks.add(c); handler = h; }
    public void forgetCallbacks() { callbacks.clear(); }
    public MidiDeviceInfo[] getDevices() { return devices.stream().map(d -> d.info).toArray(MidiDeviceInfo[]::new); }
    public void plug(FakeDevice d) { devices.add(d); for (DeviceCallback c : callbacks) handler.post(() -> c.onDeviceAdded(d.info)); }
    public void unplug(FakeDevice d) { devices.remove(d); for (DeviceCallback c : callbacks) handler.post(() -> c.onDeviceRemoved(d.info)); }
    public void openDevice(MidiDeviceInfo i, OnDeviceOpenedListener l, Handler h) {
        for (FakeDevice d : devices) if (d.info == i) { open(d, l, h); return; }
        h.post(() -> l.onDeviceOpened(null));
    }
    public void openBluetoothDevice(BluetoothDevice b, OnDeviceOpenedListener l, Handler h) {
        FakeDevice d = air.get(b.getAddress());
        if (d == null) { h.postDelayed(() -> l.onDeviceOpened(null), 100); return; }
        if (!devices.contains(d)) { d.info.getProperties().put(MidiDeviceInfo.PROPERTY_BLUETOOTH_DEVICE, b); plug(d); }
        open(d, l, h);
    }
    private void open(FakeDevice d, OnDeviceOpenedListener l, Handler h) {
        if (d.mode == FakeDevice.Mode.SILENT) return;
        h.postDelayed(() -> l.onDeviceOpened(d.mode == FakeDevice.Mode.OK && devices.contains(d) ? new MidiDevice(d) : null), d.openDelayMs * 100);
    }
}
