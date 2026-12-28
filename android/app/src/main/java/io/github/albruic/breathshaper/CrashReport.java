package io.github.albruic.breathshaper;

import android.content.Context;
import android.os.Build;
import android.util.Log;

import java.io.DataInputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;

/** Keeps the reason of a crash on the phone and shows it at the next start. Nothing is sent. */
final class CrashReport {
    private CrashReport() {}

    private static boolean installed;

    private static File file(Context c) {
        return new File(c.getFilesDir(), "crash.txt");
    }

    static void install(Context context) {
        if (installed) return;
        installed = true;
        final Context c = context.getApplicationContext();
        final Thread.UncaughtExceptionHandler next = Thread.getDefaultUncaughtExceptionHandler();
        Thread.setDefaultUncaughtExceptionHandler(new Thread.UncaughtExceptionHandler() {
            @Override
            public void uncaughtException(Thread t, Throwable e) {
                String text = Build.MANUFACTURER + " " + Build.MODEL + ", Android " + Build.VERSION.RELEASE
                        + "\n" + Log.getStackTraceString(e);
                try (FileOutputStream out = new FileOutputStream(file(c))) {
                    out.write(text.getBytes(StandardCharsets.UTF_8));
                } catch (IOException x) {
                    Log.w(Hub.TAG, "crash report not saved", x);
                }
                if (next != null) next.uncaughtException(t, e);
            }
        });
    }

    /** The report of the last crash, once, or null. */
    static String take(Context c) {
        File f = file(c);
        if (!f.exists()) return null;
        byte[] text = new byte[(int) f.length()];
        try (DataInputStream in = new DataInputStream(new FileInputStream(f))) {
            in.readFully(text);
            return new String(text, StandardCharsets.UTF_8);
        } catch (IOException e) {
            return null;
        } finally {
            if (!f.delete()) Log.w(Hub.TAG, "crash report not deleted");
        }
    }
}
