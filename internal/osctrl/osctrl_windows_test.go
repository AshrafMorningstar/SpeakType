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
