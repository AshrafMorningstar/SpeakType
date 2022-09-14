//go:build windows

package osctrl

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procSendInput        = user32.NewProc("SendInput")
	procGetForeground    = user32.NewProc("GetForegroundWindow")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
	procIsWindow         = user32.NewProc("IsWindow")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
	procGetClassNameW    = user32.NewProc("GetClassNameW")
	procEnumWindows      = user32.NewProc("EnumWindows")
	procIsWindowVisible  = user32.NewProc("IsWindowVisible")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procGetClipboardData = user32.NewProc("GetClipboardData")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procGlobalFree       = kernel32.NewProc("GlobalFree")
	procLockWorkStation  = user32.NewProc("LockWorkStation")
)

const (
	inputKeyboard    = 1
	keyeventfKeyup   = 0x0002
	keyeventfUnicode = 0x0004
	cfUnicodeText    = 13
	gmemMoveable     = 0x0002
	wmHotkey         = 0x0312
	modAlt           = 0x0001
	modControl       = 0x0002
	swpNosize        = 0x0001
	swpNomove        = 0x0002
	swpNoactivate    = 0x0010
	vkBack           = 0x08
	vkTab            = 0x09
	vkReturn         = 0x0D
	vkShift          = 0x10
	vkControl        = 0x11
	vkEnd            = 0x23
	vkHome           = 0x24
	vkA              = 0x41
	vkC              = 0x43
	vkF              = 0x46
	vkS              = 0x53
	vkV              = 0x56
	vkX              = 0x58
	vkY              = 0x59
	vkZ              = 0x5A
	vkOem2           = 0xBF
	vkVolumeMute     = 0xAD
	vkVolumeDown     = 0xAE
	vkVolumeUp       = 0xAF
)

var (
	hwndTopmost   = ^uintptr(0) // (HWND)-1
	hwndNoTopmost = ^uintptr(1) // (HWND)-2
)

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// inputEvent matches Win32 tagINPUT (40 bytes on 64-bit, 28 bytes on 32-bit).
type inputEvent struct {
	inputType uint32
	ki        keybdInput
	pad       [8]byte
}

func inputSize() uintptr {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		return 28
	}
	return 40
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

const speakTypeWindowMarker = "speaktype voice bar"

var (
	typeMu           sync.Mutex
	lastExtMu        sync.Mutex
	lastExternalHwnd uintptr
	lastExternalName string
	pinnedOnTop      atomic.Bool
	topmostTarget    uintptr
	enumTopmostCb    = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		title := strings.ToLower(windowTitleOf(hwnd))
		if strings.Contains(title, speakTypeWindowMarker) {
			topmostTarget = hwnd
			return 0
		}
		return 1
	})
)

func init() {
	pinnedOnTop.Store(true)

	// Remember the last valid external application window and keep SpeakType pinned on top.
	go func() {
		for {
			hwnd, _, _ := procGetForeground.Call()
			if hwnd != 0 {
				title := windowTitleOf(hwnd)
				cls := windowClassOf(hwnd)
				if isValidTargetWindow(title, cls) {
					lastExtMu.Lock()
					lastExternalHwnd = hwnd
					lastExternalName = title
					lastExtMu.Unlock()
				}
			}
			if pinnedOnTop.Load() {
				applyTopmostToSpeakType(true)
			}
			time.Sleep(300 * time.Millisecond)
		}
	}()
}

func windowClassOf(hwnd uintptr) string {
	buf := make([]uint16, 128)
	ret, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:ret])
}

func isValidTargetWindow(title, className string) bool {
	if title == "" {
		return false
	}
	lowTitle := strings.ToLower(title)
	if strings.Contains(lowTitle, speakTypeWindowMarker) {
		return false
	}
	// Do not auto-type into Windows Desktop, Taskbar, or File Explorer folder views.
	switch className {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "CabinetWClass", "ExploreWClass":
		return false
	}
	return true
}

func windowTitleOf(hwnd uintptr) string {
	buf := make([]uint16, 256)
	ret, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:ret])
}

func applyTopmostToSpeakType(top bool) {
	topmostTarget = 0
	procEnumWindows.Call(enumTopmostCb, 0)
	if topmostTarget != 0 {
		zOrder := hwndNoTopmost
		if top {
			zOrder = hwndTopmost
		}
		procSetWindowPos.Call(topmostTarget, zOrder, 0, 0, 0, 0, swpNomove|swpNosize|swpNoactivate)
	}
}

func setAlwaysOnTopNative(pinned bool) {
	pinnedOnTop.Store(pinned)
	applyTopmostToSpeakType(pinned)
}

func IsPinnedOnTop() bool {
	return pinnedOnTop.Load()
}

// GetActiveWindowTitle returns the title of the target external window.
func GetActiveWindowTitle() string {
	hwnd, _, _ := procGetForeground.Call()
	if hwnd != 0 {
		title := windowTitleOf(hwnd)
		cls := windowClassOf(hwnd)
		if isValidTargetWindow(title, cls) {
			return title
		}
	}
	lastExtMu.Lock()
	defer lastExtMu.Unlock()
	return lastExternalName
}

// FocusLastExternalWindow restores focus to the last non-SpeakType window before typing.
func FocusLastExternalWindow() bool {
	hwnd, _, _ := procGetForeground.Call()
	if hwnd != 0 {
		title := windowTitleOf(hwnd)
		cls := windowClassOf(hwnd)
		if isValidTargetWindow(title, cls) {
			return true
		}
		if !strings.Contains(strings.ToLower(title), speakTypeWindowMarker) {
			// User focused Desktop/Taskbar/Explorer; don't redirect to a stale window.
			return false
		}
	}
	lastExtMu.Lock()
	target := lastExternalHwnd
	lastExtMu.Unlock()
	if target != 0 {
		valid, _, _ := procIsWindow.Call(target)
		if valid != 0 {
			procSetForeground.Call(target)
			time.Sleep(25 * time.Millisecond)
			return true
		}
	}
	return false
}

func typeStreamNative(text string) error {
	if !FocusLastExternalWindow() {
		return nil
	}
	typeMu.Lock()
	defer typeMu.Unlock()
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return sendUnicodeString(text)
}

func typeTextNative(text string, fastPaste bool) error {
	if !FocusLastExternalWindow() {
		return nil
	}
	typeMu.Lock()
	defer typeMu.Unlock()

	text = strings.ReplaceAll(text, "\r\n", "\n")

	// Fast clipboard paste for multi-line code or large blocks to preserve exact formatting.
	if fastPaste && (strings.Contains(text, "\n") || len(text) > 64) {
		if err := pasteTextViaClipboard(text); err == nil {
			return nil
		}
	}
	return sendUnicodeString(text)
}

func sendUnicodeString(text string) error {
	runes := utf16.Encode([]rune(text))
	if len(runes) == 0 {
		return nil
	}
	events := make([]inputEvent, 0, len(runes)*2)
	for _, r := range runes {
		if r == '\n' {
			events = append(events,
				inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: vkReturn}},
				inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: vkReturn, dwFlags: keyeventfKeyup}},
			)
			continue
		}
		if r == '\t' {
			events = append(events,
				inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: vkTab}},
				inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: vkTab, dwFlags: keyeventfKeyup}},
			)
			continue
		}
		events = append(events,
			inputEvent{inputType: inputKeyboard, ki: keybdInput{wScan: r, dwFlags: keyeventfUnicode}},
			inputEvent{inputType: inputKeyboard, ki: keybdInput{wScan: r, dwFlags: keyeventfUnicode | keyeventfKeyup}},
		)
	}
	return sendInputBatch(events)
}

func sendInputBatch(events []inputEvent) error {
	if len(events) == 0 {
		return nil
	}
	const chunk = 60
	sz := inputSize()
	for i := 0; i < len(events); i += chunk {
		end := i + chunk
		if end > len(events) {
			end = len(events)
		}
		slice := events[i:end]
		sent, _, err := procSendInput.Call(
			uintptr(len(slice)),
			uintptr(unsafe.Pointer(&slice[0])),
			sz,
		)
		if sent == 0 {
			return fmt.Errorf("SendInput failed: %v", err)
		}
		if end < len(events) {
			time.Sleep(2 * time.Millisecond)
		}
	}
	return nil
}

func sendKeyCombo(mods []uint16, vk uint16) error {
	events := make([]inputEvent, 0, len(mods)*2+2)
	for _, m := range mods {
		events = append(events, inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: m}})
	}
	events = append(events,
		inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: vk}},
		inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: vk, dwFlags: keyeventfKeyup}},
	)
	for i := len(mods) - 1; i >= 0; i-- {
		events = append(events, inputEvent{inputType: inputKeyboard, ki: keybdInput{wVk: mods[i], dwFlags: keyeventfKeyup}})
	}
	return sendInputBatch(events)
}

func pasteTextViaClipboard(text string) error {
	prev, hadPrev := getClipboardText()
	if err := setClipboardText(text); err != nil {
		return err
	}
	time.Sleep(6 * time.Millisecond)
	if err := sendKeyCombo([]uint16{vkControl}, vkV); err != nil {
		return err
	}
	if hadPrev {
		go func(old string) {
			time.Sleep(150 * time.Millisecond)
			typeMu.Lock()
			defer typeMu.Unlock()
			_ = setClipboardText(old)
		}(prev)
	}
	return nil
}

func getClipboardText() (string, bool) {
	ok, _, _ := procOpenClipboard.Call(0)
	if ok == 0 {
		return "", false
	}
	defer procCloseClipboard.Call()

	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", false
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", false
	}
	defer procGlobalUnlock.Call(h)

	const maxChars = 512 * 1024
	u16 := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), maxChars)
	n := 0
	for n < maxChars && u16[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(u16[:n]), true
}

func setClipboardText(text string) error {
	winText := strings.ReplaceAll(text, "\n", "\r\n")
	u16, err := syscall.UTF16FromString(winText)
	if err != nil {
		return err
	}
	byteLen := uintptr(len(u16) * 2)

	hMem, _, allocErr := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed: %v", allocErr)
	}
	ptr, _, lockErr := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed: %v", lockErr)
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u16))
	copy(dst, u16)
	procGlobalUnlock.Call(hMem)

	var opened uintptr
	for i := 0; i < 5; i++ {
		opened, _, _ = procOpenClipboard.Call(0)
		if opened != 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if opened == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("OpenClipboard failed")
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	res, _, setErr := procSetClipboardData.Call(cfUnicodeText, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed: %v", setErr)
	}
	return nil
}

func sendShortcutNative(action string) error {
	FocusLastExternalWindow()
	typeMu.Lock()
	defer typeMu.Unlock()

	switch action {
	case "enter", "new_line":
		return sendKeyCombo(nil, vkReturn)
	case "tab", "indent":
		return sendKeyCombo(nil, vkTab)
	case "backspace", "delete_char":
		return sendKeyCombo(nil, vkBack)
	case "delete_word":
		return sendKeyCombo([]uint16{vkControl}, vkBack)
	case "delete_line":
		if err := sendKeyCombo(nil, vkEnd); err != nil {
			return err
		}
		if err := sendKeyCombo([]uint16{vkShift}, vkHome); err != nil {
			return err
		}
		return sendKeyCombo(nil, vkBack)
	case "undo":
		return sendKeyCombo([]uint16{vkControl}, vkZ)
	case "redo":
		return sendKeyCombo([]uint16{vkControl}, vkY)
	case "copy":
		return sendKeyCombo([]uint16{vkControl}, vkC)
	case "paste":
		return sendKeyCombo([]uint16{vkControl}, vkV)
	case "cut":
		return sendKeyCombo([]uint16{vkControl}, vkX)
	case "select_all":
		return sendKeyCombo([]uint16{vkControl}, vkA)
	case "save":
		return sendKeyCombo([]uint16{vkControl}, vkS)
	case "find":
		return sendKeyCombo([]uint16{vkControl}, vkF)
	case "comment":
		return sendKeyCombo([]uint16{vkControl}, vkOem2)
	case "volume_up":
		return sendKeyCombo(nil, vkVolumeUp)
	case "volume_down":
		return sendKeyCombo(nil, vkVolumeDown)
	case "volume_mute":
		return sendKeyCombo(nil, vkVolumeMute)
	default:
		return fmt.Errorf("unknown shortcut: %s", action)
	}
}

func openTargetNative(target string) error {
	return exec.Command("cmd", "/c", "start", "", target).Start()
}

func runAssistantNative(action, query string) (string, error) {
	switch action {
	case "open_app":
		app := strings.ToLower(strings.TrimSpace(query))
		switch {
		case strings.Contains(app, "notepad"):
			return "Opened Notepad", exec.Command("notepad.exe").Start()
		case strings.Contains(app, "calc"):
			return "Opened Calculator", exec.Command("calc.exe").Start()
		case strings.Contains(app, "vs code") || strings.Contains(app, "vscode") || app == "code":
			return "Opened Visual Studio Code", exec.Command("cmd", "/c", "start", "", "code").Start()
		case strings.Contains(app, "terminal") || strings.Contains(app, "powershell"):
			return "Opened PowerShell", exec.Command("cmd", "/c", "start", "powershell.exe").Start()
		case strings.Contains(app, "cmd") || strings.Contains(app, "command"):
			return "Opened Command Prompt", exec.Command("cmd", "/c", "start", "cmd.exe").Start()
		case strings.Contains(app, "explorer") || strings.Contains(app, "folder") || strings.Contains(app, "files"):
			return "Opened File Explorer", exec.Command("explorer.exe").Start()
		case strings.Contains(app, "paint"):
			return "Opened Paint", exec.Command("mspaint.exe").Start()
		case strings.Contains(app, "task"):
			return "Opened Task Manager", exec.Command("cmd", "/c", "start", "", "taskmgr").Start()
		case strings.Contains(app, "setting"):
			return "Opened Windows Settings", exec.Command("cmd", "/c", "start", "", "ms-settings:").Start()
		case strings.Contains(app, "chrome") || strings.Contains(app, "browser"):
			return "Opened Browser", exec.Command("cmd", "/c", "start", "", "https://www.google.com").Start()
		default:
			clean := filepath.Base(app)
			if err := exec.Command("cmd", "/c", "start", "", clean).Start(); err != nil {
				return "", fmt.Errorf("could not open %q: %w", query, err)
			}
			return "Launched " + clean, nil
		}

	case "screenshot":
		return "Opened Snipping Tool", exec.Command("cmd", "/c", "start", "", "ms-screenclip:").Start()

	case "lock":
		procLockWorkStation.Call()
		return "Locked workstation", nil

	case "volume_up", "volume_down", "volume_mute":
		if err := sendShortcutNative(action); err != nil {
			return "", err
		}
		return "Adjusted system volume", nil

	default:
		return "", fmt.Errorf("unsupported assistant action: %s", action)
	}
}

// StartHotkeyListener registers Ctrl+Alt+V globally on Windows.
func StartHotkeyListener(onToggle func()) {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		const hotkeyID = 1
		r, _, _ := procRegisterHotKey.Call(0, hotkeyID, uintptr(modControl|modAlt), uintptr(vkV))
		if r == 0 {
			return
		}

		var msg winMsg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			if msg.message == wmHotkey && msg.wParam == hotkeyID && onToggle != nil {
				onToggle()
			}
		}
	}()
}
