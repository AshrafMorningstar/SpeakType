package osctrl

import (
	"fmt"
	"net/url"
	"runtime"
	"strings"
	"time"
)

// SystemStatus describes the current OS capabilities and active target window.
type SystemStatus struct {
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	ActiveWindow string `json:"activeWindow"`
	Hotkey       string `json:"hotkey"`
	PinnedOnTop  bool   `json:"pinnedOnTop"`
	Time         string `json:"time"`
}

// GetStatus returns current OS metadata and the currently focused target window title.
func GetStatus() SystemStatus {
	return SystemStatus{
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		ActiveWindow: GetActiveWindowTitle(),
		Hotkey:       "Ctrl+Alt+V",
		PinnedOnTop:  IsPinnedOnTop(),
		Time:         time.Now().Format("03:04 PM, Mon Jan 2 2006"),
	}
}

// TypePayload types text into the currently active OS window.
// Single-line dictation uses instant keystroke injection; multi-line code uses clipboard paste
// so indentation and syntax characters are preserved cleanly.
func TypePayload(text string, fastPaste bool) error {
	if text == "" {
		return nil
	}
	return typeTextNative(text, fastPaste)
}

// TypeStreamChunk sends live dictated words directly via fast keystrokes without touching the clipboard.
func TypeStreamChunk(text string) error {
	if text == "" {
		return nil
	}
	return typeStreamNative(text)
}

// SetAlwaysOnTop pins or unpins the SpeakType window above all other windows.
func SetAlwaysOnTop(pinned bool) {
	setAlwaysOnTopNative(pinned)
}

// ExecuteShortcut performs an editor or OS keyboard shortcut.
func ExecuteShortcut(action string) error {
	return sendShortcutNative(strings.ToLower(strings.TrimSpace(action)))
}

// ExecuteAssistant executes a high-level voice assistant command (open apps, web search, media, etc.).
func ExecuteAssistant(action string, query string) (string, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	query = strings.TrimSpace(query)

	switch action {
	case "google_search":
		if query == "" {
			return "", fmt.Errorf("missing search query")
		}
		target := "https://www.google.com/search?q=" + url.QueryEscape(query)
		if err := openTargetNative(target); err != nil {
			return "", err
		}
		return "Searched Google for: " + query, nil

	case "youtube_search":
		if query == "" {
			return "", fmt.Errorf("missing YouTube query")
		}
		target := "https://www.youtube.com/results?search_query=" + url.QueryEscape(query)
		if err := openTargetNative(target); err != nil {
			return "", err
		}
		return "Searched YouTube for: " + query, nil

	case "open_url":
		if !strings.HasPrefix(query, "http://") && !strings.HasPrefix(query, "https://") {
			query = "https://" + query
		}
		if err := openTargetNative(query); err != nil {
			return "", err
		}
		return "Opened " + query, nil

	case "time":
		return "Current time is " + time.Now().Format("03:04 PM on Monday, January 2, 2006"), nil

	default:
		return runAssistantNative(action, query)
	}
}
