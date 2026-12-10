# SpeakType ProGuard rules
-keepclassmembers class com.speaktype.app.MainActivity$AndroidBridge {
    @android.webkit.JavascriptInterface <methods>;
}
