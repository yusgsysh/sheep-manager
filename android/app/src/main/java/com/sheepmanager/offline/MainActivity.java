package com.sheepmanager.offline;

import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.os.Bundle;
import android.provider.CalendarContract;
import android.util.Log;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.WebView;
import androidx.activity.EdgeToEdge;
import androidx.activity.OnBackPressedCallback;
import com.getcapacitor.BridgeActivity;
import com.getcapacitor.CapConfig;
import com.sheepmanager.mobile.Mobile;
import java.io.File;
import java.time.ZoneId;
import java.util.HashMap;
import java.util.Map;
import org.json.JSONObject;

public class MainActivity extends BridgeActivity {

    private static final String TAG = "SheepManager";
    private static final int CALENDAR_REQUEST_BASE = 4100;
    private static final String DEFAULT_TIMEZONE = "Asia/Shanghai";

    private final Map<Integer, String> calendarCallbacks = new HashMap<>();
    private int nextCalendarRequest = CALENDAR_REQUEST_BASE;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        EdgeToEdge.enable(this);
        getOnBackPressedDispatcher().addCallback(
            this,
            new OnBackPressedCallback(true) {
                @Override
                public void handleOnBackPressed() {
                    if (bridge != null && bridge.getWebView() != null && bridge.getWebView().canGoBack()) {
                        bridge.getWebView().goBack();
                        return;
                    }
                    setEnabled(false);
                    getOnBackPressedDispatcher().onBackPressed();
                    setEnabled(true);
                }
            }
        );
    }

    @Override
    protected void load() {
        String url = null;
        String startupError = null;
        try {
            url = startOfflineServer();
        } catch (Throwable error) {
            startupError = error.getMessage() != null ? error.getMessage() : error.toString();
            Log.e(TAG, "failed to start embedded server", error);
        }

        if (url != null) {
            try {
                boolean debuggable = (getApplicationInfo().flags & ApplicationInfo.FLAG_DEBUGGABLE) != 0;
                JSONObject plugins = new JSONObject();
                JSONObject systemBars = new JSONObject();
                systemBars.put("insetsHandling", "css");
                systemBars.put("initialViewportFitValueHint", "cover");
                plugins.put("SystemBars", systemBars);
                config = new CapConfig.Builder(this)
                    .setServerUrl(url)
                    .setAllowNavigation(new String[] { "127.0.0.1", "localhost" })
                    .setBackgroundColor("#f6f5f0")
                    .setLoggingEnabled(debuggable)
                    .setWebContentsDebuggingEnabled(debuggable)
                    .setPluginsConfiguration(plugins)
                    .create();
            } catch (Exception error) {
                startupError = error.getMessage() != null ? error.getMessage() : error.toString();
                Log.e(TAG, "failed to build Capacitor config", error);
                url = null;
            }
        }
        if (config == null) {
            config = new CapConfig.Builder(this).setLoggingEnabled(false).create();
        }

        WebView preLoadWebView = findWebView(findViewById(android.R.id.content));
        if (preLoadWebView != null) {
            preLoadWebView.addJavascriptInterface(new AndroidAPI(this), "AndroidAPI");
        }

        super.load();

        if (getBridge() != null && getBridge().getWebView() != null) {
            WebView webView = getBridge().getWebView();
            if (preLoadWebView == null) {
                webView.addJavascriptInterface(new AndroidAPI(this), "AndroidAPI");
            }
            webView.setWebChromeClient(new OfflineWebChromeClient(getBridge()));
            if (url == null) {
                webView.loadDataWithBaseURL(null, errorPage(startupError), "text/html", "utf-8", null);
            }
        }
    }

    private static WebView findWebView(View view) {
        if (view instanceof WebView) return (WebView) view;
        if (view instanceof ViewGroup) {
            ViewGroup group = (ViewGroup) view;
            for (int i = 0; i < group.getChildCount(); i++) {
                WebView found = findWebView(group.getChildAt(i));
                if (found != null) return found;
            }
        }
        return null;
    }

    private String startOfflineServer() throws Exception {
        File dataDir = new File(getFilesDir(), "sheep-data");
        String timezone = ZoneId.systemDefault().getId();
        if (!ZoneId.getAvailableZoneIds().contains(timezone)) {
            timezone = DEFAULT_TIMEZONE;
        }
        String secret = OfflineSecret.getOrCreate(this);
        return Mobile.start(dataDir.getAbsolutePath(), timezone, secret);
    }

    private static String errorPage(String message) {
        String detail = message == null ? "" : message;
        detail = detail.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;");
        return (
            "<!doctype html><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
            "<body style=\"font-family:sans-serif;padding:24px;background:#f6f5f0;color:#20251f\">" +
            "<h2>启动失败</h2><p>本地服务未能启动，请重新打开应用。</p><pre style=\"white-space:pre-wrap;font-size:12px;color:#666\">" +
            detail +
            "</pre></body>"
        );
    }

    void insertCalendarEvent(String json, String callbackId) {
        runOnUiThread(() -> {
            int requestCode = nextCalendarRequest++;
            calendarCallbacks.put(requestCode, callbackId);
            try {
                JSONObject data = new JSONObject(json);
                Intent intent = new Intent(Intent.ACTION_INSERT);
                intent.setData(CalendarContract.Events.CONTENT_URI);
                intent.putExtra(CalendarContract.Events.TITLE, data.optString("title"));
                intent.putExtra(CalendarContract.Events.DESCRIPTION, data.optString("description"));
                String location = data.optString("location");
                if (!location.isEmpty()) {
                    intent.putExtra(CalendarContract.Events.EVENT_LOCATION, location);
                }
                boolean allDay = data.optBoolean("allDay", true);
                intent.putExtra(CalendarContract.Events.ALL_DAY, allDay ? 1 : 0);
                long start = data.optLong("start", System.currentTimeMillis());
                long end = data.optLong("end", start + 24 * 60 * 60 * 1000L);
                intent.putExtra(CalendarContract.EXTRA_EVENT_BEGIN_TIME, start);
                intent.putExtra(CalendarContract.EXTRA_EVENT_END_TIME, end);
                startActivityForResult(intent, requestCode);
            } catch (Exception error) {
                calendarCallbacks.remove(requestCode);
                Log.w(TAG, "calendar insert unavailable", error);
                dispatchIntentResult(callbackId, false);
            }
        });
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        String callbackId = calendarCallbacks.remove(requestCode);
        if (callbackId != null) {
            dispatchIntentResult(callbackId, resultCode == RESULT_OK);
            return;
        }
        super.onActivityResult(requestCode, resultCode, data);
    }

    private void dispatchIntentResult(String callbackId, boolean success) {
        if (callbackId == null || getBridge() == null || getBridge().getWebView() == null) return;
        String script =
            "window.dispatchEvent(new CustomEvent('intentResult', { detail: { callbackId: " +
            JSONObject.quote(callbackId) +
            ", success: " +
            success +
            " } }));";
        getBridge().getWebView().evaluateJavascript(script, null);
    }

    @Override
    protected void onDestroy() {
        super.onDestroy();
        try {
            Mobile.stop();
        } catch (Exception error) {
            Log.w(TAG, "failed to stop embedded server", error);
        }
    }
}
