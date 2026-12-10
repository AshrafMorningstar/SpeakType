package com.speaktype.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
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
                    .setSmallIcon(android.R.drawable.ic_btn_speak_now)
                    .build();
            startForeground(101, n);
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
        if (recording) {
            recording = false;
            if (speechRecognizer != null) speechRecognizer.stopListening();
            setMicDrawable("#2410B981", "#10B981");
            statusLabel.setText("Ready • SpeakType");
            return;
        }
        recording = true;
        setMicDrawable("#EF4444", "#FCA5A5");
        statusLabel.setText("Listening...");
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
                recording = false;
                setMicDrawable("#2410B981", "#10B981");
                statusLabel.setText("Ready • SpeakType");
            }

            @Override
            public void onResults(Bundle results) {
                recording = false;
                ArrayList<String> matches = results.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (matches != null && !matches.isEmpty()) {
                    String text = matches.get(0);
                    statusLabel.setText(text);
                    ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
                    if (cm != null) {
                        cm.setPrimaryClip(ClipData.newPlainText("SpeakType", text));
                    }
                    Toast.makeText(FloatingMicService.this, "Copied: " + text, Toast.LENGTH_SHORT).show();
                }
                setMicDrawable("#2410B981", "#10B981");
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

        Intent i = new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH);
        i.putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM);
        i.putExtra(RecognizerIntent.EXTRA_LANGUAGE, "en-IN");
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
