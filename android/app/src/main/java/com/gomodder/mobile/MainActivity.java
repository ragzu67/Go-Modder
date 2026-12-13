package com.gomodder.mobile;

import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Color;
import android.net.Uri;
import android.os.Bundle;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import java.net.URI;
import java.net.URISyntaxException;

public final class MainActivity extends Activity {
    private static final String PREFERENCES = "go_modder";
    private static final String SERVER_KEY = "server_url";
    private static final int FILE_CHOOSER_REQUEST = 1001;
    private static final int BACKGROUND = Color.rgb(17, 19, 26);
    private static final int PANEL = Color.rgb(26, 29, 39);
    private static final int ACCENT = Color.rgb(119, 230, 178);

    private WebView webView;
    private LinearLayout root;
    private ValueCallback<Uri[]> pendingFileCallback;
    private String serverUrl;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        serverUrl = getPreferences(MODE_PRIVATE).getString(SERVER_KEY, "");
        if (savedInstanceState != null) {
            serverUrl = savedInstanceState.getString(SERVER_KEY, serverUrl);
        }
        showServerScreen();
    }

    @Override
    protected void onSaveInstanceState(Bundle state) {
        state.putString(SERVER_KEY, serverUrl);
        super.onSaveInstanceState(state);
    }

    private void showServerScreen() {
        root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setGravity(Gravity.CENTER_VERTICAL);
        root.setPadding(dp(24), dp(24), dp(24), dp(24));
        root.setBackgroundColor(BACKGROUND);

        TextView title = new TextView(this);
        title.setText("Go-Modder");
        title.setTextColor(Color.WHITE);
        title.setTextSize(30);
        title.setGravity(Gravity.CENTER);
        root.addView(title, matchWrap());

        TextView instructions = new TextView(this);
        instructions.setText(R.string.server_instructions);
        instructions.setTextColor(Color.LTGRAY);
        instructions.setTextSize(16);
        instructions.setPadding(0, dp(18), 0, dp(18));
        root.addView(instructions, matchWrap());

        EditText address = new EditText(this);
        address.setSingleLine(true);
        address.setTextColor(Color.WHITE);
        address.setHintTextColor(Color.GRAY);
        address.setHint(R.string.server_address_hint);
        address.setInputType(android.text.InputType.TYPE_CLASS_TEXT | android.text.InputType.TYPE_TEXT_VARIATION_URI);
        address.setText(serverUrl);
        address.setSelectAllOnFocus(true);
        root.addView(address, matchWrap());

        Button connect = new Button(this);
        connect.setText(R.string.connect);
        connect.setTextColor(BACKGROUND);
        connect.setBackgroundTintList(android.content.res.ColorStateList.valueOf(ACCENT));
        LinearLayout.LayoutParams buttonParams = matchWrap();
        buttonParams.topMargin = dp(12);
        root.addView(connect, buttonParams);
        connect.setOnClickListener(view -> connect(address.getText().toString()));

        setContentView(root);
    }

    private void connect(String rawAddress) {
        String candidate = rawAddress.trim();
        if (candidate.isEmpty()) {
            Toast.makeText(this, "Enter your computer's server address.", Toast.LENGTH_LONG).show();
            return;
        }
        if (!candidate.matches("^[a-zA-Z][a-zA-Z0-9+.-]*://.*$")) {
            candidate = "http://" + candidate;
        }
        try {
            URI uri = new URI(candidate);
            String scheme = uri.getScheme();
            if (uri.getHost() == null || uri.getRawUserInfo() != null ||
                    (!"http".equalsIgnoreCase(scheme) && !"https".equalsIgnoreCase(scheme))) {
                throw new URISyntaxException(candidate, "Enter a valid HTTP or HTTPS server URL.");
            }
            serverUrl = new URI(scheme.toLowerCase(), null, uri.getHost(), uri.getPort(),
                    uri.getRawPath() == null || uri.getRawPath().isEmpty() ? "/" : uri.getRawPath(),
                    null, null).toASCIIString();
        } catch (URISyntaxException exception) {
            Toast.makeText(this, "Enter a valid address, e.g. http://192.168.1.10:8080", Toast.LENGTH_LONG).show();
            return;
        }
        getPreferences(MODE_PRIVATE).edit().putString(SERVER_KEY, serverUrl).apply();
        showApp();
    }

    private void showApp() {
        root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(BACKGROUND);

        Button changeServer = new Button(this);
        changeServer.setText(R.string.edit_server);
        changeServer.setTextColor(Color.WHITE);
        changeServer.setBackgroundTintList(android.content.res.ColorStateList.valueOf(PANEL));
        root.addView(changeServer, matchWrap());
        changeServer.setOnClickListener(view -> {
            if (webView != null) {
                webView.stopLoading();
                webView.destroy();
                webView = null;
            }
            showServerScreen();
        });

        webView = new WebView(this);
        webView.setBackgroundColor(BACKGROUND);
        webView.getSettings().setJavaScriptEnabled(true);
        webView.getSettings().setDomStorageEnabled(true);
        webView.getSettings().setAllowFileAccess(false);
        webView.getSettings().setAllowContentAccess(true);
        webView.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri target = request.getUrl();
                Uri origin = Uri.parse(serverUrl);
                boolean sameServer = origin.getScheme().equalsIgnoreCase(target.getScheme())
                        && origin.getHost().equalsIgnoreCase(target.getHost())
                        && origin.getPort() == target.getPort();
                if (sameServer) return false;
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, target));
                } catch (android.content.ActivityNotFoundException ignored) {
                    Toast.makeText(MainActivity.this, "No app can open this link.", Toast.LENGTH_SHORT).show();
                }
                return true;
            }
        });
        webView.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> filePathCallback,
                                             FileChooserParams fileChooserParams) {
                if (pendingFileCallback != null) pendingFileCallback.onReceiveValue(null);
                pendingFileCallback = filePathCallback;
                Intent intent = fileChooserParams.createIntent();
                try {
                    startActivityForResult(intent, FILE_CHOOSER_REQUEST);
                    return true;
                } catch (android.content.ActivityNotFoundException exception) {
                    pendingFileCallback = null;
                    Toast.makeText(MainActivity.this, "No file picker is available.", Toast.LENGTH_SHORT).show();
                    return false;
                }
            }
        });
        root.addView(webView, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        setContentView(root);
        webView.loadUrl(serverUrl);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode != FILE_CHOOSER_REQUEST || pendingFileCallback == null) return;
        Uri[] results = resultCode == RESULT_OK && data != null && data.getData() != null
                ? new Uri[]{data.getData()} : null;
        pendingFileCallback.onReceiveValue(results);
        pendingFileCallback = null;
    }

    @Override
    public void onBackPressed() {
        if (webView != null && webView.canGoBack()) {
            webView.goBack();
        } else if (serverUrl.isEmpty()) {
            super.onBackPressed();
        } else {
            showServerScreen();
        }
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private LinearLayout.LayoutParams matchWrap() {
        return new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
    }
}
