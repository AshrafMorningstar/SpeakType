package codeengine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 8 * time.Second}

func translateToEnglish(text, speechLang string, req ProcessRequest) (string, error) {
	if req.AIProvider != "" && (req.AIKey != "" || strings.EqualFold(req.AIProvider, "ollama")) {
		sys := "Translate the user's spoken request from " + speechLang + " into clear, concise English. Return ONLY the English translation, nothing else."
		if out, err := callAI(sys, text, req); err == nil && strings.TrimSpace(out) != "" {
			return strings.TrimSpace(out), nil
		}
	}

	baseLang := strings.Split(strings.ToLower(speechLang), "-")[0]
	if baseLang == "" || baseLang == "en" {
		return text, nil
	}
	endpoint := fmt.Sprintf(
		"https://api.mymemory.translated.net/get?q=%s&langpair=%s|en",
		url.QueryEscape(text),
		url.QueryEscape(baseLang),
	)
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Get(endpoint)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var parsed struct {
		ResponseData struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	t := strings.TrimSpace(parsed.ResponseData.TranslatedText)
	if t == "" {
		return "", fmt.Errorf("empty translation")
	}
	return t, nil
}

func generateWithAI(objective, codeLang string, req ProcessRequest) (string, error) {
	langInstruction := codeLang
	if codeLang == "webapp" {
		langInstruction = "a complete single-file HTML5 + CSS + JavaScript web page"
	} else if codeLang == "" || codeLang == "auto" {
		langInstruction = "the most appropriate programming language"
	}

	systemPrompt := fmt.Sprintf(
		"You are SpeakType's code compiler. "+
			"The user speaks a brief main objective (possibly in any language or accented English). "+
			"Generate COMPLETE, production-ready, syntactically valid %s code including all required imports, boilerplate, types, structure, error handling, and closing syntax. "+
			"Return ONLY raw code with NO markdown fences (no ```), NO explanations, and NO commentary outside brief code comments.",
		langInstruction,
	)
	raw, err := callAI(systemPrompt, objective, req)
	if err != nil {
		return "", err
	}
	return stripMarkdownFences(raw), nil
}

func callAI(systemPrompt, userPrompt string, req ProcessRequest) (string, error) {
	provider := strings.ToLower(strings.TrimSpace(req.AIProvider))
	switch provider {
	case "gemini":
		model := req.AIModel
		if model == "" {
			model = "gemini-2.5-flash"
		}
		endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", url.PathEscape(model), url.QueryEscape(req.AIKey))
		payload := map[string]any{
			"systemInstruction": map[string]any{
				"parts": []map[string]string{{"text": systemPrompt}},
			},
			"contents": []map[string]any{
				{"role": "user", "parts": []map[string]string{{"text": userPrompt}}},
			},
			"generationConfig": map[string]any{
				"temperature": 0.2,
			},
		}
		body, err := postJSON(endpoint, payload, nil)
		if err != nil {
			return "", err
		}
		var out struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(body, &out); err != nil {
			return "", err
		}
		if len(out.Candidates) > 0 && len(out.Candidates[0].Content.Parts) > 0 {
			return out.Candidates[0].Content.Parts[0].Text, nil
		}
		return "", fmt.Errorf("no candidate returned")

	case "openai", "groq":
		endpoint := req.AIEndpoint
		model := req.AIModel
		if provider == "groq" {
			if endpoint == "" {
				endpoint = "https://api.groq.com/openai/v1/chat/completions"
			}
			if model == "" {
				model = "llama-3.3-70b-versatile"
			}
		} else {
			if endpoint == "" {
				endpoint = "https://api.openai.com/v1/chat/completions"
			}
			if model == "" {
				model = "gpt-4o-mini"
			}
		}
		payload := map[string]any{
			"model":       model,
			"temperature": 0.2,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
		}
		headers := map[string]string{"Authorization": "Bearer " + req.AIKey}
		body, err := postJSON(endpoint, payload, headers)
		if err != nil {
			return "", err
		}
		var out struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(body, &out); err != nil {
			return "", err
		}
		if len(out.Choices) > 0 {
			return out.Choices[0].Message.Content, nil
		}
		return "", fmt.Errorf("no choices returned")

	case "ollama":
		endpoint := req.AIEndpoint
		if endpoint == "" {
			endpoint = "http://127.0.0.1:11434/api/chat"
		}
		model := req.AIModel
		if model == "" {
			model = "qwen2.5-coder:7b"
		}
		payload := map[string]any{
			"model":  model,
			"stream": false,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
		}
		body, err := postJSON(endpoint, payload, nil)
		if err != nil {
			return "", err
		}
		var out struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		if err := json.Unmarshal(body, &out); err != nil {
			return "", err
		}
		return out.Message.Content, nil

	default:
		return "", fmt.Errorf("unknown provider: %s", req.AIProvider)
	}
}

func postJSON(endpoint string, payload any, headers map[string]string) ([]byte, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

var fenceRe = regexp.MustCompile("(?s)^```[a-zA-Z0-9_-]*\\s*\\n?(.*?)\\n?```\\s*$")

func stripMarkdownFences(s string) string {
	trimmed := strings.TrimSpace(s)
	if m := fenceRe.FindStringSubmatch(trimmed); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return trimmed
}
