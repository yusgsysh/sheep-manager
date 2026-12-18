package com.sheepmanager.offline;

import android.webkit.JavascriptInterface;

/** JavaScript bridge exposed as window.AndroidAPI inside the offline WebView. */
public final class AndroidAPI {

    private final MainActivity activity;

    AndroidAPI(MainActivity activity) {
        this.activity = activity;
    }

    @JavascriptInterface
    public void insertCalendarEvent(String json, String callbackId) {
        activity.insertCalendarEvent(json, callbackId);
    }
}
