//go:build darwin

package osctrl

import (
	"fmt"
	"os/exec"
	"strings"
)

func GetActiveWindowTitle() string {
	out, err := exec.Command("osascript", "-e", `tell application "System Events" to get name of first application process whose frontmost is true`).Output()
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
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return exec.Command("osascript", "-e", `tell application "System Events" to keystroke "v" using command down`).Run()
		}
	}
	escaped := strings.ReplaceAll(text, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return exec.Command("osascript", "-e", fmt.Sprintf(`tell application "System Events" to keystroke "%s"`, escaped)).Run()
}

func sendShortcutNative(action string) error {
	var script string
	switch action {
	case "enter", "new_line":
		script = `tell application "System Events" to key code 36`
	case "tab", "indent":
		script = `tell application "System Events" to key code 48`
	case "backspace", "delete_char":
		script = `tell application "System Events" to key code 51`
	case "delete_word":
		script = `tell application "System Events" to key code 51 using option down`
	case "undo":
		script = `tell application "System Events" to keystroke "z" using command down`
	case "redo":
		script = `tell application "System Events" to keystroke "z" using {command down, shift down}`
	case "copy":
		script = `tell application "System Events" to keystroke "c" using command down`
	case "paste":
		script = `tell application "System Events" to keystroke "v" using command down`
	case "cut":
		script = `tell application "System Events" to keystroke "x" using command down`
	case "select_all":
		script = `tell application "System Events" to keystroke "a" using command down`
	case "save":
		script = `tell application "System Events" to keystroke "s" using command down`
	case "find":
		script = `tell application "System Events" to keystroke "f" using command down`
	case "comment":
		script = `tell application "System Events" to keystroke "/" using command down`
	default:
		return fmt.Errorf("unsupported shortcut on macOS: %s", action)
	}
	return exec.Command("osascript", "-e", script).Run()
}

func openTargetNative(target string) error {
	return exec.Command("open", target).Start()
}

func runAssistantNative(action, query string) (string, error) {
	switch action {
	case "open_app":
		app := strings.ToLower(strings.TrimSpace(query))
		switch {
		case strings.Contains(app, "notepad") || strings.Contains(app, "text"):
			return "Opened TextEdit", exec.Command("open", "-a", "TextEdit").Start()
		case strings.Contains(app, "calc"):
			return "Opened Calculator", exec.Command("open", "-a", "Calculator").Start()
		case strings.Contains(app, "vs code") || strings.Contains(app, "vscode") || app == "code":
			return "Opened Visual Studio Code", exec.Command("open", "-a", "Visual Studio Code").Start()
		case strings.Contains(app, "terminal"):
			return "Opened Terminal", exec.Command("open", "-a", "Terminal").Start()
		case strings.Contains(app, "finder") || strings.Contains(app, "folder"):
			return "Opened Finder", exec.Command("open", ".").Start()
		default:
			return "Launched " + query, exec.Command("open", "-a", query).Start()
		}
	case "screenshot":
		return "Triggered screenshot", exec.Command("screencapture", "-i", "-c").Start()
	default:
		return "", fmt.Errorf("unsupported action on macOS: %s", action)
	}
}

func StartHotkeyListener(onToggle func()) {}
func FocusLastExternalWindow()         {}
func setAlwaysOnTopNative(bool)        {}
func IsPinnedOnTop() bool              { return false }
