package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/leaanthony/mpress/internal/config"
	"github.com/leaanthony/mpress/internal/content"
)

func compactIndexPages() map[string][]*content.Page {
	return map[string][]*content.Page{
		"en": {
			{SourcePath: "guide.md", URLPath: "guide", Title: "Install", PlainText: "Install the compiler.", HTML: `<h1 id="install">Install</h1><p>Install the compiler.</p><h2 id="configure">Configure</h2><p>Configure the compiler token.</p>`, Meta: content.Frontmatter{Tags: []string{"setup"}}},
			{SourcePath: "run.md", URLPath: "run", Title: "Run", PlainText: "Run the compiler.", HTML: `<h1 id="run">Run</h1><p>Run the compiler.</p>`},
		},
	}
}

func TestCompactIndexExpandsToChunkIDIndex(t *testing.T) {
	output := t.TempDir()
	if err := Generate(output, config.Default(), compactIndexPages()); err != nil {
		t.Fatal(err)
	}
	store, err := Load(output)
	if err != nil {
		t.Fatal(err)
	}
	if store.Manifest.Schema != Schema {
		t.Fatalf("schema = %d, want %d", store.Manifest.Schema, Schema)
	}
	expanded, err := expandIndex(makeCompactIndex(store.Chunks), store.Chunks)
	if err != nil {
		t.Fatal(err)
	}
	if want := makeIndex(store.Chunks); !reflect.DeepEqual(expanded, want) {
		t.Fatal("compact index does not expand to the chunk ID index")
	}
	data, err := os.ReadFile(filepath.Join(output, Directory, IndexFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "chunkId") {
		t.Fatal("schema 3 index must not repeat chunk IDs")
	}
	if results := store.Search(SearchOptions{Query: "compiler token"}); len(results) == 0 || results[0].Title != "Configure" {
		t.Fatalf("unexpected search results: %#v", results)
	}
}

// A posting outside chunks.json must be rejected even when the bundle digest
// is consistent, because the digest only proves the files were not altered.
func TestCompactIndexRejectsChunkPositionOutOfRange(t *testing.T) {
	output := t.TempDir()
	if err := Generate(output, config.Default(), compactIndexPages()); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(output, Directory)
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var index compactIndex
	if err := json.Unmarshal(read(IndexFile), &index); err != nil {
		t.Fatal(err)
	}
	var chunks []Chunk
	if err := json.Unmarshal(read(ChunksFile), &chunks); err != nil {
		t.Fatal(err)
	}
	index.Terms[0].Postings[0].Chunk = len(chunks)
	indexData, err := marshalCompactArtifact(index)
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(read(ManifestFile), &manifest); err != nil {
		t.Fatal(err)
	}
	sum := sha256.New()
	for _, data := range [][]byte{read(PagesFile), read(ChunksFile), indexData} {
		_, _ = sum.Write(data)
	}
	manifest.Digest = hex.EncodeToString(sum.Sum(nil))
	manifestData, err := marshalArtifact(manifest)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{IndexFile: indexData, ManifestFile: manifestData} {
		if err := os.WriteFile(filepath.Join(directory, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(output); err == nil || !strings.Contains(err.Error(), "names chunk") {
		t.Fatalf("out-of-range posting returned %v", err)
	}
}

// Bundles written before schema 3 store chunk IDs in their postings and must
// keep loading, including captured version snapshots.
func TestLegacyChunkIDIndexStillLoads(t *testing.T) {
	output := t.TempDir()
	if err := Generate(output, config.Default(), compactIndexPages()); err != nil {
		t.Fatal(err)
	}
	current, err := Load(output)
	if err != nil {
		t.Fatal(err)
	}
	pages, err := marshalArtifact(current.Pages)
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := marshalArtifact(current.Chunks)
	if err != nil {
		t.Fatal(err)
	}
	index, err := marshalCompactArtifact(makeIndex(current.Chunks))
	if err != nil {
		t.Fatal(err)
	}
	files, artifacts, schema, err := encodeArtifacts(pages, chunks, index, 20<<20)
	if err != nil {
		t.Fatal(err)
	}
	manifest := current.Manifest
	manifest.Schema, manifest.Artifacts = schema, artifacts
	sum := sha256.New()
	for _, data := range [][]byte{pages, chunks, index} {
		_, _ = sum.Write(data)
	}
	manifest.Digest = hex.EncodeToString(sum.Sum(nil))
	if files[ManifestFile], err = marshalArtifact(manifest); err != nil {
		t.Fatal(err)
	}
	legacy := t.TempDir()
	if err := os.MkdirAll(filepath.Join(legacy, Directory), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(legacy, Directory, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := Load(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Manifest.Schema != 1 {
		t.Fatalf("legacy schema = %d, want 1", restored.Manifest.Schema)
	}
	options := SearchOptions{Query: "compiler token"}
	if want, got := current.Search(options), restored.Search(options); len(got) == 0 || !reflect.DeepEqual(want, got) {
		t.Fatalf("legacy search = %#v, want %#v", got, want)
	}
}
