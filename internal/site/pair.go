package site

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/leaanthony/mpress/internal/check"
	"github.com/leaanthony/pair/web"
)

//go:embed pair/theme.js
var pairTheme string

//go:embed pair/LICENSE
var pairLicense string

// The decoder comes unchanged from the PAIR module, which also reads picture
// sizes for the build. The license travels with the script on published sites as
// well as with the M-Press release archives.
var pairModule = "/*\n" + pairLicense + "*/\n" + pairTheme + "\n" + pairDecoder()

func pairDecoder() string {
	decoder, err := web.Files.ReadFile("pair.min.js")
	if err != nil {
		panic(err)
	}
	return string(decoder)
}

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
	// Without the script, each description takes the space kept for its picture.
	r.raw(`" onerror="for (const c of document.querySelectorAll('pair-image canvas')) c.replaceWith(...c.childNodes)"></script><style>
pair-image canvas { max-width: 100%; height: auto; }
.mpress-image-expand pair-image canvas { display: block; width: 100%; }
.mpress-image-lightbox-content pair-image canvas { display: block; max-height: calc(94vh - 3rem); object-fit: contain; }
html:not(.js) pair-image canvas { aspect-ratio: auto; }
@media print {
pair-image:not([data-drawn]) canvas { display: none; }
pair-image:not([data-drawn]):has(canvas)::before { content: attr(alt); }
}
</style>`)
}
