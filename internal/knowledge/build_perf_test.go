package knowledge

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/leaanthony/mpress/internal/config"
	"github.com/leaanthony/mpress/internal/content"
	"github.com/leaanthony/mpress/internal/projectfs"
)

func TestIndexOrderAndCountsAcrossWorkers(t *testing.T) {
	chunks := make([]Chunk, 1555)
	for i := range chunks {
		chunks[i] = Chunk{Text: "install install 下载安装 autostart", Title: "Install", PageTitle: "Install docs", HeadingPath: []string{"Install"}, Route: "/quick-install/", Tags: []string{"install"}}
		if i%7 == 1 {
			chunks[i].PageTitle = ""
			chunks[i].Route = ""
		}
	}
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	serial := makeCompactIndex(chunks)
	runtime.GOMAXPROCS(4)
	got := makeCompactIndex(chunks)
	if !reflect.DeepEqual(got, serial) {
		t.Fatal("worker count changed term or posting order")
	}
	for i, term := range got.Terms {
		if i > 0 && term.Term <= got.Terms[i-1].Term {
			t.Fatal("unordered terms")
		}
		if term.Term == "install" {
			if len(term.Postings) != len(chunks) {
				t.Fatal("missing posting")
			}
			for j, p := range term.Postings {
				want := compactPosting{Chunk: j, Text: 2, Page: 1, Title: 2, Route: 1, Tags: 1}
				if j%7 == 1 {
					want.Page, want.Route = 0, 0
				}
				if p != want {
					t.Fatalf("posting %d = %+v, want %+v", j, p, want)
				}
			}
			return
		}
	}
	t.Fatal("missing install term")
}

func TestCachedBundleCorruptionAndGzip(t *testing.T) {
	root := t.TempDir()
	fs, err := projectfs.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer fs.Close()
	cfg := config.Default()
	pages := compactIndexPages()
	cache := bundleCache{fs, "key-a"}
	if err := generateBundle(t.TempDir(), cfg, pages, 1, cache); err != nil {
		t.Fatal(err)
	}
	expected := cache.load()
	if expected == nil || len(expected[IndexFile+".gz"]) == 0 {
		t.Fatal("compressed cache not loaded")
	}
	if (bundleCache{fs, "key-b"}).load() != nil {
		t.Fatal("wrong key hit")
	}
	for _, slot := range []string{"record", ManifestFile, PagesFile, ChunksFile, IndexFile} {
		cache.save(expected)
		if err := os.WriteFile(filepath.Join(root, cacheDir, slot), []byte("bad"), 0600); err != nil {
			t.Fatal(err)
		}
		if cache.load() != nil {
			t.Fatalf("corrupted %s accepted", slot)
		}
	}
	output := t.TempDir()
	if err := GenerateCached(output, cfg, pages, fs, cache.key); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(output); err != nil {
		t.Fatal(err)
	}
	restored := cache.load()
	if restored == nil || len(restored[IndexFile]) == 0 {
		t.Fatal("corrupt bundle not replaced")
	}
	second := t.TempDir()
	if err := GenerateCached(second, cfg, pages, fs, cache.key); err != nil {
		t.Fatal(err)
	}
	for name, data := range restored {
		got, err := os.ReadFile(filepath.Join(second, Directory, name))
		if err != nil || !bytes.Equal(data, got) {
			t.Fatalf("cache hit: %s changed (%v)", name, err)
		}
	}
}

func BenchmarkKnowledgeBuild(b *testing.B) {
	cfg := config.Default()
	cfg.Site.Languages = []string{"en", "ja"}
	pages := map[string][]*content.Page{}
	var chunks []Chunk
	for _, lang := range cfg.Site.Languages {
		for i := range 48 {
			var html strings.Builder
			for j := range 16 {
				fmt.Fprintf(&html, `<h2 id="s%d">Install %d 安装指南</h2><div class="tabs"><pre><code>go install tool</code></pre><p>Start with a configuration file. 日本語の説明</p><svg><text>ignore</text></svg></div>`, j, j)
			}
			path := fmt.Sprintf("quick-start/page-%d", i)
			src := &content.Page{SourcePath: path + ".md", URLPath: path, Title: "Install tools", HTML: html.String()}
			pages[lang] = append(pages[lang], src)
			part, err := makeChunks(makePage(cfg, lang, "current", src), src.HTML)
			if err != nil {
				b.Fatal(err)
			}
			chunks = append(chunks, part...)
		}
	}
	b.Run("Index", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			makeCompactIndex(chunks)
		}
	})
	b.Run("Generate", func(b *testing.B) {
		out := b.TempDir()
		b.ReportAllocs()
		for b.Loop() {
			if err := Generate(out, cfg, pages); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestBundleCacheDoesNotWriteThroughAlias(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".mpress/cache"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root, filepath.Join(root, cacheDir)); err != nil {
		t.Skip(err)
	}
	fs, err := projectfs.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer fs.Close()
	if err := GenerateCached(t.TempDir(), config.Default(), compactIndexPages(), fs, "key"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ManifestFile)); !os.IsNotExist(err) {
		t.Fatalf("cache alias wrote into the project (%v)", err)
	}
}
