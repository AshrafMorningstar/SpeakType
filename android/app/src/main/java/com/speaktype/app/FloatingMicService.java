package com.speaktype.app;

import android.Manifest;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.graphics.drawable.GradientDrawable;
import android.os.Build;
import android.os.Bundle;
import android.os.IBinder;
import android.speech.RecognitionListener;
import android.speech.RecognizerIntent;
import android.speech.SpeechRecognizer;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import androidx.annotation.Nullable;
import androidx.core.content.ContextCompat;

import org.json.JSONObject;

import java.util.ArrayList;

/**
 * System-wide floating mini capsule matching the SpeakType reference overlay.
 */
public class FloatingMicService extends Service {

    private static final String CHANNEL_ID = "speaktype_overlay";

    private WindowManager windowManager;
    private View overlayView;
    private SpeechRecognizer speechRecognizer;
    private TextView micBtn;
    private TextView statusLabel;
    private boolean recording = false;
    private String speechLang = "en-IN";
    private String mode = "dictate";
    private String codeLang = "auto";

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent != null) {
            String l = intent.getStringExtra("speechLang");
            String m = intent.getStringExtra("mode");
            String c = intent.getStringExtra("codeLang");
            if (l != null && !l.isEmpty()) speechLang = l;
            if (m != null && !m.isEmpty()) mode = m;
            if (c != null && !c.isEmpty()) codeLang = c;
            if (statusLabel != null && !recording) {
                statusLabel.setText("Ready • " + speechLang.toUpperCase());
            }
        }
        return START_STICKY;
    }

    @Override
    public void onCreate() {
        super.onCreate();
        startForegroundNotification();
        createOverlayCapsule();
    }

    private void startForegroundNotification() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel ch = new NotificationChannel(
                    CHANNEL_ID, "SpeakType Floating Voice", NotificationManager.IMPORTANCE_LOW);
            NotificationManager nm = getSystemService(NotificationManager.class);
            if (nm != null) nm.createNotificationChannel(ch);

            Notification n = new Notification.Builder(this, CHANNEL_ID)
                    .setContentTitle("SpeakType Floating Mic")
                    .setContentText("Tap the floating capsule to speak anywhere")
                    .setSmallIcon(R.drawable.speaktype_logo)
                    .build();
            try {
                startForeground(101, n);
            } catch (SecurityException ignored) {
                // Mic permission not yet granted; user will be prompted from MainActivity.
            }
        }
    }

    private void createOverlayCapsule() {
        windowManager = (WindowManager) getSystemService(WINDOW_SERVICE);
        int type = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;

        final WindowManager.LayoutParams params = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT,
                WindowManager.LayoutParams.WRAP_CONTENT,
                type,
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE,
                PixelFormat.TRANSLUCENT);
        params.gravity = Gravity.TOP | Gravity.CENTER_HORIZONTAL;
        params.y = 140;

        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setPadding(28, 18, 28, 20);
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(Color.parseColor("#E6141418"));
        bg.setCornerRadius(42f);
        bg.setStroke(2, Color.parseColor("#38FFFFFF"));
        card.setBackground(bg);

        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER);

        TextView openBtn = new TextView(this);
        openBtn.setText("⚙");
        openBtn.setTextSize(18);
        openBtn.setTextColor(Color.parseColor("#A1A1AA"));
        openBtn.setPadding(20, 10, 26, 10);
        openBtn.setOnClickListener(v -> {
            Intent i = new Intent(this, MainActivity.class);
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(i);
        });

        micBtn = new TextView(this);
        micBtn.setText("🎤");
        micBtn.setTextSize(22);
        micBtn.setTextColor(Color.parseColor("#10B981"));
        micBtn.setGravity(Gravity.CENTER);
        micBtn.setPadding(34, 18, 34, 18);
        setMicDrawable("#2410B981", "#10B981");
        micBtn.setOnClickListener(v -> toggleVoice());

        TextView closeBtn = new TextView(this);
        closeBtn.setText("✕");
        closeBtn.setTextSize(17);
        closeBtn.setTextColor(Color.parseColor("#A1A1AA"));
        closeBtn.setPadding(26, 10, 20, 10);
        closeBtn.setOnClickListener(v -> stopSelf());

        row.addView(openBtn);
        row.addView(micBtn);
        row.addView(closeBtn);

        statusLabel = new TextView(this);
        statusLabel.setText("Ready • SpeakType");
        statusLabel.setTextSize(11);
        statusLabel.setTextColor(Color.parseColor("#A1A1AA"));
        statusLabel.setGravity(Gravity.CENTER);
        statusLabel.setPadding(0, 10, 0, 0);

        card.addView(row);
        card.addView(statusLabel);

        card.setOnTouchListener(new View.OnTouchListener() {
            private int initX, initY;
            private float touchX, touchY;

            @Override
            public boolean onTouch(View v, MotionEvent event) {
                switch (event.getAction()) {
                    case MotionEvent.ACTION_DOWN:
                        initX = params.x;
                        initY = params.y;
                        touchX = event.getRawX();
                        touchY = event.getRawY();
                        return false;
                    case MotionEvent.ACTION_MOVE:
                        params.x = initX + (int) (event.getRawX() - touchX);
                        params.y = initY + (int) (event.getRawY() - touchY);
                        windowManager.updateViewLayout(overlayView, params);
                        return true;
                }
                return false;
            }
        });

        overlayView = card;
        windowManager.addView(overlayView, params);
    }

    private void setMicDrawable(String fillHex, String strokeHex) {
        GradientDrawable d = new GradientDrawable();
        d.setShape(GradientDrawable.OVAL);
        d.setColor(Color.parseColor(fillHex));
        d.setStroke(3, Color.parseColor(strokeHex));
        micBtn.setBackground(d);
    }

    private void toggleVoice() {
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.RECORD_AUDIO)
                != PackageManager.PERMISSION_GRANTED) {
            Toast.makeText(this, "Grant Microphone permission in SpeakType app first", Toast.LENGTH_SHORT).show();
            Intent openMain = new Intent(this, MainActivity.class);
            openMain.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(openMain);
            return;
        }
        if (recording) {
            recording = false;
            if (speechRecognizer != null) speechRecognizer.stopListening();
            setMicDrawable("#2410B981", "#10B981");
            statusLabel.setText("Ready • " + speechLang.toUpperCase());
            return;
        }
        recording = true;
        setMicDrawable("#EF4444", "#FCA5A5");
        statusLabel.setText("Listening (" + speechLang + ")...");
        if (speechRecognizer != null) speechRecognizer.destroy();
        speechRecognizer = SpeechRecognizer.createSpeechRecognizer(this);
        speechRecognizer.setRecognitionListener(new RecognitionListener() {
            @Override public void onReadyForSpeech(Bundle params) {}
            @Override public void onBeginningOfSpeech() {}
            @Override public void onRmsChanged(float rmsdB) {}
            @Override public void onBufferReceived(byte[] buffer) {}
            @Override public void onEndOfSpeech() {}

            @Override
            public void onError(int error) {
                if (recording) {
                    int delay = (error == SpeechRecognizer.ERROR_RECOGNIZER_BUSY) ? 350 : 120;
                    micBtn.postDelayed(() -> {
                        if (recording) startRecognizerIntent();
                    }, delay);
                } else {
                    setMicDrawable("#2410B981", "#10B981");
                    statusLabel.setText("Ready • " + speechLang.toUpperCase());
                }
            }

            @Override
            public void onResults(Bundle results) {
                ArrayList<String> matches = results.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (matches != null && !matches.isEmpty()) {
                    String spoken = matches.get(0);
                    JSONObject processed = CodeEngine.process(spoken, speechLang, mode, codeLang);
                    JSONObject inner = processed.optJSONObject("result");
                    String out = inner != null ? inner.optString("output", spoken) : spoken;
                    statusLabel.setText(spoken);
                    ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
                    if (cm != null) {
                        cm.setPrimaryClip(ClipData.newPlainText("SpeakType", out));
                    }
                    Toast.makeText(FloatingMicService.this, "Copied: " + spoken, Toast.LENGTH_SHORT).show();
                }
                if (recording) {
                    micBtn.postDelayed(() -> {
                        if (recording) startRecognizerIntent();
                    }, 80);
                } else {
                    setMicDrawable("#2410B981", "#10B981");
                }
            }

            @Override
            public void onPartialResults(Bundle partialResults) {
                ArrayList<String> matches = partialResults.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (matches != null && !matches.isEmpty()) {
                    statusLabel.setText(matches.get(0));
                }
            }

            @Override public void onEvent(int eventType, Bundle params) {}
        });

        startRecognizerIntent();
    }

    private void startRecognizerIntent() {
        if (!recording || speechRecognizer == null) return;
        Intent i = new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH);
        i.putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM);
        i.putExtra(RecognizerIntent.EXTRA_LANGUAGE, speechLang);
        i.putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true);
        speechRecognizer.startListening(i);
    }

    @Override
    public void onDestroy() {
        if (speechRecognizer != null) speechRecognizer.destroy();
        if (overlayView != null && windowManager != null) windowManager.removeView(overlayView);
        super.onDestroy();
    }

    @Nullable
    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }
}
