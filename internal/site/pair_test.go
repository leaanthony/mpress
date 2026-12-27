package site

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leaanthony/mpress/internal/check"
)

func TestPairAssetsFollowPublishedPages(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "mpress.yaml", `site:
  title: Screenshots
  defaultLanguage: en
  languages: [en, fr]
  defaultLanguageAtRoot: true
build:
  contentDir: content
  staticDir: static
  outputDir: site
`)
	writeFixture(t, root, "content/index.md", "# Home\n\n`![example](/images/ui.pair)`\n")
	writeFixture(t, root, "content/guide.md", "# Guide\n")
	source := "# Écrans\n\n![Début](/images/ui.pair#0)\n\n@image{src=\"/images/ui.pair\" name=\"1\" alt=\"Fin\" expand}\n"
	writeFixture(t, root, "content/fr/guide.md", source)
	fixture := readFixture(t, "../../static/images/dialogs.pair")
	writeFixture(t, root, "static/images/ui.pair", fixture)
	out := filepath.Join(root, "site")
	asset := filepath.Join(out, pairAsset)
	for range 2 { // both freshly parsed and cached pages
		collector := check.NewCollector()
		if _, err := Build(root, BuildOptions{Strict: true, MinifyAssets: true, PurgeUnusedCSS: true, LinkCollector: collector}); err != nil {
			t.Fatal(err)
		}
		if broken := collector.Finalize(); len(broken) != 0 {
			t.Fatalf("collector: %v", broken)
		}
		if broken, err := check.Run(out); err != nil || len(broken) != 0 {
			t.Fatalf("check: %v %v", err, broken)
		}
		if readFixture(t, filepath.Join(out, "images/ui.pair")) != fixture {
			t.Fatal("PAIR file changed")
		}
		if readFixture(t, asset) != pairModule {
			t.Fatal("decoder or license changed")
		}
		if strings.Contains(readFixture(t, filepath.Join(out, "index.html")), pairAsset) {
			t.Fatal("ordinary page loaded PAIR")
		}
		page := readFixture(t, filepath.Join(out, "fr/guide/index.html"))
		if strings.Count(page, `<script type="module" src="../../`+pairAsset+`" onerror="for (const c of document.querySelectorAll('pair-image canvas')) c.replaceWith(...c.childNodes)"></script>`) != 1 || strings.Count(page, "<pair-image ") != 2 || !strings.Contains(page, `id="mpress-image-lightbox"`) {
			t.Fatal("expected two images, one local decoder and expansion support")
		}
	}
	writeFixture(t, root, "static/"+pairAsset, "user script")
	if _, err := Build(root, BuildOptions{Strict: true}); err == nil {
		t.Fatal("silently overwrote a static asset")
	}
	if readFixture(t, asset) != pairModule {
		t.Fatal("lost last successful build")
	}
	if err := os.Remove(filepath.Join(root, "static", pairAsset)); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "content/fr/guide.md", "# Écrans\n\n![Capture](/missing.pair#login)\n")
	if _, err := Build(root, BuildOptions{Strict: true}); err != nil {
		t.Fatal(err)
	}
	if broken, err := check.Run(out); err != nil || len(broken) != 1 || broken[0].Href != "/missing.pair" {
		t.Fatalf("expected missing container path, got %v %v", err, broken)
	}
	writeFixture(t, root, "content/fr/guide.md", "# Écrans\n")
	if _, err := Build(root, BuildOptions{Strict: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(asset); !os.IsNotExist(err) {
		t.Fatal("unused decoder left behind")
	}
}

func TestPairModule(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required to run the PAIR decoder")
	}
	dir := t.TempDir()
	writeFixture(t, dir, "pair.mjs", pairModule)
	if output, err := exec.Command(node, "pair/runtime_test.mjs", filepath.Join(dir, "pair.mjs")).CombinedOutput(); err != nil {
		t.Fatalf("PAIR module: %v\n%s", err, output)
	}
}
