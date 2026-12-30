package check

import (
	"net/url"
	"testing"
)

func TestRenderedLinksFollowAliasHosts(t *testing.T) {
	base, err := url.Parse("https://docs.example/")
	if err != nil {
		t.Fatal(err)
	}
	index := newSiteIndex(t.TempDir())
	index.addFile("guide/index.html")
	index.ids["guide/index.html"] = map[string]struct{}{"present": {}}
	links := renderedLinks{base: base, hosts: []string{"old.example"}, index: &index}
	for href, want := range map[string]string{
		"https://old.example/guide/#present": "",
		"https://old.example/guide/#absent":  "missing anchor",
		"https://old.example/gone/":          "missing link",
		"https://elsewhere.example/gone/":    "",
		"data:image/png;base64,AAAA":         "",
		"/guide/":                            "",
		"/gone/":                             "missing link",
	} {
		// Twice, so the remembered answer is checked as well.
		for range 2 {
			if got := links.problem(base, href); got != want {
				t.Errorf("%s: got %q, want %q", href, got, want)
			}
		}
	}
}

func TestParseRenderedPageReadsEverythingInOnePass(t *testing.T) {
	page := parseRenderedPage([]byte(`<html lang="en"><link rel="canonical" href="https://docs.example/">` +
		`<meta name="mpress:source" content="content/index.md"><a href="/a/" id="top">a</a><img src="b.png">` +
		`<pre><code>` + "```go" + `</code></pre><p>&#96;&#96;&#96;go</p><code class="language-d2">x</code>`))
	if page.language != "en" || page.canonical != "https://docs.example/" || page.source != "content/index.md" || !page.d2 || !page.fence {
		t.Fatalf("unexpected page: %+v", page)
	}
	if _, ok := page.IDs["top"]; !ok || len(page.Refs) != 3 {
		t.Fatalf("unexpected references: %v %v", page.Refs, page.IDs)
	}
}
