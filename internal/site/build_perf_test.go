package site

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leaanthony/mpress/internal/knowledge"
)

func TestKnowledgeRebuildInputs(t *testing.T) {
	root := t.TempDir()
	const config = "site:\n  title: Docs\n  languages: [en, fr]\n  baseURL: https://docs.test\nbuild:\n  contentDir: content\n"
	writeFixture(t, root, "mpress.yaml", config)
	writeFixture(t, root, "content/index.md", "# Welcome\n\nHello\n")
	writeFixture(t, root, "content/fr/index.md", "# Bienvenue\n\nBonjour\n")
	writeFixture(t, root, "content/draft.md", "---\ndraft: true\n---\n# Preview\n\nUnpublished\n")
	build := func(opts BuildOptions) *knowledge.Store {
		t.Helper()
		opts.Strict = true
		if _, err := Build(root, opts); err != nil {
			t.Fatal(err)
		}
		store, err := knowledge.Load(filepath.Join(root, "site"))
		if err != nil {
			t.Fatal(err)
		}
		return store
	}
	original := build(BuildOptions{})
	if len(original.Pages) != 2 {
		t.Fatal("expected two languages")
	}
	if err := os.RemoveAll(filepath.Join(root, "site")); err != nil {
		t.Fatal(err)
	}
	if again := build(BuildOptions{}); again.Manifest.Digest != original.Manifest.Digest {
		t.Fatal("warm build changed digest")
	}
	if got := build(BuildOptions{IncludeDrafts: true}); len(got.Pages) != 3 {
		t.Fatal("draft missing")
	}
	if got := build(BuildOptions{}); len(got.Pages) != 2 {
		t.Fatal("published draft from cache")
	}
	overrides := map[string]string{"fr/index.md": "# Test\n\nOverride\n"}
	if got := build(BuildOptions{SourceOverrides: overrides}); got.Pages[1].Title != "Test" {
		t.Fatal("missed override")
	}
	if got := build(BuildOptions{}); got.Manifest.Digest != original.Manifest.Digest {
		t.Fatal("cached editor override")
	}
	writeFixture(t, root, "content/fr/index.md", "# Salut\n\nMonde\n")
	if got := build(BuildOptions{}); got.Pages[1].Title != "Salut" {
		t.Fatal("stale translation")
	}
	writeFixture(t, root, "mpress.yaml", strings.Replace(config, "https://docs.test", "https://changed.test", 1))
	if got := build(BuildOptions{}); got.Manifest.BaseURL != "https://changed.test" {
		t.Fatal("stale base URL")
	}
	if err := os.Remove(filepath.Join(root, "content/fr/index.md")); err != nil {
		t.Fatal(err)
	}
	if got := build(BuildOptions{}); len(got.Pages) != 1 {
		t.Fatal("deleted translation still in index")
	}
}

func TestMinifiedAssetHashesInStaticAndRenderedHTML(t *testing.T) {
	root := benchProject(t, 2)
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, "site", path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	hashes := func() string {
		return fmt.Sprintf("mpress.css?v=%.6x mpress.js?v=%.6x", sha256.Sum256([]byte(read("assets/mpress.css"))), sha256.Sum256([]byte(read("assets/mpress.js"))))
	}
	if _, err := Build(root, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	old := hashes()
	writeFixture(t, root, "static/custom.HTML", old+" "+old)
	writeFixture(t, root, "content/index.md", "# Test\n\n"+old+"\n")
	for _, purge := range []bool{false, true} {
		if _, err := Build(root, BuildOptions{MinifyAssets: true, PurgeUnusedCSS: purge}); err != nil {
			t.Fatal(err)
		}
		final := hashes()
		if final == old || read("custom.HTML") != final+" "+final {
			t.Fatalf("static asset hashes were not updated, purge=%v", purge)
		}
		for _, name := range []string{"index.html", "404.html", "page-0000/index.html"} {
			page := read(name)
			for _, ref := range strings.Fields(final) {
				if !strings.Contains(page, ref) {
					t.Errorf("%s missing %s", name, ref)
				}
			}
			if strings.Contains(page, old) {
				t.Errorf("stale inline hash in %s", name)
			}
		}
	}
}
