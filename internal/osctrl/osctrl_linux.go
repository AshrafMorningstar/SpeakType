//go:build linux

package osctrl

import (
	"fmt"
	"os/exec"
	"strings"
)

func GetActiveWindowTitle() string {
	out, err := exec.Command("xdotool", "getactivewindow", "getwindowname").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func typeStreamNative(text string) error {
	return typeTextNative(text, false)
}

func typeTextNative(text string, fastPaste bool) error {
	if fastPaste && (strings.Contains(text, "\n") || len(text) > 64) {
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd := exec.Command("xclip", "-selection", "clipboard")
			cmd.Stdin = strings.NewReader(text)
			if err := cmd.Run(); err == nil {
				return exec.Command("xdotool", "key", "ctrl+v").Run()
			}
		}
	}
	if _, err := exec.LookPath("wtype"); err == nil {
		return exec.Command("wtype", text).Run()
	}
	return exec.Command("xdotool", "type", "--clearmodifiers", "--delay", "0", text).Run()
}

func sendShortcutNative(action string) error {
	keyMap := map[string]string{
		"enter":       "Return",
		"new_line":    "Return",
		"tab":         "Tab",
		"indent":      "Tab",
		"backspace":   "BackSpace",
		"delete_char": "BackSpace",
		"delete_word": "ctrl+BackSpace",
		"undo":        "ctrl+z",
		"redo":        "ctrl+y",
		"copy":        "ctrl+c",
		"paste":       "ctrl+v",
		"cut":         "ctrl+x",
		"select_all":  "ctrl+a",
		"save":        "ctrl+s",
		"find":        "ctrl+f",
		"comment":     "ctrl+slash",
	}
	k, ok := keyMap[action]
	if !ok {
		return fmt.Errorf("unsupported shortcut on Linux: %s", action)
	}
	return exec.Command("xdotool", "key", k).Run()
}

func openTargetNative(target string) error {
	return exec.Command("xdg-open", target).Start()
}

func runAssistantNative(action, query string) (string, error) {
	switch action {
	case "open_app":
		app := strings.ToLower(strings.TrimSpace(query))
		switch {
		case strings.Contains(app, "vs code") || strings.Contains(app, "vscode") || app == "code":
			return "Opened VS Code", exec.Command("code").Start()
		case strings.Contains(app, "terminal"):
			return "Opened Terminal", exec.Command("x-terminal-emulator").Start()
		case strings.Contains(app, "folder") || strings.Contains(app, "files"):
			return "Opened File Manager", exec.Command("xdg-open", ".").Start()
		default:
			return "Launched " + query, exec.Command(app).Start()
		}
	default:
		return "", fmt.Errorf("unsupported action on Linux: %s", action)
	}
}

func StartHotkeyListener(onToggle func()) {}
func FocusLastExternalWindow()         {}
func setAlwaysOnTopNative(bool)        {}
func IsPinnedOnTop() bool              { return false }
