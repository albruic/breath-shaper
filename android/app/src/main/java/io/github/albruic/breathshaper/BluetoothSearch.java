package io.github.albruic.breathshaper;

import android.annotation.SuppressLint;
import android.bluetooth.BluetoothAdapter;
import android.bluetooth.BluetoothDevice;
import android.bluetooth.le.BluetoothLeScanner;
import android.bluetooth.le.ScanCallback;
import android.bluetooth.le.ScanFilter;
import android.bluetooth.le.ScanRecord;
import android.bluetooth.le.ScanResult;
import android.bluetooth.le.ScanSettings;
import android.os.Handler;
import android.os.Looper;
import android.os.ParcelUuid;
import android.util.Log;

import java.util.Collections;
import java.util.List;
import java.util.regex.Pattern;

/** Searches for Bluetooth LE MIDI instruments for some seconds. Permissions are already granted. */
@SuppressLint("MissingPermission")
final class BluetoothSearch extends ScanCallback implements Runnable {
    private static final long DURATION_MS = 12000;
    /** The service of every Bluetooth LE MIDI device. */
    private static final ParcelUuid MIDI = ParcelUuid.fromString("03B80E5A-EDE8-4B33-A751-6CE34EC4C700");
    /** Some instruments do not announce that service: recognise them by name. */
    private static final Pattern NAMES = Pattern.compile(
            "midi|travel|odisei|sax|clari|flute|\\bwind|aerophone|\\bewi|\\bnu(rad|evi|vi)|sylphyo|warbl|robkoo",
            Pattern.CASE_INSENSITIVE);

    private static BluetoothSearch current;

    private final Hub hub;
    private final BluetoothLeScanner scanner;
    private final Handler main = new Handler(Looper.getMainLooper());
    private boolean found;

    private BluetoothSearch(Hub hub, BluetoothLeScanner scanner) {
        this.hub = hub;
        this.scanner = scanner;
    }

    static void start(Hub hub) {
        if (current != null) return;
        BluetoothAdapter adapter = BluetoothAdapter.getDefaultAdapter();
        BluetoothLeScanner scanner = adapter == null ? null : adapter.getBluetoothLeScanner();
        if (scanner == null || !adapter.isEnabled()) {
            hub.setBluetoothStatus("bt_off");
            return;
        }
        BluetoothSearch s = new BluetoothSearch(hub, scanner);
        try {
            scanner.startScan(null, new ScanSettings.Builder()
                    .setScanMode(ScanSettings.SCAN_MODE_LOW_LATENCY).build(), s);
        } catch (RuntimeException e) {
            Log.w(Hub.TAG, "Bluetooth search", e);
            hub.setBluetoothStatus("bt_denied");
            return;
        }
        current = s;
        hub.setBluetoothStatus("bt_scanning");
        s.main.postDelayed(s, DURATION_MS);
    }

    /**
     * Looks for one known instrument without showing anything. Android connects to some instruments
     * only if it has seen them since Bluetooth was switched on.
     */
    static void refresh(String address) {
        BluetoothAdapter adapter = BluetoothAdapter.getDefaultAdapter();
        final BluetoothLeScanner scanner = adapter == null ? null : adapter.getBluetoothLeScanner();
        if (scanner == null || current != null) return;
        final ScanCallback nothing = new ScanCallback() { };
        try {
            scanner.startScan(Collections.singletonList(new ScanFilter.Builder().setDeviceAddress(address).build()),
                    new ScanSettings.Builder().setScanMode(ScanSettings.SCAN_MODE_LOW_LATENCY).build(), nothing);
        } catch (RuntimeException e) {
            return; // not allowed: then we connect without it
        }
        new Handler(Looper.getMainLooper()).postDelayed(new Runnable() {
            @Override
            public void run() {
                try {
                    scanner.stopScan(nothing);
                } catch (RuntimeException e) {
                    Log.w(Hub.TAG, "Bluetooth search", e);
                }
            }
        }, 4000);
    }

    /** End of the search. */
    @Override
    public void run() {
        if (current != this) return;
        current = null;
        try {
            scanner.stopScan(this);
        } catch (RuntimeException e) {
            Log.w(Hub.TAG, "Bluetooth search", e);
        }
        hub.setBluetoothStatus(found ? "bt_found" : "bt_none");
    }

    @Override
    public void onScanFailed(int errorCode) {
        Log.w(Hub.TAG, "Bluetooth search failed: " + errorCode);
        main.post(this);
    }

    @Override
    public void onBatchScanResults(List<ScanResult> results) {
        for (ScanResult r : results) onScanResult(0, r);
    }

    @Override
    public void onScanResult(int callbackType, ScanResult result) {
        ScanRecord record = result.getScanRecord();
        BluetoothDevice device = result.getDevice();
        String name = record == null ? null : record.getDeviceName();
        if (name == null) name = device.getName();
        boolean midi = record != null && record.getServiceUuids() != null
                && record.getServiceUuids().contains(MIDI);
        if (!midi && (name == null || !NAMES.matcher(name).find())) return;
        if (name == null || name.trim().isEmpty()) {
            name = "MIDI " + device.getAddress().substring(12);
        }
        found = true;
        hub.addBluetooth(name.trim(), device.getAddress());
    }
}
