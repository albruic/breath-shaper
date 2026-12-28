package io.github.albruic.breathshaper;

import android.bluetooth.BluetoothAdapter;
import android.bluetooth.BluetoothDevice;
import android.content.Context;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.media.midi.MidiDevice;
import android.media.midi.MidiDeviceInfo;
import android.media.midi.MidiInputPort;
import android.media.midi.MidiManager;
import android.media.midi.MidiOutputPort;
import android.media.midi.MidiReceiver;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.Closeable;
import java.io.IOException;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * The heart of the app, one per process: settings, MIDI ports and the running connection
 * instrument -> Processor -> Sender -> virtual device or another device.
 *
 * <p>Connections are made and closed on the main thread only. The window calls {@link #state()},
 * {@link #monitor()} and {@link #settings(JSONObject)} from its own thread.
 */
final class Hub {
    static final String TAG = "BreathShaper";
    /** The output choice that sends to our own virtual device. Same name as on Linux and macOS. */
    static final String VIRTUAL_OUT = "Breath Shaper (virtual output)";
    private static final String BT_SUFFIX = " (Bluetooth)";
    private static final long OPEN_TIMEOUT_MS = 15000;
    private static final long RETRY_MS = 1000, BT_RETRY_MS = 5000;
    private static final int RETRIES = 2, BT_RETRIES = 60;

    /** Told on the main thread that {@link #state()} has changed. */
    interface Listener {
        void onStateChanged();
    }

    private static Hub instance;

    static synchronized Hub get(Context c) {
        if (instance == null) instance = new Hub(c.getApplicationContext());
        return instance;
    }

    /** A place to read from or write to. */
    private static final class Endpoint {
        String name;
        MidiDeviceInfo info; // null for a Bluetooth device that is not open
        BluetoothDevice bluetooth;
        int port;
    }

    final Engine.Processor proc;
    private final Context context;
    private final SharedPreferences prefs;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final MidiManager midi; // null when the phone has no MIDI
    /** Bluetooth instruments found by a search: name -> address. */
    private final Map<String, String> bluetooth = new TreeMap<String, String>();
    private Listener listener;

    // Connection, main thread only
    private boolean wanted; // the user wants to play: reconnect when the instrument comes back
    private boolean stopped; // the user pressed Stop: do not start by ourselves
    private int generation; // makes answers to an abandoned connection attempt harmless
    private int tries;
    private Sender sender;
    private MidiOutputPort source;
    private MidiDevice sourceDevice, destDevice;

    // Shown in the window
    private volatile boolean running;
    private volatile String statusKey = "", statusArg = "";
    private volatile String bluetoothStatus = "";

    private Hub(Context c) {
        context = c;
        CrashReport.install(c);
        prefs = c.getSharedPreferences("breath-shaper", Context.MODE_PRIVATE);
        proc = new Engine.Processor(load());
        midi = (MidiManager) c.getSystemService(Context.MIDI_SERVICE);
        if (midi == null) {
            statusKey = "a_nomidi";
        } else {
            midi.registerDeviceCallback(new MidiManager.DeviceCallback() {
                @Override
                public void onDeviceAdded(MidiDeviceInfo info) {
                    if (wanted && "a_waiting".equals(statusKey)) connect();
                    else if (!stopped) autoStart();
                    changed();
                }

                @Override
                public void onDeviceRemoved(MidiDeviceInfo info) {
                    deviceRemoved(info);
                    changed();
                }
            }, main);
        }
        Thread t = new Thread("Breath Shaper smoothing") {
            @Override
            public void run() {
                smooth();
            }
        };
        t.setDaemon(true);
        t.setPriority(Thread.MAX_PRIORITY); // a first note may be waiting for it
        t.start();
    }

    private void smooth() {
        try {
            while (true) {
                proc.awaitWork();
                long t0 = System.nanoTime();
                Thread.sleep(2);
                proc.step((System.nanoTime() - t0) / 1e9);
            }
        } catch (InterruptedException e) {
            // never interrupted
        }
    }

    // ---- settings ----

    private Engine.Settings load() {
        Engine.Settings s = new Engine.Settings();
        try {
            apply(s, new JSONObject(prefs.getString("settings", "{}")));
            JSONObject bt = new JSONObject(prefs.getString("bluetooth", "{}"));
            for (Iterator<String> it = bt.keys(); it.hasNext(); ) {
                String name = it.next();
                bluetooth.put(name, bt.getString(name));
            }
        } catch (JSONException e) {
            Log.w(TAG, "saved settings ignored", e);
        }
        return s;
    }

    private void save() {
        JSONObject bt;
        synchronized (bluetooth) {
            bt = new JSONObject(bluetooth);
        }
        prefs.edit().putString("settings", settingsJson().toString())
                .putString("bluetooth", bt.toString()).apply();
    }

    static void apply(Engine.Settings s, JSONObject j) {
        s.in_port = j.optString("in_port", s.in_port);
        s.out_port = j.optString("out_port", s.out_port);
        s.lang = j.optString("lang", s.lang);
        s.vel_mode = j.optString("vel_mode", s.vel_mode);
        s.breath_cc_in = j.optInt("breath_cc_in", s.breath_cc_in);
        s.breath_cc_out = j.optInt("breath_cc_out", s.breath_cc_out);
        s.in_min = j.optInt("in_min", s.in_min);
        s.in_max = j.optInt("in_max", s.in_max);
        s.out_min = j.optInt("out_min", s.out_min);
        s.out_max = j.optInt("out_max", s.out_max);
        s.curve = j.optDouble("curve", s.curve);
        s.smoothing_ms = j.optInt("smoothing_ms", s.smoothing_ms);
        s.attack_ms = j.optInt("attack_ms", s.attack_ms);
        s.copy_cc11 = j.optBoolean("copy_cc11", s.copy_cc11);
        s.copy_cc7 = j.optBoolean("copy_cc7", s.copy_cc7);
        s.copy_aftertouch = j.optBoolean("copy_aftertouch", s.copy_aftertouch);
        s.vel_fixed = j.optInt("vel_fixed", s.vel_fixed);
        s.vel_min = j.optInt("vel_min", s.vel_min);
        s.vel_max = j.optInt("vel_max", s.vel_max);
        s.vel_curve = j.optDouble("vel_curve", s.vel_curve);
        s.transpose = j.optInt("transpose", s.transpose);
        s.octave = j.optInt("octave", s.octave);
        s.out_channel = j.optInt("out_channel", s.out_channel);
        s.block_program = j.optBoolean("block_program", s.block_program);
        s.block_bend = j.optBoolean("block_bend", s.block_bend);
        s.block_aftertouch = j.optBoolean("block_aftertouch", s.block_aftertouch);
        s.block_cc = j.optString("block_cc", s.block_cc);
        s.block_notes = j.optBoolean("block_notes", s.block_notes);
        s.keep_from = j.optInt("keep_from", s.keep_from);
        s.keep_to = j.optInt("keep_to", s.keep_to);
        JSONArray presets = j.optJSONArray("presets");
        if (presets != null) s.presets = presets.toString();
    }

    JSONObject settingsJson() {
        JSONObject j = new JSONObject();
        Engine.Settings s = proc.s;
        synchronized (proc) {
            try {
                j.put("in_port", s.in_port).put("out_port", s.out_port).put("lang", s.lang)
                        .put("vel_mode", s.vel_mode)
                        .put("breath_cc_in", s.breath_cc_in).put("breath_cc_out", s.breath_cc_out)
                        .put("in_min", s.in_min).put("in_max", s.in_max)
                        .put("out_min", s.out_min).put("out_max", s.out_max)
                        .put("curve", s.curve).put("smoothing_ms", s.smoothing_ms).put("attack_ms", s.attack_ms)
                        .put("copy_cc11", s.copy_cc11).put("copy_cc7", s.copy_cc7)
                        .put("copy_aftertouch", s.copy_aftertouch)
                        .put("vel_fixed", s.vel_fixed).put("vel_min", s.vel_min)
                        .put("vel_max", s.vel_max).put("vel_curve", s.vel_curve)
                        .put("transpose", s.transpose).put("octave", s.octave)
                        .put("out_channel", s.out_channel).put("block_program", s.block_program)
                        .put("block_bend", s.block_bend).put("block_aftertouch", s.block_aftertouch)
                        .put("block_cc", s.block_cc).put("block_notes", s.block_notes)
                        .put("keep_from", s.keep_from).put("keep_to", s.keep_to)
                        .put("presets", new JSONArray(s.presets));
            } catch (JSONException e) {
                throw new IllegalStateException(e);
            }
        }
        return j;
    }

    /** Changes some settings (ports excepted) and returns them all. */
    JSONObject settings(JSONObject patch) {
        patch.remove("in_port");
        patch.remove("out_port");
        synchronized (proc) {
            apply(proc.s, patch);
            proc.settingsChanged();
        }
        save();
        return settingsJson();
    }

    // ---- what the window shows ----

    void setListener(Listener l) {
        listener = l;
    }

    void removeListener(Listener l) {
        if (listener == l) listener = null;
    }

    boolean isRunning() {
        return running;
    }

    /** True while playing, or while waiting for the instrument to come back. */
    boolean isWanted() {
        return wanted;
    }

    String inputName() {
        synchronized (proc) {
            return proc.s.in_port;
        }
    }

    JSONObject state() throws JSONException {
        JSONObject st = new JSONObject();
        JSONObject s = settingsJson();
        st.put("version", version()).put("os", "android").put("settings", s);
        st.put("inputs", names(inputs())).put("outputs", names(outputs()));
        st.put("running", running);
        st.put("status", running ? s.getString("in_port") + " → " + s.getString("out_port") : "");
        st.put("status_key", statusKey).put("status_arg", statusArg);
        st.put("clients", VirtualDevice.clients).put("bt", bluetoothStatus);
        return st;
    }

    private String version() {
        try {
            return context.getPackageManager().getPackageInfo(context.getPackageName(), 0).versionName;
        } catch (PackageManager.NameNotFoundException e) {
            return "";
        }
    }

    JSONObject monitor() throws JSONException {
        Engine.Monitor m = proc.monitor();
        return new JSONObject().put("in", m.breathIn).put("out", m.breathOut)
                .put("vel_in", m.velIn).put("vel_out", m.velOut).put("notes", m.notes)
                .put("note", new JSONArray().put(m.note[0]).put(m.note[1]))
                .put("other", new JSONArray().put(m.other[0]).put(m.other[1]).put(m.other[2]).put(m.other[3]));
    }

    private static JSONArray names(List<Endpoint> list) {
        JSONArray a = new JSONArray();
        for (Endpoint e : list) a.put(e.name);
        return a;
    }

    private void setStatus(String key, String arg) {
        running = false;
        statusKey = key;
        statusArg = arg;
        changed();
    }

    /** Refreshes the window and the notification. */
    private void changed() {
        main.post(new Runnable() {
            @Override
            public void run() {
                if (listener != null) listener.onStateChanged();
                PlayService.refresh();
            }
        });
    }

    /** An app has opened or closed our virtual device. */
    void clientsChanged(boolean added) {
        if (added) {
            proc.resendBreath();
            // Opening the synth app is enough to play: it wakes us up.
            main.post(new Runnable() {
                @Override
                public void run() {
                    if (!stopped) autoStart();
                }
            });
        }
        changed();
    }

    // ---- ports ----

    private List<Endpoint> inputs() {
        List<Endpoint> usb = new ArrayList<Endpoint>(), other = new ArrayList<Endpoint>();
        for (MidiDeviceInfo info : devices()) {
            if (info.getType() == MidiDeviceInfo.TYPE_BLUETOOTH && isKnown(bluetoothOf(info))) continue;
            // A device's OUTPUT ports are what we read from.
            addPorts(info.getType() == MidiDeviceInfo.TYPE_USB ? usb : other, info,
                    MidiDeviceInfo.PortInfo.TYPE_OUTPUT, info.getOutputPortCount());
        }
        List<Endpoint> all = new ArrayList<Endpoint>(usb);
        BluetoothAdapter adapter = BluetoothAdapter.getDefaultAdapter();
        if (adapter != null) {
            synchronized (bluetooth) {
                for (Map.Entry<String, String> b : bluetooth.entrySet()) {
                    Endpoint e = new Endpoint();
                    e.name = b.getKey() + BT_SUFFIX;
                    e.bluetooth = adapter.getRemoteDevice(b.getValue());
                    all.add(e);
                }
            }
        }
        all.addAll(other);
        return uniqueNames(all);
    }

    private List<Endpoint> outputs() {
        List<Endpoint> all = new ArrayList<Endpoint>();
        Endpoint v = new Endpoint();
        v.name = VIRTUAL_OUT;
        all.add(v);
        for (MidiDeviceInfo info : devices()) {
            addPorts(all, info, MidiDeviceInfo.PortInfo.TYPE_INPUT, info.getInputPortCount());
        }
        return uniqueNames(all);
    }

    /** All MIDI devices except our own virtual one. */
    private List<MidiDeviceInfo> devices() {
        List<MidiDeviceInfo> list = new ArrayList<MidiDeviceInfo>();
        if (midi == null) return list;
        for (MidiDeviceInfo info : midi.getDevices()) {
            boolean own = info.getType() == MidiDeviceInfo.TYPE_VIRTUAL
                    && "Breath Shaper".equals(info.getProperties().getString(MidiDeviceInfo.PROPERTY_NAME));
            if (!own) list.add(info);
        }
        return list;
    }

    private static void addPorts(List<Endpoint> list, MidiDeviceInfo info, int type, int count) {
        for (MidiDeviceInfo.PortInfo p : info.getPorts()) {
            if (p.getType() != type) continue;
            Endpoint e = new Endpoint();
            e.info = info;
            e.port = p.getPortNumber();
            e.name = deviceName(info);
            if (count > 1) {
                String port = p.getName();
                e.name += ": " + (port == null || port.isEmpty() ? "port " + (e.port + 1) : port);
            }
            list.add(e);
        }
    }

    private static String deviceName(MidiDeviceInfo info) {
        Bundle b = info.getProperties();
        String name = b.getString(MidiDeviceInfo.PROPERTY_NAME);
        if (name == null || name.trim().isEmpty()) {
            String maker = b.getString(MidiDeviceInfo.PROPERTY_MANUFACTURER);
            String product = b.getString(MidiDeviceInfo.PROPERTY_PRODUCT);
            name = (maker == null ? "" : maker) + " " + (product == null ? "" : product);
        }
        name = name.trim();
        if (name.isEmpty()) name = "MIDI " + info.getId();
        return info.getType() == MidiDeviceInfo.TYPE_BLUETOOTH ? name + BT_SUFFIX : name;
    }

    @SuppressWarnings("deprecation")
    private static BluetoothDevice bluetoothOf(MidiDeviceInfo info) {
        return info.getProperties().getParcelable(MidiDeviceInfo.PROPERTY_BLUETOOTH_DEVICE);
    }

    private boolean isKnown(BluetoothDevice d) {
        synchronized (bluetooth) {
            return d != null && bluetooth.containsValue(d.getAddress());
        }
    }

    /** Adds " #2", " #3"... to repeated names so that each port can be told apart. */
    private static List<Endpoint> uniqueNames(List<Endpoint> list) {
        Map<String, Integer> seen = new HashMap<String, Integer>();
        for (Endpoint e : list) {
            Integer n = seen.get(e.name);
            seen.put(e.name, n == null ? 1 : n + 1);
            if (n != null) e.name += " #" + (n + 1);
        }
        return list;
    }

    private static Endpoint find(List<Endpoint> list, String name) {
        for (Endpoint e : list) if (e.name.equals(name)) return e;
        for (Endpoint e : list) if (base(e.name).equals(base(name))) return e;
        return null;
    }

    private static String base(String name) {
        int i = name.lastIndexOf(" #");
        return i > 0 ? name.substring(0, i) : name;
    }

    // ---- connection (main thread) ----

    /** Starts with the given ports, on the user's request. */
    void start(final String in, final String out) {
        main.post(new Runnable() {
            @Override
            public void run() {
                synchronized (proc) {
                    proc.s.in_port = in;
                    proc.s.out_port = out;
                }
                save();
                stopped = false;
                wanted = true;
                tries = 0;
                connect();
            }
        });
    }

    /**
     * Starts by itself when this app or the synth app opens, or when an instrument is plugged in:
     * with the saved ports or, the first time, with the only USB instrument there is.
     */
    void autoStart() {
        if (midi == null || wanted || running) return;
        String in;
        synchronized (proc) {
            in = proc.s.in_port;
        }
        if (in.isEmpty()) {
            for (Endpoint e : inputs()) {
                if (e.info == null || e.info.getType() != MidiDeviceInfo.TYPE_USB) continue;
                if (!in.isEmpty()) return; // several: the user chooses
                in = e.name;
            }
            if (in.isEmpty()) return;
        }
        synchronized (proc) {
            proc.s.in_port = in;
            if (proc.s.out_port.isEmpty()) proc.s.out_port = VIRTUAL_OUT;
        }
        save();
        wanted = true;
        tries = 0;
        connect();
    }

    void stop() {
        stopped = true;
        wanted = false;
        disconnect();
        setStatus("", "");
        PlayService.stop();
    }

    private void connect() {
        disconnect();
        if (midi == null) {
            setStatus("a_nomidi", "");
            return;
        }
        final String in, out;
        synchronized (proc) {
            in = proc.s.in_port;
            out = proc.s.out_port;
        }
        if (in.isEmpty() || out.isEmpty()) {
            wanted = false;
            setStatus("a_choose", "");
            return;
        }
        final Endpoint from = find(inputs(), in);
        if (from == null) {
            setStatus("a_waiting", in);
            return;
        }
        final Endpoint to = VIRTUAL_OUT.equals(out) ? null : find(outputs(), out);
        if (to == null && !VIRTUAL_OUT.equals(out)) {
            setStatus("a_waiting", out);
            return;
        }
        if (from.bluetooth != null && !canUseBluetooth(context)) {
            wanted = false;
            setStatus("bt_denied", "");
            return;
        }
        setStatus("a_connecting", in);
        PlayService.start(context); // keeps us alive while the synth app is in front
        final int g = ++generation;
        main.postDelayed(new Runnable() {
            @Override
            public void run() {
                if (g == generation && !running) openFailed(from);
            }
        }, OPEN_TIMEOUT_MS);
        open(from, new MidiManager.OnDeviceOpenedListener() {
            @Override
            public void onDeviceOpened(final MidiDevice source) {
                if (g != generation) {
                    closeQuietly(source);
                    return;
                }
                sourceDevice = source;
                if (source == null) {
                    openFailed(from);
                } else if (to == null) {
                    begin(from, null);
                } else {
                    open(to, new MidiManager.OnDeviceOpenedListener() {
                        @Override
                        public void onDeviceOpened(MidiDevice dest) {
                            if (g != generation) {
                                closeQuietly(dest);
                                return;
                            }
                            destDevice = dest;
                            begin(from, to);
                        }
                    });
                }
            }
        });
    }

    private void open(Endpoint e, MidiManager.OnDeviceOpenedListener l) {
        try {
            if (e.bluetooth != null) midi.openBluetoothDevice(e.bluetooth, l, main);
            else midi.openDevice(e.info, l, main);
        } catch (RuntimeException x) { // permission taken away, device just gone...
            Log.w(TAG, "cannot open " + e.name, x);
            l.onDeviceOpened(null);
        }
    }

    /** Both devices are open: joins the ports. */
    private void begin(Endpoint from, Endpoint to) {
        Sender s;
        if (to == null) {
            s = new Sender(null);
        } else {
            MidiInputPort p = destDevice == null ? null : destDevice.openInputPort(to.port);
            if (p == null) {
                wanted = false;
                disconnect();
                setStatus("a_outfail", to.name);
                PlayService.stop();
                return;
            }
            s = new Sender(p, p, destDevice);
            destDevice = null; // the sender closes it
        }
        source = sourceDevice.openOutputPort(from.port);
        if (source == null) {
            s.start();
            s.finish();
            openFailed(from);
            return;
        }
        s.start();
        sender = s;
        proc.setOutput(s);
        final Engine.Parser parser = new Engine.Parser(new Engine.Out() {
            @Override
            public void send(byte[] msg) {
                proc.handle(msg);
            }
        });
        source.connect(new MidiReceiver() {
            @Override
            public void onSend(byte[] msg, int offset, int count, long timestamp) {
                parser.feed(msg, offset, count);
            }
        });
        generation++; // cancels the timeout
        tries = 0;
        statusKey = "";
        statusArg = "";
        running = true;
        changed();
    }

    private void openFailed(Endpoint from) {
        disconnect();
        boolean bt = from.bluetooth != null;
        if (wanted && tries++ < (bt ? BT_RETRIES : RETRIES)) {
            // Nothing tells us that a Bluetooth instrument is back: try again from time to time.
            // A USB instrument may need a moment after it was plugged in.
            setStatus(bt ? "a_waiting" : "a_connecting", from.name);
            if (bt) BluetoothSearch.refresh(from.bluetooth.getAddress());
            final int g = generation;
            main.postDelayed(new Runnable() {
                @Override
                public void run() {
                    if (g == generation && wanted && !running) connect();
                }
            }, bt ? BT_RETRY_MS : RETRY_MS);
            return;
        }
        wanted = false;
        setStatus("a_openfail", from.name);
        PlayService.stop();
    }

    private void deviceRemoved(MidiDeviceInfo info) {
        if (!running) return;
        boolean ours = sourceDevice != null && sourceDevice.getInfo().getId() == info.getId();
        String out;
        synchronized (proc) {
            out = proc.s.out_port;
        }
        if (!ours && (VIRTUAL_OUT.equals(out) || find(outputs(), out) != null)) return;
        connect(); // finds the instrument again, or waits for it
    }

    static boolean canUseBluetooth(Context c) {
        return Build.VERSION.SDK_INT < 31
                || c.checkSelfPermission("android.permission.BLUETOOTH_CONNECT") == PackageManager.PERMISSION_GRANTED;
    }

    private void disconnect() {
        generation++;
        running = false;
        closeQuietly(source);
        closeQuietly(sourceDevice);
        source = null;
        sourceDevice = null;
        if (sender != null) {
            proc.setOutput(null);
            sender.finish();
            sender = null;
        }
        closeQuietly(destDevice);
        destDevice = null;
    }

    static void closeQuietly(Closeable c) {
        if (c == null) return;
        try {
            c.close();
        } catch (IOException e) {
            Log.w(TAG, "close: " + e.getMessage());
        }
    }

    // ---- Bluetooth search ----

    void setBluetoothStatus(String key) {
        bluetoothStatus = key;
        changed();
    }

    /** Remembers an instrument found by a search. */
    void addBluetooth(String name, String address) {
        synchronized (bluetooth) {
            if (address.equals(bluetooth.get(name))) return;
            bluetooth.put(name, address);
        }
        save();
        changed();
    }
}
