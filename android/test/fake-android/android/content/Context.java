package android.content;
import java.io.File;
import android.content.pm.PackageManager;
import android.media.midi.MidiManager;
public class Context {
    public static final int MODE_PRIVATE = 0;
    public static final String MIDI_SERVICE = "midi";
    public static boolean bluetoothAllowed = true;
    static final SharedPreferences PREFS = new SharedPreferences();
    public Context getApplicationContext() { return this; }
    public SharedPreferences getSharedPreferences(String n, int m) { return PREFS; }
    public Object getSystemService(String n) { return MidiManager.INSTANCE; }
    public PackageManager getPackageManager() { return new PackageManager(); }
    public String getPackageName() { return "test"; }
    public int checkSelfPermission(String p) { return bluetoothAllowed ? 0 : -1; }
    public File getFilesDir() { return new File("/tmp"); }
}
