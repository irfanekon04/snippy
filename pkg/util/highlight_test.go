package util

import (
	"testing"
)

func TestHighlightCode(t *testing.T) {
	code := `func main() {
    fmt.Println("Hello, World!")
}`

	highlighted := HighlightCode(code, "go")
	if highlighted == "" {
		t.Error("expected highlighted output")
	}

	if len(highlighted) <= len(code) {
		t.Error("expected highlighted code to be longer due to HTML tags")
	}
}

func TestHighlightCode_UnknownLanguage(t *testing.T) {
	code := "plain text"
	highlighted := HighlightCode(code, "unknownlang")
	if highlighted == "" {
		t.Error("expected fallback highlighting")
	}
}

func TestEscapeHTML(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"<script>alert('xss')</script>", "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;"},
		{"a & b", "a &amp; b"},
		{"\"quoted\"", "&quot;quoted&quot;"},
		{"'single'", "&#39;single&#39;"},
		{"normal", "normal"},
	}

	for _, tt := range tests {
		result := escapeHTML(tt.input)
		if result != tt.expected {
			t.Errorf("escapeHTML(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGetSupportedLanguages(t *testing.T) {
	langs := GetSupportedLanguages()
	if len(langs) == 0 {
		t.Error("expected at least one language")
	}

	found := false
	for _, lang := range langs {
		if lang == "Go" || lang == "go" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected Go in supported languages")
	}
}
