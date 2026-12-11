package com.speaktype.app;

import android.Manifest;
import android.annotation.SuppressLint;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.Settings;
import android.speech.RecognitionListener;
import android.speech.RecognizerIntent;
import android.speech.SpeechRecognizer;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Toast;

import androidx.annotation.NonNull;
import androidx.appcompat.app.AppCompatActivity;
import androidx.core.app.ActivityCompat;
import androidx.core.content.ContextCompat;

import org.json.JSONObject;

import java.util.ArrayList;

public class MainActivity extends AppCompatActivity {

    private static final int REQ_RECORD_AUDIO = 1001;

    private WebView webView;
    private SpeechRecognizer speechRecognizer;
    private boolean userStopped = true;
    private String activeLang = "en-IN";

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        webView.setBackgroundColor(Color.parseColor("#050507"));
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setAllowFileAccess(true);

        webView.setWebViewClient(new WebViewClient());
        webView.addJavascriptInterface(new AndroidBridge(), "SpeakTypeAndroid");
        webView.loadUrl("file:///android_asset/web/index.html");
        setContentView(webView);

        ensureAudioPermission();
    }

    private void ensureAudioPermission() {
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.RECORD_AUDIO)
                != PackageManager.PERMISSION_GRANTED) {
            ActivityCompat.requestPermissions(this,
                    new String[]{Manifest.permission.RECORD_AUDIO}, REQ_RECORD_AUDIO);
        }
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, @NonNull String[] permissions, @NonNull int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQ_RECORD_AUDIO && grantResults.length > 0
                && grantResults[0] == PackageManager.PERMISSION_GRANTED) {
            Toast.makeText(this, "Microphone ready", Toast.LENGTH_SHORT).show();
        }
    }

    private void startAndroidSpeech(final String lang) {
        runOnUiThread(() -> {
            if (ContextCompat.checkSelfPermission(this, Manifest.permission.RECORD_AUDIO)
                    != PackageManager.PERMISSION_GRANTED) {
                ensureAudioPermission();
                notifyWebState(false, "Allow microphone permission first");
                return;
            }
            if (!SpeechRecognizer.isRecognitionAvailable(this)) {
                notifyWebState(false, "Speech recognition service unavailable on this device");
                return;
            }
            activeLang = (lang == null || lang.isEmpty()) ? "en-IN" : lang;
            userStopped = false;
            launchRecognizerSession();
        });
    }

    private void launchRecognizerSession() {
        if (userStopped) return;
        if (speechRecognizer != null) {
            speechRecognizer.destroy();
        }
        speechRecognizer = SpeechRecognizer.createSpeechRecognizer(this);
        speechRecognizer.setRecognitionListener(new RecognitionListener() {
            @Override public void onReadyForSpeech(Bundle params) { notifyWebState(true, null); }
            @Override public void onBeginningOfSpeech() {}
            @Override public void onRmsChanged(float rmsdB) {}
            @Override public void onBufferReceived(byte[] buffer) {}
            @Override public void onEndOfSpeech() {}

            @Override
            public void onError(int error) {
                if (!userStopped) {
                    int delay = (error == SpeechRecognizer.ERROR_RECOGNIZER_BUSY) ? 350 : 120;
                    webView.postDelayed(() -> launchRecognizerSession(), delay);
                } else {
                    notifyWebState(false, null);
                }
            }

            @Override
            public void onResults(Bundle results) {
                ArrayList<String> matches = results.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (matches != null && !matches.isEmpty()) {
                    emitSpeech(matches.get(0), true);
                }
                if (!userStopped) {
                    webView.postDelayed(() -> launchRecognizerSession(), 80);
                }
            }

            @Override
            public void onPartialResults(Bundle partialResults) {
                ArrayList<String> matches = partialResults.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (matches != null && !matches.isEmpty()) {
                    emitSpeech(matches.get(0), false);
                }
            }

            @Override public void onEvent(int eventType, Bundle params) {}
        });

        Intent intent = new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH);
        intent.putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM);
        intent.putExtra(RecognizerIntent.EXTRA_LANGUAGE, activeLang);
        intent.putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true);
        speechRecognizer.startListening(intent);
    }

    private void stopAndroidSpeech() {
        runOnUiThread(() -> {
            userStopped = true;
            if (speechRecognizer != null) {
                speechRecognizer.stopListening();
            }
            notifyWebState(false, null);
        });
    }

    private void emitSpeech(String text, boolean isFinal) {
        String safe = JSONObject.quote(text);
        webView.post(() -> webView.evaluateJavascript(
                "window.onAndroidSpeechResult(" + safe + "," + isFinal + ");", null));
    }

    private void notifyWebState(boolean active, String msg) {
        String safeMsg = msg == null ? "null" : JSONObject.quote(msg);
        webView.post(() -> webView.evaluateJavascript(
                "window.onAndroidSpeechState(" + active + "," + safeMsg + ");", null));
    }

    private void copyToClipboard(String text) {
        ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm != null) {
            cm.setPrimaryClip(ClipData.newPlainText("SpeakType", text));
        }
    }

    public class AndroidBridge {
        @JavascriptInterface
        public void startListening(String lang) {
            startAndroidSpeech(lang);
        }

        @JavascriptInterface
        public void stopListening() {
            stopAndroidSpeech();
        }

        @JavascriptInterface
        public String processTranscript(String transcript, String speechLang, String mode, String codeLang, boolean autoType) {
            JSONObject res = CodeEngine.process(transcript, speechLang, mode, codeLang);
            if (autoType) {
                JSONObject inner = res.optJSONObject("result");
                if (inner != null) {
                    String out = inner.optString("output", "");
                    if (!out.isEmpty()) {
                        copyToClipboard(out);
                    }
                    String action = inner.optString("action", "");
                    String query = inner.optString("query", "");
                    if ("google_search".equals(action) && !query.isEmpty()) {
                        Intent i = new Intent(Intent.ACTION_VIEW,
                                Uri.parse("https://www.google.com/search?q=" + Uri.encode(query)));
                        i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                        startActivity(i);
                    }
                }
            }
            return res.toString();
        }

        @JavascriptInterface
        public void copyText(String text) {
            copyToClipboard(text);
        }

        @JavascriptInterface
        public void toggleFloatingBubble() {
            toggleFloatingBubbleConfig(activeLang, "dictate", "auto");
        }

        @JavascriptInterface
        public void toggleFloatingBubbleConfig(String lang, String mode, String codeLang) {
            runOnUiThread(() -> {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M && !Settings.canDrawOverlays(MainActivity.this)) {
                    Intent intent = new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
                            Uri.parse("package:" + getPackageName()));
                    startActivity(intent);
                    Toast.makeText(MainActivity.this, "Enable Display Over Other Apps for floating mic", Toast.LENGTH_LONG).show();
                    return;
                }
                Intent svc = new Intent(MainActivity.this, FloatingMicService.class);
                svc.putExtra("speechLang", lang);
                svc.putExtra("mode", mode);
                svc.putExtra("codeLang", codeLang);
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                    startForegroundService(svc);
                } else {
                    startService(svc);
                }
                Toast.makeText(MainActivity.this, "Floating SpeakType capsule active", Toast.LENGTH_SHORT).show();
            });
        }
    }

    @Override
    protected void onDestroy() {
        userStopped = true;
        if (speechRecognizer != null) {
            speechRecognizer.destroy();
        }
        super.onDestroy();
    }
}
