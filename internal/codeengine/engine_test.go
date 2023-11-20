package codeengine

import (
	"strings"
	"testing"
)

func TestCodeGenerationLanguages(t *testing.T) {
	cases := []struct {
		name     string
		req      ProcessRequest
		wantLang string
		contains string
	}{
		{
			name:     "HTML login form",
			req:      ProcessRequest{Transcript: "create a login form", Mode: "code", CodeLang: "html"},
			wantLang: "html",
			contains: `<form class="login-form"`,
		},
		{
			name:     "Compound portfolio website",
			req:      ProcessRequest{Transcript: "portfolio website with navbar hero and contact form", Mode: "code", CodeLang: "webapp"},
			wantLang: "webapp",
			contains: `<section id="contact"`,
		},
		{
			name:     "CSS flexbox center",
			req:      ProcessRequest{Transcript: "flexbox center", Mode: "code", CodeLang: "css"},
			wantLang: "css",
			contains: "justify-content: center;",
		},
		{
			name:     "Python email validation",
			req:      ProcessRequest{Transcript: "validate email", Mode: "code", CodeLang: "python"},
			wantLang: "python",
			contains: "def is_valid_email(email: str)",
		},
		{
			name:     "Python parametric function",
			req:      ProcessRequest{Transcript: "create a function calculate total with parameters price and tax", Mode: "code", CodeLang: "python"},
			wantLang: "python",
			contains: "def calculate_total(price, tax):",
		},
		{
			name:     "Go REST API",
			req:      ProcessRequest{Transcript: "rest api server", Mode: "code", CodeLang: "go"},
			wantLang: "go",
			contains: "http.ListenAndServe",
		},
		{
			name:     "Rust factorial",
			req:      ProcessRequest{Transcript: "factorial", Mode: "code", CodeLang: "rust"},
			wantLang: "rust",
			contains: "fn factorial(n: u64) -> u64",
		},
		{
			name:     "Java class",
			req:      ProcessRequest{Transcript: "class Student", Mode: "code", CodeLang: "java"},
			wantLang: "java",
			contains: "public class Student",
		},
		{
			name:     "C++ hello world",
			req:      ProcessRequest{Transcript: "hello world", Mode: "code", CodeLang: "cpp"},
			wantLang: "cpp",
			contains: "#include <iostream>",
		},
		{
			name:     "SQL create table",
			req:      ProcessRequest{Transcript: "create table orders", Mode: "code", CodeLang: "sql"},
			wantLang: "sql",
			contains: "CREATE TABLE IF NOT EXISTS orders",
		},
		{
			name:     "Hinglish login form normalized",
			req:      ProcessRequest{Transcript: "ek login form banao", Mode: "code", CodeLang: "auto"},
			wantLang: "html",
			contains: `<input id="password"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := Process(tc.req)
			if res.Kind != "code" {
				t.Fatalf("expected kind=code, got %q", res.Kind)
			}
			if res.DetectedCodeLang != tc.wantLang {
				t.Fatalf("expected lang=%q, got %q", tc.wantLang, res.DetectedCodeLang)
			}
			if !strings.Contains(res.Output, tc.contains) {
				t.Fatalf("expected output to contain %q, got:\n%s", tc.contains, res.Output)
			}
		})
	}
}

func TestDictationAndAssistant(t *testing.T) {
	d := Process(ProcessRequest{
		Transcript: "hello comma world question mark",
		Mode:       "dictate",
	})
	if d.Kind != "text" || d.Output != "Hello, world?" {
		t.Fatalf("unexpected dictation output: %+v", d)
	}

	a := Process(ProcessRequest{
		Transcript: "open notepad",
		Mode:       "assistant",
	})
	if a.Kind != "assistant" || a.Action != "open_app" || a.Query != "notepad" {
		t.Fatalf("unexpected assistant output: %+v", a)
	}

	s := Process(ProcessRequest{
		Transcript: "undo that",
		Mode:       "code",
	})
	if s.Kind != "shortcut" || s.Action != "undo" {
		t.Fatalf("unexpected shortcut output: %+v", s)
	}
}
