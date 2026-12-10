//go:build windows

package speech

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
)

// NativeListener streams spoken phrases from Windows System.Speech offline dictation.
type NativeListener struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	running bool
}

func NewNativeListener() *NativeListener {
	return &NativeListener{}
}

func (n *NativeListener) IsRunning() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.running
}

var safeCultureRe = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})?$`)

func (n *NativeListener) Start(lang string, onText func(text string, isFinal bool), onError func(err string)) error {
	n.mu.Lock()
	if n.running {
		n.mu.Unlock()
		return nil
	}
	culture := "en-US"
	if safeCultureRe.MatchString(strings.TrimSpace(lang)) {
		culture = strings.TrimSpace(lang)
	}

	script := fmt.Sprintf(`
try {
    Add-Type -AssemblyName System.Speech
    $rec = $null
    try {
        $ci = [System.Globalization.CultureInfo]::GetCultureInfo("%s")
        $rec = New-Object System.Speech.Recognition.SpeechRecognitionEngine($ci)
    } catch {
        $rec = New-Object System.Speech.Recognition.SpeechRecognitionEngine
    }
    $rec.LoadGrammar((New-Object System.Speech.Recognition.DictationGrammar))
    $rec.SetInputToDefaultAudioDevice()
    $rec.InitialSilenceTimeout = [TimeSpan]::Zero
    $rec.BabbleTimeout = [TimeSpan]::Zero
    $rec.EndSilenceTimeout = [TimeSpan]::FromMilliseconds(280)
    Register-ObjectEvent -InputObject $rec -EventName SpeechHypothesized -Action {
        $t = $EventArgs.Result.Text
        if ($t) { [Console]::Out.WriteLine("INTERIM:" + $t); [Console]::Out.Flush() }
    } | Out-Null
    Register-ObjectEvent -InputObject $rec -EventName SpeechRecognized -Action {
        $t = $EventArgs.Result.Text
        if ($t) { [Console]::Out.WriteLine("FINAL:" + $t); [Console]::Out.Flush() }
    } | Out-Null
    $rec.RecognizeAsync([System.Speech.Recognition.RecognizeMode]::Multiple)
    [Console]::Out.WriteLine("READY:")
    [Console]::Out.Flush()
    while ($true) { Start-Sleep -Milliseconds 250 }
} catch {
    [Console]::Error.WriteLine($_.Exception.Message)
    [Console]::Error.Flush()
    exit 1
}
`, culture)

	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		n.mu.Unlock()
		return err
	}
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		n.mu.Unlock()
		return err
	}
	n.cmd = cmd
	n.running = true
	n.mu.Unlock()

	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "INTERIM:") {
				onText(strings.TrimPrefix(line, "INTERIM:"), false)
			} else if strings.HasPrefix(line, "FINAL:") {
				onText(strings.TrimPrefix(line, "FINAL:"), true)
			}
		}
		n.Stop()
	}()

	go func() {
		if stderr == nil {
			return
		}
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			txt := strings.TrimSpace(sc.Text())
			if txt != "" && onError != nil {
				onError(fmt.Sprintf("Windows Speech: %s", txt))
			}
		}
	}()

	return nil
}

func (n *NativeListener) Stop() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.cmd != nil && n.cmd.Process != nil {
		_ = n.cmd.Process.Kill()
	}
	n.cmd = nil
	n.running = false
}
