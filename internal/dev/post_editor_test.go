package dev

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// The post editor shows HTML from the renderer of the site, but the styles of the site do not
// reach it. Without rules of its own, the copy button leaves its code block and covers the
// toolbar, and it shows both of its icons and its hidden label.
func TestPostEditorKeepsTheCopyButtonInsideItsCodeBlock(t *testing.T) {
	server, err := NewServer(authoringFixture(t), Options{Host: "127.0.0.1", Authoring: true})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server.Handler())
	defer httpServer.Close()
	response := requestJSON(t, http.MethodPost, httpServer.URL+"/__mpress/api/markdown-preview", map[string]string{"markdown": "```go\nfunc main() {}\n```"}, "")
	defer response.Body.Close()
	var preview struct {
		HTML string `json:"html"`
	}
	if err := json.NewDecoder(response.Body).Decode(&preview); err != nil {
		t.Fatal(err)
	}

	for _, want := range []struct{ html, selector, declaration string }{
		{`mpress-codeframe-header`, ".markdown-preview .mpress-codeframe-header > .mpress-copy", "position: static"},
		{`sr-only`, ".sr-only", "width: 1px!important"},
		{`lucide-check`, ".markdown-preview .mpress-copy .lucide-check", "display: none"},
		{`lucide-copy`, ".markdown-preview .mpress-copy.is-copied .lucide-copy", "display: none"},
		{`lucide-check`, ".markdown-preview .mpress-copy.is-copied .lucide-check", "display: block"},
	} {
		if !strings.Contains(preview.HTML, want.html) {
			t.Errorf("the HTML of a code block has no %q: %s", want.html, preview.HTML)
		}
		if !hasDevelopmentStyle(want.selector, want.declaration) {
			t.Errorf("development mode has no rule %s { %s }", want.selector, want.declaration)
		}
	}

	_, handler, _ := strings.Cut(devbarJS, "const copyRenderedCode = ")
	handler, _, _ = strings.Cut(handler, "const renderRichTextEditor = ")
	if !strings.Contains(handler, "classList.add('is-copied')") || strings.Contains(handler, "button.textContent") {
		t.Error("the post editor replaces the icons of the copy button with text after a click")
	}
}

// hasDevelopmentStyle reports whether a rule in devbar.css gives the selector this declaration.
func hasDevelopmentStyle(selector, declaration string) bool {
	for _, rule := range styleRule.FindAllStringSubmatch(devbarCSS, -1) {
		selectors := strings.Split(rule[1], ",")
		for index := range selectors {
			selectors[index] = strings.TrimSpace(selectors[index])
		}
		if slices.Contains(selectors, selector) && strings.Contains(rule[2], declaration+";") {
			return true
		}
	}
	return false
}
