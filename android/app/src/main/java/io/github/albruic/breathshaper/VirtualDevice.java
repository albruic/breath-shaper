package io.github.albruic.breathshaper;

import android.media.midi.MidiDeviceService;
import android.media.midi.MidiDeviceStatus;
import android.media.midi.MidiReceiver;

/**
 * The virtual MIDI device "Breath Shaper" that synth apps see (declared in the manifest and in
 * res/xml/virtual_device.xml). Android creates this service when an app opens the device and
 * destroys it when the last app closes it.
 */
public class VirtualDevice extends MidiDeviceService {
    /** Reaches every connected app, null when nobody listens. */
    static volatile MidiReceiver receiver;
    /** How many apps listen. */
    static volatile int clients;

    @Override
    public void onCreate() {
        super.onCreate();
        MidiReceiver[] r = getOutputPortReceivers();
        receiver = r != null && r.length > 0 ? r[0] : null;
    }

    @Override
    public MidiReceiver[] onGetInputPortReceivers() {
        return new MidiReceiver[0]; // other apps only listen to this device
    }

    @Override
    public void onDeviceStatusChanged(MidiDeviceStatus status) {
        int before = clients;
        clients = status.getOutputPortOpenCount(0);
        Hub.get(this).clientsChanged(clients > before);
    }

    @Override
    public void onDestroy() {
        receiver = null;
        clients = 0;
        Hub.get(this).clientsChanged(false);
        super.onDestroy();
    }
}
