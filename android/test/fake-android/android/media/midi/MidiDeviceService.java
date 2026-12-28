package android.media.midi;
/** receiver: set by the test before onCreate, stands for the connected apps. */
public abstract class MidiDeviceService extends android.content.Context {
    public static MidiReceiver apps;
    public void onCreate() {} public void onDestroy() {}
    public abstract MidiReceiver[] onGetInputPortReceivers();
    public MidiReceiver[] getOutputPortReceivers() { return new MidiReceiver[] {apps}; }
    public void onDeviceStatusChanged(MidiDeviceStatus s) {}
}
