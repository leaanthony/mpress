package site

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leaanthony/pair"
)

const pictureSiteConfig = `site:
  title: Pictures
  defaultLanguage: en
  languages: [en]
  defaultLanguageAtRoot: true
build:
  contentDir: content
  staticDir: static
  outputDir: site
`

// pictureSite has one picture of each kind: PAIR images called list (320x200)
// and wide (900x300), a PNG (640x360), a GIF (120x90) and a WebP (1x1).
func pictureSite(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFixture(t, root, "mpress.yaml", pictureSiteConfig)
	writeFixture(t, root, "static/images/ui.pair", pairFixture(t,
		pair.Image{Name: "list", W: 320, H: 200}, pair.Image{Name: "wide", W: 900, H: 300}))
	picture := image.NewPaletted(image.Rect(0, 0, 640, 360), color.Palette{color.Black})
	small := image.NewPaletted(image.Rect(0, 0, 120, 90), color.Palette{color.Black})
	var pngFile, gifFile, jpegFile bytes.Buffer
	if err := png.Encode(&pngFile, picture); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifFile, small, nil); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&jpegFile, small, nil); err != nil {
		t.Fatal(err)
	}
	webpFile, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "static/images/window.png", pngFile.String())
	writeFixture(t, root, "static/images/steps.gif", gifFile.String())
	writeFixture(t, root, "static/images/photo.jpg", jpegFile.String())
	writeFixture(t, root, "static/images/dot.webp", string(webpFile))
	writeFixture(t, root, "static/images/broken.png", "not a picture")
	return root
}

func pairFixture(t *testing.T, images ...pair.Image) string {
	t.Helper()
	for i := range images {
		pixels := make([]byte, 4*images[i].W*images[i].H)
		images[i].Pix = [][]byte{pixels, pixels}
	}
	data, err := pair.Encode([]string{"light", "dark"}, images)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func buildPicturePage(t *testing.T, root, page string) string {
	t.Helper()
	if _, err := Build(root, BuildOptions{Strict: true, MinifyAssets: true, PurgeUnusedCSS: true}); err != nil {
		t.Fatal(err)
	}
	return readFixture(t, filepath.Join(root, "site", page, "index.html"))
}

func expectPictures(t *testing.T, page string, want ...string) {
	t.Helper()
	for _, picture := range want {
		if !strings.Contains(page, picture) {
			t.Errorf("missing %s", picture)
		}
	}
	if t.Failed() {
		_, content, _ := strings.Cut(page, `id="content">`)
		content, _, _ = strings.Cut(content, "</main>")
		t.Log(content)
	}
}

// Only the first picture loads with the page. The others wait until the reader
// comes near them, and the page already has the space for them.
func TestPairPagesKeepSpaceForPicturesAndLoadThemLater(t *testing.T) {
	root := pictureSite(t)
	writeFixture(t, root, "content/index.md", "# Home\n")
	writeFixture(t, root, "content/guide.md", `# Guide

![One & only](/images/ui.pair)

![Two](/images/ui.pair#wide)

@image{src="/images/ui.pair" name="wide" alt="Three" expand}

![Four](../images/window.png "Title")

![Five](/images/steps.gif)

![Six](/images/dot.webp?v=2)

@image{light="/images/window.png" dark="/images/steps.gif" alt="Seven"}
`)
	expectPictures(t, buildPicturePage(t, root, "guide"),
		`<pair-image src="/images/ui.pair" alt="One &amp; only"><canvas width="320" height="200">One &amp; only</canvas></pair-image>`,
		`<pair-image loading="lazy" src="/images/ui.pair" alt="Two" name="wide"><canvas width="900" height="300">Two</canvas></pair-image>`,
		`<pair-image loading="lazy" src="/images/ui.pair" alt="Three" name="wide"><canvas width="900" height="300">Three</canvas></pair-image>`,
		`<img width="640" height="360" loading="lazy" src="../images/window.png" alt="Four" title="Title">`,
		`<img width="120" height="90" loading="lazy" src="/images/steps.gif" alt="Five">`,
		`<img width="1" height="1" loading="lazy" src="/images/dot.webp?v=2" alt="Six">`,
		`<img width="640" height="360" class="mpress-theme-image-light" src="/images/window.png" alt="Seven" loading="lazy">`,
		`<img width="120" height="90" class="mpress-theme-image-dark" src="/images/steps.gif" alt="Seven" loading="lazy">`,
	)
}

// Pages come from the parse cache while their text stays the same. A picture
// can change without it.
func TestPairPagesFollowAChangedPicture(t *testing.T) {
	root := pictureSite(t)
	writeFixture(t, root, "content/index.md", "# Home\n\n![Window](/images/ui.pair#list)\n")
	expectPictures(t, buildPicturePage(t, root, ""), `<canvas width="320" height="200">Window</canvas>`)
	writeFixture(t, root, "static/images/ui.pair", pairFixture(t, pair.Image{Name: "list", W: 500, H: 100}))
	expectPictures(t, buildPicturePage(t, root, ""), `<canvas width="500" height="100">Window</canvas>`)
}

// Without PAIR files a page only gets the sizes. Its pictures load as before.
func TestPagesWithoutPairKeepSpaceForPictures(t *testing.T) {
	root := pictureSite(t)
	writeFixture(t, root, "content/index.md", "# Home\n\n![One](/images/window.png)\n\n![Two](/images/window.png)\n")
	expectPictures(t, buildPicturePage(t, root, ""),
		`<img width="640" height="360" src="/images/window.png" alt="One">`,
		`<img width="640" height="360" src="/images/window.png" alt="Two">`)
}

// Pictures that M-Press can't measure, or that the author has arranged some other
// way, stay as they were written.
func TestPairPagesLeaveOtherPicturesAlone(t *testing.T) {
	root := pictureSite(t)
	pictures := &pagePictures{output: filepath.Join(root, "static")}
	for _, body := range []string{
		`<img src="/images/window.png" alt="" width="40">`,
		`<img src="/images/window.png" alt="" height="40">`,
		`<img src="/images/window.png" alt="" style="height: 2em">`,
		`<img src="/images/window.png" alt="" class="logo">`,
		`<img src="/images/window.png" alt="" srcset="/images/steps.gif 2x">`,
		`<picture><source srcset="/images/steps.gif"><img src="/images/window.png" alt=""></picture>`,
		`<img src="https://example.com/images/window.png" alt="">`,
		`<img src="data:image/gif;base64,R0lGODlhAQABAAAAACw=" alt="">`,
		`<img src="/images/missing.png" alt="">`,
		`<img src="/images/broken.png" alt="">`,
		`<img src="/images/photo.jpg" alt="">`,
		`<img src="/../pictures_test.go" alt="">`,
		`<img alt="">`,
		`<pair-image src="https://example.com/images/ui.pair">Remote</pair-image>`,
		`<pair-image src="/images/missing.pair">Missing</pair-image>`,
		`<pair-image src="/images/ui.pair" name="other">No such name</pair-image>`,
		`<pair-image src="/images/ui.pair"><b>Own</b> fallback</pair-image>`,
		`<pair-image src="/images/ui.pair">Own fallback</pair-image>`,
		`<pair-image src="/images/ui.pair" alt="Settings">Own fallback</pair-image>`,
		`<pair-image src="/images/ui.pair">Not closed`,
		`<pre>&lt;img src="/images/window.png"&gt;</pre>`,
		`<script>const s = '<img src="/images/window.png">';</script>`,
		`<!-- <img src="/images/window.png" alt=""> -->`,
	} {
		body = `<img src="/images/first.svg" alt="">` + body
		if got := pictures.prepare(body, "guide/index.html", true); got != body {
			t.Errorf("changed\n%s\nto\n%s", body, got)
		}
	}
}

func TestPairPagesKeepTheAuthorsLoading(t *testing.T) {
	root := pictureSite(t)
	pictures := &pagePictures{output: filepath.Join(root, "static")}
	got := pictures.prepare(`<img src="/images/window.png" loading="lazy">`+
		`<img src="/images/window.png" loading="eager"/>`+
		`<pair-image src="/images/ui.pair" loading="eager"></pair-image>`+
		`<picture><img src="/images/window.png"></picture><img src="/images/window.png">`, "index.html", true)
	want := `<img width="640" height="360" src="/images/window.png" loading="lazy">` +
		`<img width="640" height="360" src="/images/window.png" loading="eager"/>` +
		`<pair-image src="/images/ui.pair" loading="eager"><canvas width="320" height="200"></canvas></pair-image>` +
		`<picture><img src="/images/window.png"></picture><img width="640" height="360" loading="lazy" src="/images/window.png">`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// The theme fits ordinary pictures to the text only in an article, which a
// landing page doesn't have.
func TestPairLandingPagesKeepOrdinaryPictures(t *testing.T) {
	root := pictureSite(t)
	writeFixture(t, root, "content/index.md", "---\ntitle: Home\nlayout: landing\n---\n\n![One](/images/window.png)\n\n![Two](/images/window.png)\n\n![Three](/images/ui.pair)\n")
	expectPictures(t, buildPicturePage(t, root, ""),
		`<img src="/images/window.png" alt="One">`, `<img src="/images/window.png" alt="Two">`,
		`<pair-image loading="lazy" src="/images/ui.pair" alt="Three"><canvas width="320" height="200">Three</canvas></pair-image>`)
}
