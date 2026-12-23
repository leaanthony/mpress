package translate

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/leaanthony/mpress/internal/config"
)

func TestAuditWorkerOrderAndValidation(t *testing.T) {
	root := t.TempDir()
	cfg := config.Default()
	cfg.Site.Languages = []string{"en", "fr"}
	cfg.Translation.SourceLanguage = "en"
	cfg.Build.ContentDir = "content"
	dir := filepath.Join(root, "content")
	if err := os.MkdirAll(filepath.Join(dir, "fr"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"guide.md":        "# Welcome\n\n[Install](#install)\n\n## Install\n\nRead this guide.\n",
		"fr/guide.md":     "# Bienvenue\n\n[Installer](#installer)\n\n## Installer\n\nLisez ce guide.\n",
		"block.md":        "# Hello\n\nA sentence.\n",
		"fr/block.md":     "# Bonjour\n\n- Une phrase.\n",
		"missing.md":      "# Missing\n",
		"structure.md":    "# Name\n\nRead [help](/help/).\n",
		"fr/structure.md": "## Nom\n\nLisez [aide](/different/).\n",
		"page.mpd":        "# Hello\n\nWelcome to the site.\n",
		"fr/page.mpd":     "# Bonjour\n\nBienvenue sur le site.\n",
		"tokens.md":       "# Source\n\nKeep both `beta` and `alpha`.\n",
		"fr/tokens.md":    "# Cible\n\nGardez les deux.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	engine := NewEngine(root, cfg, nil)
	fs, closeFiles, err := engine.projectFiles()
	if err != nil {
		t.Fatal(err)
	}
	defer closeFiles()
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	serial, pairs, err := engine.auditPairs(fs, "fr", "")
	if err != nil {
		t.Fatal(err)
	}
	if serial.Files != 6 || len(pairs) == 0 {
		t.Fatalf("unexpected report %+v", serial)
	}
	found := map[string]bool{}
	for _, finding := range serial.Findings {
		found[finding.Code] = true
		if finding.File == "guide.md" {
			t.Errorf("localized link rejected: %+v", finding)
		}
		if finding.File == "tokens.md" && finding.Code == "protected-content" && !strings.Contains(finding.Message, "alpha") {
			t.Errorf("unstable mismatch: %+v", finding)
		}
	}
	for _, code := range []string{"invalid-target", "structure", "missing-file", "protected-content"} {
		if !found[code] {
			t.Errorf("missing %s in %+v", code, serial)
		}
	}
	runtime.GOMAXPROCS(4)
	for range 4 {
		got, review, err := engine.auditPairs(fs, "fr", "")
		if err != nil || !reflect.DeepEqual(serial, got) || !reflect.DeepEqual(pairs, review) {
			t.Fatalf("audit changed across workers: %+v, %+v, %v", got, review, err)
		}
	}
}
