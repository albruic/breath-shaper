package io.github.albruic.breathshaper;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.DialogInterface;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Bundle;
import android.util.Log;
import android.view.View;
import android.view.WindowInsets;
import android.webkit.JavascriptInterface;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;

import org.json.JSONException;
import org.json.JSONObject;

/**
 * Shows the same page as the desktop versions (app/ui/index.html, packed as an asset). The page
 * calls {@link Bridge#call} instead of the local web server.
 */
public class MainActivity extends Activity implements Hub.Listener {
    private static final String PAGE = "file:///android_asset/index.html";
    private static final int ASK_BLUETOOTH = 1, ASK_NOTIFICATIONS = 2;

    private Hub hub;
    private WebView web;

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        hub = Hub.get(this);
        web = new WebView(this);
        web.setBackgroundColor(0xFFF4F2EE);
        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setTextZoom(100);
        web.addJavascriptInterface(new Bridge(), "BreathShaperAndroid");
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                return true; // this window shows our own page only
            }
        });
        // Since Android 15 the window lies under the status and navigation bars: keep the page clear
        // of them. Older versions do that themselves and report nothing here.
        FrameLayout frame = new FrameLayout(this);
        frame.setBackgroundColor(0xFF24272C);
        frame.addView(web);
        frame.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
            @Override
            public WindowInsets onApplyWindowInsets(View v, WindowInsets in) {
                v.setPadding(in.getSystemWindowInsetLeft(), in.getSystemWindowInsetTop(),
                        in.getSystemWindowInsetRight(), in.getSystemWindowInsetBottom());
                return in.consumeSystemWindowInsets();
            }
        });
        setContentView(frame);
        web.loadUrl(PAGE);
        hub.setListener(this);
        showCrashReport();
        hub.autoStart();
    }

    @Override
    protected void onResume() {
        super.onResume();
        web.onResume();
        onStateChanged();
    }

    @Override
    protected void onPause() {
        web.onPause();
        super.onPause();
    }

    @Override
    protected void onDestroy() {
        hub.removeListener(this);
        web.destroy();
        super.onDestroy();
    }

    @Override
    public void onStateChanged() {
        web.evaluateJavascript("window.nativeStateChanged && nativeStateChanged()", null);
    }

    /** What the page can ask for. Called on a WebView thread. */
    private final class Bridge {
        @JavascriptInterface
        public String call(String path, String body) {
            try {
                return answer(path, body.isEmpty() ? new JSONObject() : new JSONObject(body)).toString();
            } catch (Exception e) {
                Log.e(Hub.TAG, path, e);
                return "{\"error\":" + JSONObject.quote(String.valueOf(e)) + "}";
            }
        }
    }

    private JSONObject answer(String path, JSONObject body) throws JSONException {
        switch (path) {
            case "/api/monitor":
                return hub.monitor();
            case "/api/settings":
                return hub.settings(body);
            case "/api/start":
                hub.start(body.optString("in"), body.optString("out"));
                onMain(new Runnable() {
                    @Override
                    public void run() {
                        askNotifications();
                    }
                });
                return hub.state();
            case "/api/stop":
                onMain(new Runnable() {
                    @Override
                    public void run() {
                        hub.stop();
                    }
                });
                return hub.state();
            case "/api/bluetooth":
                onMain(new Runnable() {
                    @Override
                    public void run() {
                        searchBluetooth(true);
                    }
                });
                return hub.state();
            case "/api/quit":
                onMain(new Runnable() {
                    @Override
                    public void run() {
                        hub.stop();
                        finishAndRemoveTask();
                    }
                });
                return hub.state();
            default:
                return hub.state();
        }
    }

    private void onMain(Runnable r) {
        runOnUiThread(r);
    }

    // ---- permissions ----

    private boolean granted(String permission) {
        return checkSelfPermission(permission) == PackageManager.PERMISSION_GRANTED;
    }

    private void searchBluetooth(boolean ask) {
        // Before Android 12, searching for Bluetooth devices counts as using the location.
        String[] needed = Build.VERSION.SDK_INT >= 31
                ? new String[] {"android.permission.BLUETOOTH_SCAN", "android.permission.BLUETOOTH_CONNECT"}
                : new String[] {"android.permission.ACCESS_FINE_LOCATION"};
        boolean ok = true;
        for (String p : needed) ok &= granted(p);
        if (ok) BluetoothSearch.start(hub);
        else if (ask) requestPermissions(needed, ASK_BLUETOOTH);
        else hub.setBluetoothStatus("bt_denied");
    }

    /** Without this permission the app works, but its notification stays hidden. */
    private void askNotifications() {
        String p = "android.permission.POST_NOTIFICATIONS";
        if (Build.VERSION.SDK_INT >= 33 && !granted(p)) requestPermissions(new String[] {p}, ASK_NOTIFICATIONS);
    }

    @Override
    public void onRequestPermissionsResult(int code, String[] permissions, int[] results) {
        if (code == ASK_BLUETOOTH) searchBluetooth(false);
        else PlayService.refresh();
    }

    // ---- crash report ----

    private void showCrashReport() {
        final String report = CrashReport.take(this);
        if (report == null) return;
        new AlertDialog.Builder(this)
                .setTitle(R.string.crash_title)
                .setMessage(getString(R.string.crash_text) + "\n\n" + report)
                .setPositiveButton(R.string.crash_copy, new DialogInterface.OnClickListener() {
                    @Override
                    public void onClick(DialogInterface d, int which) {
                        ((ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE))
                                .setPrimaryClip(ClipData.newPlainText("Breath Shaper", report));
                    }
                })
                .setNegativeButton(android.R.string.cancel, null)
                .show();
    }
}
