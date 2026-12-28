package io.github.albruic.breathshaper;

import android.content.Context;
import android.media.midi.*;
import android.os.Handler;

import org.json.JSONObject;

import java.util.*;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

/** Runs the real Hub, Sender, Engine and VirtualDevice on a small fake Android. */
public class HubTest {
    static final MidiManager midi = MidiManager.INSTANCE;
    static final String VIRTUAL = Hub.VIRTUAL_OUT;
    static final Context context = new Context();
    static Hub hub;
    static int checks;

    static final List<String> heard = Collections.synchronizedList(new ArrayList<>());
    static volatile CountDownLatch jam; // the synth app hangs while this is set
    static VirtualDevice device;

    // ---- helpers ----

    static void check(boolean ok, String what) {
        checks++;
        if (Handler.crash != null) throw new AssertionError("crash on the main thread before: " + what, Handler.crash);
        if (!ok) throw new AssertionError(what + "\n  state: " + stateText() + "\n  heard: " + heard);
    }

    static String stateText() {
        try { return hub.state().toString(); } catch (Exception e) { return e.toString(); }
    }

    interface Cond { boolean ok() throws Exception; }

    static void await(Cond c, String what) throws Exception {
        for (int i = 0; i < 2000 && !c.ok(); i++) Thread.sleep(1);
        check(c.ok(), what);
    }

    static void onMain(Runnable r) throws Exception { Handler.MAIN.submit(r).get(); }

    static String key() throws Exception { return hub.state().getString("status_key"); }

    static void awaitRunning() throws Exception { await(() -> hub.isRunning(), "runs"); }

    static void awaitKey(String k) throws Exception { await(() -> !hub.isRunning() && key().equals(k), "status " + k); }

    /** Everything played so far has gone through. */
    static void awaitHeard(String last) throws Exception { await(() -> !heard.isEmpty() && heard.get(heard.size() - 1).equals(last), "hears " + last); }

    static void freshHub() throws Exception {
        if (hub != null) onMain(() -> hub.stop());
        midi.forgetCallbacks();
        java.lang.reflect.Field f = Hub.class.getDeclaredField("instance");
        f.setAccessible(true);
        f.set(null, null);
        hub = Hub.get(context);
    }

    static void synthConnects() {
        MidiDeviceService.apps = new MidiReceiver() {
            @Override public void onSend(byte[] m, int o, int c, long t) {
                CountDownLatch j = jam;
                if (j != null) try { j.await(); } catch (InterruptedException e) { return; }
                StringBuilder s = new StringBuilder();
                for (int i = o; i < o + c; i++) s.append(String.format("%02x", m[i]));
                heard.add(s.toString());
            }
        };
        device = new VirtualDevice();
        device.onCreate();
        device.onDeviceStatusChanged(new MidiDeviceStatus(1));
    }

    static void synthLeaves() {
        device.onDeviceStatusChanged(new MidiDeviceStatus(0));
        device.onDestroy();
    }

    static void set(String json) throws Exception { hub.settings(new JSONObject(json)); }

    static FakeDevice clarinet() { return new FakeDevice(MidiDeviceInfo.TYPE_USB, "Travel Clarinet", 1, 1); }

    static void test(String name) { System.out.println("- " + name); heard.clear(); }

    // ---- tests ----

    public static void main(String[] a) {
        try {
            run();
            System.out.println("OK, " + checks + " checks");
            System.exit(0);
        } catch (Throwable e) {
            e.printStackTrace();
            System.exit(1);
        }
    }

    static void run() throws Exception {
        parser();
        hub = Hub.get(context);
        FakeDevice cl = clarinet();
        FakeDevice own = new FakeDevice(MidiDeviceInfo.TYPE_VIRTUAL, "Breath Shaper", 0, 1);
        FakeDevice app = new FakeDevice(MidiDeviceInfo.TYPE_VIRTUAL, "Synth app", 1, 1);
        midi.plug(own);
        midi.plug(app);

        test("very first time: starts by itself with the only USB instrument, but not after Stop");
        onMain(() -> hub.autoStart());
        check(!hub.isRunning() && !hub.isWanted(), "no instrument, nothing happens");
        midi.plug(cl);
        awaitRunning();
        check(hub.state().getJSONObject("settings").getString("in_port").equals("Travel Clarinet")
                && hub.state().getJSONObject("settings").getString("out_port").equals(VIRTUAL), "ports chosen");
        onMain(() -> hub.stop());
        midi.unplug(cl);

        test("lists: USB first, never our own device");
        cl = clarinet();
        midi.plug(cl);
        onMain(() -> { });
        check(!hub.isRunning() && !hub.isWanted(), "stays stopped");
        midi.plug(clarinet());
        JSONObject st = hub.state();
        check(st.getJSONArray("inputs").toString().equals("[\"Travel Clarinet\",\"Travel Clarinet #2\",\"Synth app\"]"), "inputs");
        check(st.getJSONArray("outputs").toString().equals("[\"" + VIRTUAL + "\",\"Synth app\",\"Travel Clarinet\",\"Travel Clarinet #2\"]"), "outputs");

        test("two instruments and nothing chosen yet: the user chooses");
        hub.start("", "");
        awaitKey("a_choose");
        freshHub();
        PlayService.running = false;
        onMain(() -> hub.autoStart());
        check(!hub.isRunning() && !hub.isWanted() && !PlayService.running, "idle");
        onMain(() -> hub.stop());
        midi.unplug(midi.devices.get(3));

        test("plays, even before the synth app listens; the synth gets the current breath");
        set("{\"vel_min\":20,\"vel_curve\":0.75}");
        hub.start("Travel Clarinet", VIRTUAL);
        awaitRunning();
        check(PlayService.running, "service runs");
        cl.play(0xB0, 2, 64);
        Thread.sleep(20);
        check(heard.isEmpty(), "nobody listens");
        synthConnects();
        awaitHeard("b00240");
        check(hub.state().getInt("clients") == 1, "one app listens");

        test("same velocities as the Logic and REAPER test: 3 18 50 105 -> 25 44 73 113");
        for (int v : new int[] {3, 18, 50, 105}) { cl.play(0x90, 60, v); cl.play(0x80, 60, 0); }
        await(() -> heard.size() == 8, "eight messages");
        check(heard.toString().equals("[903c19, 803c00, 903c2c, 803c00, 903c49, 803c00, 903c71, 803c00]"), "velocities");
        JSONObject m = hub.monitor();
        check(m.getInt("vel_in") == 105 && m.getInt("vel_out") == 113 && m.getInt("notes") == 4 && m.getInt("in") == 64, "monitor");

        test("cable pulled during a note: the note ends, then everything comes back by itself");
        cl.play(0x90, 64, 100);
        midi.unplug(cl);
        awaitKey("a_waiting");
        await(() -> heard.contains("804000") && heard.contains("b07b00"), "held note ended");
        check(PlayService.running && hub.isWanted(), "still there");
        check(cl.openDevices == 0 && cl.openOut == 0, "closed");
        cl = clarinet(); // Android gives a plugged-in device a new id
        midi.plug(cl);
        awaitRunning();
        cl.play(0xB0, 2, 99);
        awaitHeard("b00263");

        test("another device removed: nothing changes");
        FakeDevice other = new FakeDevice(MidiDeviceInfo.TYPE_USB, "Keyboard", 1, 1);
        midi.plug(other); midi.unplug(other);
        Thread.sleep(20);
        check(hub.isRunning() && cl.openOut == 1, "still running");

        test("stop: closes everything and stays stopped when the instrument returns");
        onMain(() -> hub.stop());
        check(!hub.isRunning() && !PlayService.running && cl.openDevices == 0 && cl.openOut == 0, "stopped");
        midi.unplug(cl); midi.plug(cl);
        Thread.sleep(30);
        check(!hub.isRunning(), "stays stopped");

        test("reopened app: saved settings and ports, starts by itself");
        freshHub();
        check(hub.settingsJson().getInt("vel_min") == 20 && hub.settingsJson().getDouble("vel_curve") == 0.75, "settings kept");
        onMain(() -> hub.autoStart());
        awaitRunning();

        test("reopened app without the instrument: waits, then starts when it is plugged in");
        midi.unplug(cl);
        freshHub();
        PlayService.running = false;
        onMain(() -> hub.autoStart());
        awaitKey("a_waiting");
        check(!PlayService.running, "no notification while there is nothing to play");
        midi.plug(cl);
        awaitRunning();

        test("the synth app hangs: the window and Stop still answer");
        jam = new CountDownLatch(1);
        for (int i = 0; i < 5000; i++) cl.play(0xB0, 2, i & 127);
        long t = System.nanoTime();
        hub.monitor(); hub.state(); set("{\"vel_min\":21}");
        check(System.nanoTime() - t < 100e6, "window answers");
        onMain(() -> hub.stop());
        check(System.nanoTime() - t < 2e9, "stop answers");
        jam.countDown(); jam = null;

        test("smoothing: arrives, then rests");
        set("{\"smoothing_ms\":30,\"vel_min\":1}");
        hub.start("Travel Clarinet", VIRTUAL);
        awaitRunning();
        heard.clear();
        cl.play(0xB0, 2, 0); Thread.sleep(300); cl.play(0xB0, 2, 127);
        awaitHeard("b0027f");
        int n = heard.size();
        check(n > 10, "goes there in steps: " + n);
        Thread.sleep(50);
        check(heard.size() == n, "rests");
        set("{\"copy_cc11\":true}");
        awaitHeard("b00b7f");
        set("{\"smoothing_ms\":0,\"copy_cc11\":false}");

        test("attack wait: the first note gets the real attack, the flutter at the end is not played");
        set("{\"attack_ms\":20,\"vel_curve\":1}");
        cl.play(0xB0, 2, 3);
        Thread.sleep(30);
        heard.clear();
        cl.play(0x90, 60, 3); // what the Travel Clarinet sends for a strong first note
        cl.play(0xB0, 2, 60); cl.play(0xB0, 2, 120);
        long t1 = System.nanoTime();
        awaitHeard("903c78");
        long waited = (System.nanoTime() - t1) / 1000000;
        check(waited >= 15 && waited < 60, "waited " + waited + " ms");
        check(heard.indexOf("b00278") < heard.indexOf("903c78"), "the breath is there before the note");
        cl.play(0x80, 60, 0); cl.play(0x90, 62, 110);
        cl.play(0xB0, 2, 6);
        cl.play(0x80, 62, 0); cl.play(0x90, 60, 6); cl.play(0xB0, 2, 1); cl.play(0x80, 60, 0);
        Thread.sleep(60);
        check(heard.toString().endsWith("903c78, 803c00, 903e6e, b00206, 803e00, b00201]"), "tied note at once, no flutter");
        set("{\"attack_ms\":0,\"vel_curve\":0.75}");

        test("attack wait: a full breath does not wait");
        set("{\"attack_ms\":200,\"vel_curve\":1}");
        cl.play(0xB0, 2, 3);
        heard.clear();
        cl.play(0x90, 60, 3); cl.play(0xB0, 2, 60);
        Thread.sleep(30);
        check(!heard.toString().contains("903c"), "waits");
        long t2 = System.nanoTime();
        cl.play(0xB0, 2, 127);
        awaitHeard("903c7f");
        check(System.nanoTime() - t2 < 100e6, "at once");
        cl.play(0x80, 60, 0);
        set("{\"attack_ms\":0,\"vel_curve\":0.75}");

        test("saved settings survive");
        set("{\"presets\":[{\"name\":\"Piano d\u2019été\",\"values\":{\"vel_min\":30}}]}");
        set("{\"vel_min\":1}");
        check(hub.settingsJson().getJSONArray("presets").getJSONObject(0).getString("name").equals("Piano d\u2019été"), "kept");
        Engine.Settings again = new Engine.Settings();
        Hub.apply(again, new JSONObject(hub.settingsJson().toString()));
        check(again.presets.contains("vel_min") && again.vel_min == 1, "written and read again");

        test("output channel and filter");
        set("{\"out_channel\":3,\"block_program\":true,\"block_cc\":\"64, 70-72\"}");
        Thread.sleep(30);
        heard.clear();
        cl.play(0xC0, 5); cl.play(0xB0, 64, 127); cl.play(0xB0, 71, 9); cl.play(0xB0, 74, 9);
        cl.play(0x90, 60, 127); cl.play(0x80, 60, 0);
        Thread.sleep(60);
        check(heard.toString().contains("b24a09, 923c7f, 823c00]") && !heard.toString().contains("c2"), "on channel 3, filtered");
        check(hub.monitor().getJSONArray("other").getInt(1) == 74 && hub.settingsJson().getString("block_cc").equals("64, 70-72"), "shown and saved");
        set("{\"out_channel\":0,\"block_program\":false,\"block_cc\":\"\"}");

        test("only the breath, then only some notes");
        cl.play(0x90, 64, 100);
        Thread.sleep(30);
        heard.clear();
        set("{\"block_notes\":true}");
        Thread.sleep(30);
        check(heard.toString().contains("804000"), "the note that was sounding ends");
        heard.clear();
        cl.play(0x80, 64, 0); cl.play(0x90, 60, 90); cl.play(0xB0, 2, 77); cl.play(0x80, 60, 0);
        Thread.sleep(40);
        check(heard.toString().equals("[b0024d]"), "breath only");
        set("{\"keep_from\":72,\"keep_to\":60}");
        Thread.sleep(30); // the breath is sent again after a change
        heard.clear();
        cl.play(0x90, 59, 127); cl.play(0x90, 60, 127); cl.play(0x80, 60, 0); cl.play(0x80, 59, 0); cl.play(0x90, 73, 127);
        Thread.sleep(40);
        check(heard.toString().equals("[903c7f, 803c00]"), "60 to 72 only: " + heard);
        check(hub.settingsJson().getInt("keep_from") == 60 && hub.monitor().getJSONArray("note").getInt(1) == 1, "shown and saved");
        set("{\"block_notes\":false,\"keep_from\":-1}");
        cl.play(0x80, 73, 0);

        test("transpose and octave");
        set("{\"transpose\":-2,\"octave\":-2}");
        Thread.sleep(30);
        heard.clear();
        cl.play(0x90, 52, 127);
        Thread.sleep(30);
        set("{\"transpose\":0,\"octave\":0}");
        cl.play(0x80, 52, 0);
        Thread.sleep(40);
        check(heard.get(0).equals("901a7f") && heard.contains("801a00"), "26 starts and ends: " + heard);

        test("the synth app leaves and returns");
        synthLeaves();
        check(hub.state().getInt("clients") == 0 && hub.isRunning(), "still running");
        cl.play(0xB0, 2, 50);
        heard.clear();
        synthConnects();
        awaitHeard("b00232");

        test("opening the synth app wakes us up, unless the user pressed Stop");
        synthLeaves();
        onMain(() -> hub.stop());
        synthConnects();
        Thread.sleep(30);
        check(!hub.isRunning(), "stays stopped");
        synthLeaves();
        midi.forgetCallbacks();
        java.lang.reflect.Field f = Hub.class.getDeclaredField("instance");
        f.setAccessible(true);
        f.set(null, null); // Android had ended our process
        synthConnects();
        hub = Hub.get(context);
        awaitRunning();
        cl.play(0xB0, 2, 51);
        awaitHeard("b00233");

        test("another device as output");
        hub.start("Travel Clarinet", "Synth app");
        await(() -> hub.isRunning() && app.openIn == 1, "runs to the synth");
        cl.play(0x90, 60, 127);
        await(() -> app.received.contains("903c7f"), "arrives");
        midi.unplug(app);
        awaitKey("a_waiting");
        midi.plug(app);
        awaitRunning();
        onMain(() -> hub.stop());
        check(app.received.contains("803c00") && app.openIn == 0 && app.openDevices == 0 && cl.openDevices == 0, "closed");
        app.inputBusy = true;
        hub.start("Travel Clarinet", "Synth app");
        awaitKey("a_outfail");
        check(!PlayService.running && cl.openDevices == 0 && app.openDevices == 0, "cleaned up");

        test("instrument that refuses, or never answers");
        cl.mode = FakeDevice.Mode.REFUSE;
        hub.start("Travel Clarinet", VIRTUAL);
        awaitKey("a_openfail");
        check(!PlayService.running, "service stopped");
        cl.mode = FakeDevice.Mode.SILENT;
        hub.start("Travel Clarinet", VIRTUAL);
        awaitKey("a_connecting");
        awaitKey("a_openfail");
        cl.mode = FakeDevice.Mode.OK;

        test("Bluetooth: found, connects, drops, comes back");
        FakeDevice bt = new FakeDevice(MidiDeviceInfo.TYPE_BLUETOOTH, "Travel Clarinet BLE", 1, 1);
        midi.air.put("AA:BB:CC:DD:EE:FF", bt);
        hub.addBluetooth("Travel Clarinet BLE", "AA:BB:CC:DD:EE:FF");
        check(hub.state().getJSONArray("inputs").toString().contains("Travel Clarinet BLE (Bluetooth)"), "listed");
        hub.start("Travel Clarinet BLE (Bluetooth)", VIRTUAL);
        awaitRunning();
        check(hub.state().getJSONArray("inputs").toString().split("BLE").length == 2, "listed once");
        bt.play(0xB0, 2, 11);
        awaitHeard("b0020b");
        midi.air.clear();
        midi.unplug(bt);
        awaitKey("a_waiting");
        Thread.sleep(100);
        bt = new FakeDevice(MidiDeviceInfo.TYPE_BLUETOOTH, "Travel Clarinet BLE", 1, 1);
        midi.air.put("AA:BB:CC:DD:EE:FF", bt);
        awaitRunning();
        Context.bluetoothAllowed = false;
        hub.start("Travel Clarinet BLE (Bluetooth)", VIRTUAL);
        awaitKey("bt_denied");
        Context.bluetoothAllowed = true;

        test("3000 random Start / Stop / plug / unplug while playing: nothing left open");
        Random r = new Random(7);
        final FakeDevice c = cl;
        app.inputBusy = false;
        Thread player = new Thread(() -> { while (!Thread.interrupted()) { c.play(0xB0, 2, 5, 0x90, 60, 90); c.play(0xB0, 2, 80, 0x80, 60, 0); Thread.yield(); } });
        player.start();
        for (int i = 0; i < 3000; i++) {
            c.openDelayMs = r.nextInt(4);
            switch (r.nextInt(6)) {
                case 0: onMain(() -> hub.stop()); break;
                case 1: if (midi.devices.contains(c)) midi.unplug(c); else midi.plug(c); break;
                case 2: hub.start("Travel Clarinet", "Synth app"); break;
                case 3: Thread.sleep(r.nextInt(3)); break;
                case 4: hub.state(); break;
                default: hub.start("Travel Clarinet", VIRTUAL);
            }
        }
        if (!midi.devices.contains(c)) midi.plug(c);
        hub.start("Travel Clarinet", VIRTUAL);
        awaitRunning();
        Thread.sleep(100);
        check(c.openDevices == 1 && c.openOut == 1 && app.openIn == 0 && app.openDevices == 0, "one connection: " + c.openDevices + c.openOut + app.openIn + app.openDevices);
        onMain(() -> hub.stop());
        Thread.sleep(100);
        check(c.openDevices == 0 && c.openOut == 0 && !PlayService.running, "all closed");
        player.interrupt();
    }

    static void parser() {
        test("MIDI stream: split, joined, running status, SysEx, clock");
        final List<String> got = new ArrayList<>();
        Engine.Parser p = new Engine.Parser(m -> { StringBuilder s = new StringBuilder(); for (byte b : m) s.append(String.format("%02x", b)); got.add(s.toString()); });
        int[][] chunks = {{0x12, 0x90}, {0x3C}, {0x40, 0x3C, 0x00}, {0xB0, 2, 0xF8, 5, 2, 6}, {0xF0, 1, 2, 0xF8, 3}, {4, 0xF7, 9, 0xC1, 7, 8},
            {0xF6, 0xF2, 1, 2, 3}, {0xE0, 0, 0x90, 60, 1}, {}};
        for (int[] k : chunks) {
            byte[] b = new byte[k.length + 3];
            for (int i = 0; i < k.length; i++) b[i + 2] = (byte) k[i];
            p.feed(b, 2, k.length);
        }
        check(got.toString().equals("[903c40, 903c00, f8, b00205, b00206, f8, c107, c108, f6, f20102, 903c01]"), "parser: " + got);
    }
}
