package knowledge

import (
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/leaanthony/mpress/internal/config"
	"github.com/leaanthony/mpress/internal/content"
	"github.com/leaanthony/mpress/internal/projectfs"
)

// Keep one complete bundle per project. Reusing individual index postings
// would be incorrect when an earlier page gains or loses a section.
const cacheDir = ".mpress/cache/knowledge"
const maxCacheBytes = 128 << 20

type bundleCache struct {
	fs  *projectfs.FS
	key string
}

var cacheNames = [...]string{ManifestFile, PagesFile, ChunksFile, IndexFile}

type cacheRecord struct {
	Key    string
	Gzip   [len(cacheNames)]bool
	Digest [len(cacheNames)][sha256.Size]byte
}

// GenerateCached uses the build's ordered source and configuration digest.
// A missing, incomplete or corrupt entry always falls back to generation.
func GenerateCached(output string, cfg config.Config, pages map[string][]*content.Page, fs *projectfs.FS, key string) error {
	cache := bundleCache{fs, key}
	if data := cache.load(); data != nil {
		return writeBundle(output, data)
	}
	return generateBundle(output, cfg, pages, 20<<20, cache)
}

func (c bundleCache) load() map[string][]byte {
	raw, err := c.read("record", 4096)
	var record cacheRecord
	if err != nil || json.Unmarshal(raw, &record) != nil || record.Key != c.key || record.Gzip[0] {
		return nil
	}
	files := make(map[string][]byte, len(cacheNames))
	remaining := maxCacheBytes
	for i, base := range cacheNames {
		name := base
		if record.Gzip[i] {
			name += ".gz"
		}
		data, err := c.read(base, remaining)
		if err != nil || cacheDigest(c.key, name, data) != record.Digest[i] {
			return nil
		}
		remaining -= len(data)
		files[name] = data
	}
	return files
}

// Cache metadata never supplies filesystem paths. Bound reads even if a file
// grows after Stat. Slots hold the on-disk bytes, including gzip headers.
func (c bundleCache) read(slot string, limit int) ([]byte, error) {
	f, err := c.fs.Open(filepath.Join(cacheDir, slot))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, os.ErrInvalid
	}
	return readSizedArtifact(io.LimitReader(f, int64(limit)+1), info.Size(), int64(limit))
}

func cacheDigest(key, name string, data []byte) [sha256.Size]byte {
	h := sha256.New()
	io.WriteString(h, key+"\x00"+name+"\x00")
	h.Write(data)
	return [sha256.Size]byte(h.Sum(nil))
}

func (c bundleCache) save(files map[string][]byte) {
	if c.fs == nil {
		return
	}
	total := 0
	for _, data := range files {
		total += len(data)
	}
	if total > maxCacheBytes || c.fs.MkdirAll(cacheDir, 0700) != nil {
		return
	}
	// Do not replace a project's own manifest.json through a cache alias.
	rel, err := c.fs.Relative(cacheDir)
	if err != nil || filepath.ToSlash(rel) != cacheDir {
		return
	}
	record := cacheRecord{Key: c.key}
	for i, base := range cacheNames {
		name := base
		if _, ok := files[name]; !ok {
			name += ".gz"
			record.Gzip[i] = true
		}
		data := files[name]
		record.Digest[i] = cacheDigest(c.key, name, data)
		if c.fs.WriteCache(filepath.Join(cacheDir, base), data) != nil {
			return
		}
	}
	// Publish metadata last. Mixed slots from concurrent builds fail the digest.
	raw, err := json.Marshal(record)
	if err == nil {
		_ = c.fs.WriteCache(filepath.Join(cacheDir, "record"), raw)
	}
}
