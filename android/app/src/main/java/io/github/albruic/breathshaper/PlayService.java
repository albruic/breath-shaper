package io.github.albruic.breathshaper;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.os.IBinder;
import android.util.Log;

/**
 * Keeps Breath Shaper running while another app (the synth) is in front. Android requires a
 * notification for this; it shows what is connected and has a Stop button.
 */
public class PlayService extends Service {
    private static final String CHANNEL = "playing";
    private static final int ID = 1;
    private static final String ACTION_STOP = "stop";

    // Main thread only
    private static PlayService current;
    private static boolean requested; // asked for, not created yet

    static void start(Context c) {
        if (current != null || requested) return;
        try {
            c.startForegroundService(new Intent(c, PlayService.class));
            requested = true;
        } catch (IllegalStateException e) {
            // Android 12+ refuses this while the app is in the background. We still play, but
            // Android may stop us at some point.
            Log.w(Hub.TAG, "no foreground service: " + e.getMessage());
        }
    }

    /**
     * Stops the service. Android crashes an app that does this between startForegroundService and
     * startForeground, so in that case onStartCommand does it, a moment later.
     */
    static void stop() {
        PlayService s = current;
        if (s == null) return;
        current = null;
        s.stopForeground(true);
        s.stopSelf();
    }

    /** Updates the notification after a change of connection. */
    static void refresh() {
        if (current != null) {
            current.getSystemService(NotificationManager.class).notify(ID, current.notification());
        }
    }

    @Override
    public void onCreate() {
        super.onCreate();
        current = this;
        requested = false;
        NotificationChannel ch = new NotificationChannel(CHANNEL, getString(R.string.channel),
                NotificationManager.IMPORTANCE_LOW);
        ch.setShowBadge(false);
        getSystemService(NotificationManager.class).createNotificationChannel(ch);
        startForeground(ID, notification());
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent != null && ACTION_STOP.equals(intent.getAction())) Hub.get(this).stop();
        // Stopped again before Android had even created us, or restarted for nothing.
        else if (!Hub.get(this).isWanted()) stop();
        return START_NOT_STICKY;
    }

    private Notification notification() {
        Hub hub = Hub.get(this);
        int immutable = PendingIntent.FLAG_IMMUTABLE;
        PendingIntent open = PendingIntent.getActivity(this, 0,
                new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP), immutable);
        PendingIntent stop = PendingIntent.getService(this, 0,
                new Intent(this, PlayService.class).setAction(ACTION_STOP), immutable);
        return new Notification.Builder(this, CHANNEL)
                .setSmallIcon(R.drawable.ic_notification)
                .setContentTitle(getString(hub.isRunning() ? R.string.running : R.string.waiting))
                .setContentText(hub.inputName())
                .setContentIntent(open)
                .setOngoing(true)
                .setShowWhen(false)
                .setColor(0xFFD0662B)
                .addAction(new Notification.Action.Builder(null, getString(R.string.stop), stop).build())
                .build();
    }

    @Override
    public void onDestroy() {
        if (current == this) current = null;
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }
}
