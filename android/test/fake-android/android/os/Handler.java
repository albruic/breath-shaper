package android.os;
import java.util.concurrent.*;
/** One "main thread" for all handlers. Delays run 100 times faster. */
public class Handler {
    public static final ScheduledThreadPoolExecutor MAIN = new ScheduledThreadPoolExecutor(1, r -> { Thread t = new Thread(r, "main"); t.setDaemon(true); return t; });
    public static volatile Throwable crash;
    public Handler(Looper l) {}
    public boolean post(Runnable r) { return postDelayed(r, 0); }
    public boolean postDelayed(Runnable r, long ms) {
        MAIN.schedule(() -> { try { r.run(); } catch (Throwable e) { e.printStackTrace(); crash = e; } }, ms * 10, TimeUnit.MICROSECONDS);
        return true;
    }
}
