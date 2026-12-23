package site

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/leaanthony/mpress/internal/check"
)

// Keep the upstream module intact. The license travels with the script on
// published sites as well as with the M-Press release archives.
//
//go:embed pair/pair.js
var pairDecoder string

//go:embed pair/theme.js
var pairTheme string

//go:embed pair/LICENSE
var pairLicense string

var pairModule = "/*\n" + pairLicense + "*/\n" + pairTheme + "\n" + pairDecoder
var pairAsset = fmt.Sprintf("assets/mpress-pair-%.6x.js", sha256.Sum256([]byte(pairModule)))

// The static tree has already been copied. Never replace an author's script.
func writePairModule(output string, collector *check.Collector) error {
	f, err := os.OpenFile(filepath.Join(output, pairAsset), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, writeErr := f.WriteString(pairModule)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if collector != nil {
		collector.AddFile(pairAsset)
	}
	return nil
}

func (r *pageRenderer) renderPairAssets() {
	r.raw(`<script type="module" src="`)
	r.url(r.data.Root + pairAsset)
	r.raw(`"></script><style>
pair-image canvas { max-width: 100%; height: auto; }
.mpress-image-expand pair-image canvas { display: block; width: 100%; }
.mpress-image-lightbox-content pair-image canvas { display: block; max-height: calc(94vh - 3rem); object-fit: contain; }
</style>`)
}
