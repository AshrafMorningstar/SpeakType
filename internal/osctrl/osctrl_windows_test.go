//go:build windows

package osctrl

import (
	"testing"
	"unsafe"
)

func TestInputStructSize(t *testing.T) {
	got := unsafe.Sizeof(inputEvent{})
	want := inputSize()
	if got != want {
		t.Fatalf("inputEvent size=%d, expected Win32 sizeof(INPUT)=%d", got, want)
	}
}

func TestGetStatus(t *testing.T) {
	st := GetStatus()
	if st.OS != "windows" {
		t.Fatalf("expected windows OS, got %q", st.OS)
	}
}

func TestIsValidTargetWindow(t *testing.T) {
	if isValidTargetWindow("SpeakType Voice Bar", "Chrome_WidgetWin_1") {
		t.Fatalf("expected SpeakType Voice Bar to be excluded")
	}
	if isValidTargetWindow("Program Manager", "Progman") {
		t.Fatalf("expected Desktop Progman to be excluded")
	}
	if isValidTargetWindow("SpeakType", "CabinetWClass") {
		t.Fatalf("expected File Explorer CabinetWClass to be excluded")
	}
	if !isValidTargetWindow("Untitled - Notepad", "Notepad") {
		t.Fatalf("expected Notepad to be a valid target window")
	}
}
