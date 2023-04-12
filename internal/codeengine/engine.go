package codeengine

import (
	"regexp"
	"strings"
)

// ProcessRequest represents an incoming voice transcript and user preferences.
type ProcessRequest struct {
	Transcript    string `json:"transcript"`
	SpeechLang    string `json:"speechLang"`    // e.g. en-IN, en-US, en-PK, ur-PK, hi-IN
	Mode          string `json:"mode"`          // "code", "dictate", "assistant"
	CodeLang      string `json:"codeLang"`      // "auto", "html", "css", "javascript", "typescript", "python", "go", "rust", "java", "cpp", "sql", "shell", "webapp"
	AIProvider    string `json:"aiProvider"`    // "", "gemini", "openai", "groq", "ollama"
	AIKey         string `json:"aiKey"`
	AIModel       string `json:"aiModel"`
	AIEndpoint    string `json:"aiEndpoint"`
	AutoTranslate bool   `json:"autoTranslate"`
	IsStreamTail  bool   `json:"isStreamTail"`
}

// ProcessResult holds the transformed text/code or assistant action.
type ProcessResult struct {
	Output           string `json:"output"`
	DetectedCodeLang string `json:"detectedCodeLang,omitempty"`
	TranslatedFrom   string `json:"translatedFrom,omitempty"`
	NormalizedPrompt string `json:"normalizedPrompt,omitempty"`
	Kind             string `json:"kind"` // "code", "text", "shortcut", "assistant"
	Action           string `json:"action,omitempty"`
	Query            string `json:"query,omitempty"`
	Source           string `json:"source"`
}

// Process transforms raw spoken transcript into executable code, clean dictated text, or an OS command.
func Process(req ProcessRequest) ProcessResult {
	raw := strings.TrimSpace(req.Transcript)
	if raw == "" {
		return ProcessResult{Kind: "text", Output: "", Source: "builtin-engine"}
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "code"
	}

	if cmd, ok := detectVoiceCommand(raw); ok {
		return cmd
	}

	englishText := raw
	translatedFrom := ""

	if req.AutoTranslate && !isEnglishCode(req.SpeechLang) {
		if translated, err := translateToEnglish(raw, req.SpeechLang, req); err == nil && translated != "" {
			englishText = translated
			translatedFrom = req.SpeechLang
		}
	}

	normalized := normalizeHinglishAndAccents(englishText)

	if mode == "dictate" {
		formatted := formatDictation(normalized, !req.IsStreamTail)
		return ProcessResult{
			Output:           formatted,
			TranslatedFrom:   translatedFrom,
			NormalizedPrompt: normalized,
			Kind:             "text",
			Source:           "dictation",
		}
	}

	if mode == "assistant" {
		if cmd, ok := detectAssistantIntent(normalized); ok {
			return cmd
		}
		return ProcessResult{
			Kind:             "assistant",
			Action:           "google_search",
			Query:            normalized,
			Output:           "Searching Google for: " + normalized,
			NormalizedPrompt: normalized,
			Source:           "assistant",
		}
	}

	lang := resolveCodeLang(req.CodeLang, normalized)

	if req.AIProvider != "" && (req.AIKey != "" || strings.EqualFold(req.AIProvider, "ollama")) {
		if aiCode, err := generateWithAI(normalized, lang, req); err == nil && strings.TrimSpace(aiCode) != "" {
			return ProcessResult{
				Output:           aiCode,
				DetectedCodeLang: lang,
				TranslatedFrom:   translatedFrom,
				NormalizedPrompt: normalized,
				Kind:             "code",
				Source:           "cloud-" + strings.ToLower(req.AIProvider),
			}
		}
	}

	code := generateOfflineCode(normalized, lang)
	return ProcessResult{
		Output:           code,
		DetectedCodeLang: lang,
		TranslatedFrom:   translatedFrom,
		NormalizedPrompt: normalized,
		Kind:             "code",
		Source:           "builtin-engine",
	}
}

func isEnglishCode(lang string) bool {
	l := strings.ToLower(strings.TrimSpace(lang))
	return l == "" || strings.HasPrefix(l, "en")
}

func normalizeHinglishAndAccents(input string) string {
	s := strings.TrimSpace(input)
	low := strings.ToLower(s)

	replacements := [][2]string{
		{"html five", "html5"},
		{"see ss", "css"},
		{"c s s", "css"},
		{"java script", "javascript"},
		{"type script", "typescript"},
		{"pie thon", "python"},
		{"c plus plus", "cpp"},
		{"c sharp", "csharp"},
		{"sequel", "sql"},
		{"s q l", "sql"},
		{"nav bar", "navbar"},
		{"never bar", "navbar"},
		{"login page", "login form"},
		{"log in form", "login form"},
		{"sign up", "signup"},
		{"for luke", "for loop"},
		{"four loop", "for loop"},
		{"while luke", "while loop"},
		{"if condition", "if else"},
		{"try catch block", "try catch"},
		{"flex box", "flexbox"},
		{"api server", "rest api"},
		{"web page", "html page"},
		{"note pad", "notepad"},
		{"v s code", "vscode"},
		{"vs code", "vscode"},
		{"you tube", "youtube"},
		{"write a code for", "create"},
		{"write code for", "create"},
		{"make a code for", "create"},
		{"banao", "create"},
		{"bana do", "create"},
		{"banaye", "create"},
		{"likho", "write"},
		{"likh do", "write"},
		{"karo", "do"},
		{"ek naya", "a new"},
		{"ek ", "a "},
		{"naya ", "new "},
		{"aur ", "and "},
		{"ke saath", "with"},
		{"ke liye", "for"},
		{"mein ", "in "},
		{"dikhao", "print"},
		{"chalao", "run"},
		{"jodo", "add"},
		{"ghatao", "subtract"},
	}

	for _, pair := range replacements {
		if strings.Contains(low, pair[0]) {
			re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(pair[0]) + `\b`)
			s = re.ReplaceAllString(s, pair[1])
			low = strings.ToLower(s)
		}
	}

	spaceRe := regexp.MustCompile(`\s+`)
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// formatDictation turns spoken punctuation and formatting phrases into natural text.
func formatDictation(text string, capitalizeStart bool) string {
	s := text
	punctRules := [][2]string{
		{`(?i)\bnew paragraph\b`, "\n\n"},
		{`(?i)\bnew line\b`, "\n"},
		{`(?i)\bnext line\b`, "\n"},
		{`(?i)\bfull stop\b`, "."},
		{`(?i)\bperiod\b`, "."},
		{`(?i)\bcomma\b`, ","},
		{`(?i)\bquestion mark\b`, "?"},
		{`(?i)\bexclamation mark\b`, "!"},
		{`(?i)\bexclamation point\b`, "!"},
		{`(?i)\bcolon\b`, ":"},
		{`(?i)\bsemicolon\b`, ";"},
		{`(?i)\bopen quote\b`, `"`},
		{`(?i)\bclose quote\b`, `"`},
		{`(?i)\bopen parenthesis\b`, "("},
		{`(?i)\bclose parenthesis\b`, ")"},
		{`(?i)\bhyphen\b`, "-"},
		{`(?i)\bdash\b`, "—"},
		{`(?i)\bat sign\b`, "@"},
	}
	for _, r := range punctRules {
		re := regexp.MustCompile(r[0])
		s = re.ReplaceAllString(s, r[1])
	}
	s = regexp.MustCompile(`\s+([.,?!:;)])`).ReplaceAllString(s, "$1")
	s = regexp.MustCompile(`\(\s+`).ReplaceAllString(s, "(")
	if capitalizeStart && len(s) > 0 {
		s = strings.ToUpper(s[:1]) + s[1:]
	}
	return strings.TrimSpace(s)
}

func detectVoiceCommand(raw string) (ProcessResult, bool) {
	low := strings.ToLower(strings.TrimSpace(raw))
	low = strings.TrimRight(low, ".!?")

	shortcutMap := map[string]string{
		"press enter":       "enter",
		"hit enter":         "enter",
		"press tab":         "tab",
		"indent line":       "tab",
		"backspace":         "backspace",
		"delete last word":  "delete_word",
		"delete word":       "delete_word",
		"delete line":       "delete_line",
		"delete last line":  "delete_line",
		"undo that":         "undo",
		"undo":              "undo",
		"redo that":         "redo",
		"redo":              "redo",
		"select all":        "select_all",
		"copy that":         "copy",
		"copy all":          "copy",
		"paste that":        "paste",
		"cut that":          "cut",
		"save file":         "save",
		"save this":         "save",
		"toggle comment":    "comment",
		"comment this line": "comment",
		"volume up":         "volume_up",
		"increase volume":   "volume_up",
		"volume down":       "volume_down",
		"decrease volume":   "volume_down",
		"mute volume":       "volume_mute",
		"mute sound":        "volume_mute",
	}

	if act, ok := shortcutMap[low]; ok {
		return ProcessResult{
			Kind:   "shortcut",
			Action: act,
			Output: "Executed shortcut: " + act,
			Source: "assistant",
		}, true
	}

	return detectAssistantIntent(low)
}

func detectAssistantIntent(low string) (ProcessResult, bool) {
	low = strings.ToLower(strings.TrimSpace(low))
	low = strings.TrimRight(low, ".!?")
	for _, polite := range []string{"please ", "can you ", "could you ", "hey speaktype ", "hey "} {
		low = strings.TrimPrefix(low, polite)
	}
	low = strings.TrimSpace(low)

	if strings.HasPrefix(low, "open ") {
		target := strings.TrimSpace(strings.TrimPrefix(low, "open "))
		if target != "" {
			return ProcessResult{
				Kind:   "assistant",
				Action: "open_app",
				Query:  target,
				Output: "Opening " + target,
				Source: "assistant",
			}, true
		}
	}
	if strings.HasPrefix(low, "launch ") {
		target := strings.TrimSpace(strings.TrimPrefix(low, "launch "))
		if target != "" {
			return ProcessResult{
				Kind:   "assistant",
				Action: "open_app",
				Query:  target,
				Output: "Launching " + target,
				Source: "assistant",
			}, true
		}
	}
	if strings.HasPrefix(low, "search google for ") {
		q := strings.TrimSpace(strings.TrimPrefix(low, "search google for "))
		return ProcessResult{Kind: "assistant", Action: "google_search", Query: q, Output: "Searching Google for " + q, Source: "assistant"}, true
	}
	if strings.HasPrefix(low, "google ") {
		q := strings.TrimSpace(strings.TrimPrefix(low, "google "))
		return ProcessResult{Kind: "assistant", Action: "google_search", Query: q, Output: "Searching Google for " + q, Source: "assistant"}, true
	}
	if strings.HasPrefix(low, "search youtube for ") || strings.HasPrefix(low, "play on youtube ") {
		q := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(low, "search youtube for "), "play on youtube "))
		return ProcessResult{Kind: "assistant", Action: "youtube_search", Query: q, Output: "Searching YouTube for " + q, Source: "assistant"}, true
	}
	if low == "take screenshot" || low == "screenshot" {
		return ProcessResult{Kind: "assistant", Action: "screenshot", Output: "Opening screenshot tool", Source: "assistant"}, true
	}
	if low == "lock screen" || low == "lock computer" || low == "lock pc" {
		return ProcessResult{Kind: "assistant", Action: "lock", Output: "Locking screen", Source: "assistant"}, true
	}
	if low == "what time is it" || low == "tell me the time" || low == "current time" {
		return ProcessResult{Kind: "assistant", Action: "time", Output: "Checking time", Source: "assistant"}, true
	}
	return ProcessResult{}, false
}
