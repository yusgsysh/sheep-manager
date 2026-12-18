package com.sheepmanager.offline;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.Intent;
import android.net.Uri;
import android.provider.MediaStore;
import android.webkit.MimeTypeMap;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebView;
import androidx.activity.result.ActivityResultLauncher;
import androidx.activity.result.contract.ActivityResultContracts;
import androidx.core.content.FileProvider;
import com.getcapacitor.Bridge;
import com.getcapacitor.BridgeWebChromeClient;
import java.io.File;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * File chooser for photo uploads: offers both the system picker and the camera,
 * and returns the selected or captured image URI to the WebView.
 */
final class OfflineWebChromeClient extends BridgeWebChromeClient {

    private final Bridge bridge;
    private final ActivityResultLauncher<Intent> chooserLauncher;
    private ValueCallback<Uri[]> pendingCallback;
    private Uri pendingCameraUri;

    OfflineWebChromeClient(Bridge bridge) {
        super(bridge);
        this.bridge = bridge;
        this.chooserLauncher = bridge.registerForActivityResult(
            new ActivityResultContracts.StartActivityForResult(),
            result -> {
                ValueCallback<Uri[]> callback = pendingCallback;
                Uri cameraUri = pendingCameraUri;
                pendingCallback = null;
                pendingCameraUri = null;
                if (callback == null) return;

                Uri[] uris = null;
                if (result.getResultCode() == Activity.RESULT_OK) {
                    Intent data = result.getData();
                    if (data != null && data.getClipData() != null) {
                        ClipData clip = data.getClipData();
                        uris = new Uri[clip.getItemCount()];
                        for (int i = 0; i < clip.getItemCount(); i++) {
                            uris[i] = clip.getItemAt(i).getUri();
                        }
                    } else if (data != null && data.getData() != null) {
                        uris = new Uri[] { data.getData() };
                    } else if (cameraUri != null) {
                        uris = new Uri[] { cameraUri };
                    }
                }
                callback.onReceiveValue(uris);
            }
        );
    }

    @Override
    public boolean onShowFileChooser(WebView webView, ValueCallback<Uri[]> filePathCallback, FileChooserParams fileChooserParams) {
        if (pendingCallback != null) {
            pendingCallback.onReceiveValue(null);
        }
        pendingCallback = filePathCallback;
        pendingCameraUri = null;

        Intent picker = fileChooserParams.createIntent();
        configurePicker(picker, fileChooserParams);
        Intent camera = createCameraIntent(fileChooserParams);

        Intent launch;
        if (camera != null) {
            launch = Intent.createChooser(picker, "选择照片");
            launch.putExtra(Intent.EXTRA_INITIAL_INTENTS, new Intent[] { camera });
            launch.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_GRANT_WRITE_URI_PERMISSION);
        } else {
            launch = picker;
        }
        try {
            chooserLauncher.launch(launch);
        } catch (ActivityNotFoundException error) {
            pendingCallback = null;
            pendingCameraUri = null;
            filePathCallback.onReceiveValue(null);
        }
        return true;
    }

    private static void configurePicker(Intent intent, FileChooserParams params) {
        if (params.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE) {
            intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
        }
        String[] acceptTypes = params.getAcceptTypes();
        if (acceptTypes == null || acceptTypes.length == 0) return;
        List<String> types = new ArrayList<>();
        MimeTypeMap mimeMap = MimeTypeMap.getSingleton();
        for (String accept : acceptTypes) {
            if (accept == null) continue;
            accept = accept.trim();
            if (accept.isEmpty()) continue;
            if (accept.startsWith(".")) {
                String mapped = mimeMap.getMimeTypeFromExtension(accept.substring(1).toLowerCase(Locale.US));
                if (mapped != null && !types.contains(mapped)) types.add(mapped);
            } else if (!types.contains(accept)) {
                types.add(accept);
            }
        }
        if (types.isEmpty()) return;
        if (types.size() > 1) {
            intent.setType("*/*");
            intent.putExtra(Intent.EXTRA_MIME_TYPES, types.toArray(new String[0]));
        } else if (intent.getType() == null || intent.getType().startsWith(".") || intent.getType().equals("*/*")) {
            intent.setType(types.get(0));
        }
    }

    private Intent createCameraIntent(FileChooserParams params) {
        if (!acceptsImages(params)) return null;
        Intent intent = new Intent(MediaStore.ACTION_IMAGE_CAPTURE);
        if (intent.resolveActivity(bridge.getContext().getPackageManager()) == null) {
            return null;
        }
        try {
            File photo = File.createTempFile("sheep-photo-", ".jpg", bridge.getContext().getCacheDir());
            Uri uri = FileProvider.getUriForFile(
                bridge.getContext(),
                bridge.getContext().getPackageName() + ".fileprovider",
                photo
            );
            intent.putExtra(MediaStore.EXTRA_OUTPUT, uri);
            intent.addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION | Intent.FLAG_GRANT_READ_URI_PERMISSION);
            pendingCameraUri = uri;
            return intent;
        } catch (IOException | IllegalArgumentException error) {
            return null;
        }
    }

    private static boolean acceptsImages(FileChooserParams params) {
        String[] acceptTypes = params.getAcceptTypes();
        if (acceptTypes == null) return false;
        for (String accept : acceptTypes) {
            if (accept == null) continue;
            String value = accept.trim().toLowerCase(Locale.US);
            if (value.startsWith("image/")) return true;
            if (value.startsWith(".")) {
                String ext = value.substring(1);
                if (
                    ext.equals("jpg") ||
                    ext.equals("jpeg") ||
                    ext.equals("png") ||
                    ext.equals("heic") ||
                    ext.equals("heif") ||
                    ext.equals("webp") ||
                    ext.equals("gif") ||
                    ext.equals("bmp") ||
                    ext.equals("tif") ||
                    ext.equals("tiff")
                ) {
                    return true;
                }
            }
        }
        return false;
    }
}
