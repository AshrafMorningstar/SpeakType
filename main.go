package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"speaktype/internal/codeengine"
	"speaktype/internal/osctrl"
	"speaktype/internal/speech"
)

const appVersion = "2.7.0"
const appCreated = "March 18, 2022"

//go:embed web/*
var webFS embed.FS

type sseEvent struct {
	Name string
	Data string
}

type sseHub struct {
	mu      sync.Mutex
	clients map[chan sseEvent]struct{}
}

func newSSEHub() *sseHub {
	return &sseHub{clients: make(map[chan sseEvent]struct{})}
}

func (h *sseHub) subscribe() chan sseEvent {
	ch := make(chan sseEvent, 32)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *sseHub) unsubscribe(ch chan sseEvent) {
	h.mu.Lock()
	delete(h.clients, ch)
	close(ch)
	h.mu.Unlock()
}

func (h *sseHub) broadcast(name, data string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- sseEvent{Name: name, Data: data}:
		default:
		}
	}
}

func main() {
	port := flag.Int("port", 48921, "Port for local SpeakType server")
	noBrowser := flag.Bool("no-browser", false, "Do not automatically open the floating bar")
	showVersion := flag.Bool("version", false, "Print SpeakType version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("SpeakType v%s (Created %s)\n", appVersion, appCreated)
		return
	}

	// Single-instance reuse: if SpeakType is already running on the requested port, open its window and exit.
	existingURL := fmt.Sprintf("http://127.0.0.1:%d", *port)
	if !*noBrowser && isSpeakTypeAlive(existingURL) {
		openFloatingApp(existingURL)
		return
	}

	hub := newSSEHub()
	nativeSpeech := speech.NewNativeListener()

	osctrl.StartHotkeyListener(func() {
		hub.broadcast("toggle_mic", "toggle")
	})

	mux := http.NewServeMux()
	subWeb, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("embedded web error: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(subWeb)))

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, osctrl.GetStatus())
	})

	mux.HandleFunc("/api/pin", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Pinned bool `json:"pinned"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		osctrl.SetAlwaysOnTop(req.Pinned)
		writeJSON(w, http.StatusOK, map[string]bool{"pinned": osctrl.IsPinnedOnTop()})
	})

	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		ch := hub.subscribe()
		defer hub.unsubscribe(ch)

		fmt.Fprintf(w, "event: ready\ndata: ok\n\n")
		flusher.Flush()

		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case ev := <-ch:
				b, _ := json.Marshal(ev.Data)
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Name, string(b))
				flusher.Flush()
			case <-ticker.C:
				fmt.Fprintf(w, ": ping\n\n")
				flusher.Flush()
			}
		}
	})

	// Ultra-fast live word streaming endpoint (0ms clipboard overhead).
	mux.HandleFunc("/api/stream-type", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := osctrl.TypeStreamChunk(req.Text); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "targetWindow": osctrl.GetActiveWindowTitle()})
	})

	mux.HandleFunc("/api/native-speech/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Lang string `json:"lang"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		err := nativeSpeech.Start(
			req.Lang,
			func(text string, isFinal bool) {
				if isFinal {
					hub.broadcast("native_final", text)
				} else {
					hub.broadcast("native_interim", text)
				}
			},
			func(errMsg string) {
				hub.broadcast("native_error", errMsg)
			},
		)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"running": true})
	})

	mux.HandleFunc("/api/native-speech/stop", func(w http.ResponseWriter, r *http.Request) {
		nativeSpeech.Stop()
		writeJSON(w, http.StatusOK, map[string]bool{"running": false})
	})

	mux.HandleFunc("/api/process", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			codeengine.ProcessRequest
			AutoType  bool `json:"autoType"`
			FastPaste bool `json:"fastPaste"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		res := codeengine.Process(payload.ProcessRequest)

		var execErr string
		var assistantMsg string

		switch res.Kind {
		case "shortcut":
			if payload.AutoType {
				if err := osctrl.ExecuteShortcut(res.Action); err != nil {
					execErr = err.Error()
				}
			}
		case "assistant":
			msg, err := osctrl.ExecuteAssistant(res.Action, res.Query)
			if err != nil {
				execErr = err.Error()
			} else {
				assistantMsg = msg
			}
		case "code", "text":
			if payload.AutoType && res.Output != "" {
				textToType := res.Output
				if res.Kind == "text" {
					textToType += " "
				}
				if err := osctrl.TypePayload(textToType, payload.FastPaste || res.Kind == "code"); err != nil {
					execErr = err.Error()
				}
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"result":           res,
			"typed":            payload.AutoType && execErr == "",
			"assistantMessage": assistantMsg,
			"error":            execErr,
			"targetWindow":     osctrl.GetActiveWindowTitle(),
		})
	})

	mux.HandleFunc("/api/type", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Text      string `json:"text"`
			FastPaste bool   `json:"fastPaste"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := osctrl.TypePayload(req.Text, req.FastPaste); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"targetWindow": osctrl.GetActiveWindowTitle(),
		})
	})

	mux.HandleFunc("/api/shortcut", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Action string `json:"action"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := osctrl.ExecuteShortcut(req.Action); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("listen error: %v", err)
		}
	}

	url := fmt.Sprintf("http://%s", ln.Addr().String())
	fmt.Printf("=================================================\n")
	fmt.Printf("  SpeakType v%s (Created %s)\n", appVersion, appCreated)
	fmt.Printf("  Floating Voice Bar: %s\n", url)
	fmt.Printf("  Global Hotkey (Windows): Ctrl+Alt+V\n")
	fmt.Printf("=================================================\n")

	if !*noBrowser {
		go func() {
			time.Sleep(200 * time.Millisecond)
			openFloatingApp(url)
		}()
	}

	srv := &http.Server{Handler: mux}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		nativeSpeech.Stop()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func isSpeakTypeAlive(baseURL string) bool {
	c := &http.Client{Timeout: 350 * time.Millisecond}
	resp, err := c.Get(baseURL + "/api/status")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func openFloatingApp(url string) {
	switch runtime.GOOS {
	case "windows":
		candidates := []string{
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		}
		for _, exe := range candidates {
			if _, err := os.Stat(exe); err == nil {
				// Launch sleek mini floating voice capsule pinned on top (reference Win+H style).
				_ = exec.Command(exe, "--app="+url, "--window-size=400,245", "--window-position=500,60").Start()
				return
			}
		}
		_ = exec.Command("cmd", "/c", "start", "", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}
