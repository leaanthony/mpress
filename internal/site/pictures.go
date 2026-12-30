package site

import (
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/leaanthony/mpress/internal/check"
	"github.com/leaanthony/pair"
	"golang.org/x/image/webp"
	"golang.org/x/net/html"
)

// pagePictures prepares the pictures of a page. A browser that knows a picture's
// size keeps space for it, so the text does not move when the picture arrives.
// A page with PAIR files can have a hundred pictures, and each one takes the
// reader's browser time to unpack. So only the first picture of such a page loads
// with it. The others wait until the reader comes near them.
//
// A link to a section would miss it if pictures above it grew after the jump. So
// a picture waits only if M-Press knows its size and has written it into the page.
// That happens after the parse cache, because a picture can change without its page.
type pagePictures struct {
	output string   // the folder with the published files
	sizes  sync.Map // image.Point by file and PAIR image name
}

// prepare returns a page's body with sizes and lazy loading. The theme fits
// ordinary pictures to the text only in an article, so elsewhere they stay as
// they are.
func (p *pagePictures) prepare(body, page string, article bool) string {
	z := html.NewTokenizer(strings.NewReader(body))
	var out strings.Builder
	offset, last := 0, 0
	first, inPicture := true, false
	later := strings.Contains(body, "<pair-image") // see pagePictures
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		start := offset
		offset += len(z.Raw())
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken && kind != html.EndTagToken {
			continue
		}
		tag, more := z.TagName()
		isPair := string(tag) == "pair-image"
		if string(tag) == "picture" { // the browser chooses one of its files
			inPicture = kind == html.StartTagToken
		}
		if kind == html.EndTagToken || !isPair && string(tag) != "img" {
			continue
		}
		wait := later && !first
		first = false
		// Keep the tag as it was written. Additions go after its name.
		name := body[start : start+1+len(tag)]
		rest := body[start+len(name) : offset]
		attrs := map[string]string{}
		for more {
			var key, value []byte
			key, value, more = z.TagAttr()
			if _, repeated := attrs[string(key)]; !repeated {
				attrs[string(key)] = string(value)
			}
		}
		var description string
		if isPair {
			var closed bool
			description, _, closed = strings.Cut(body[offset:], "</pair-image>")
			text := strings.TrimSpace(html.UnescapeString(description))
			if !closed || text != "" && text != strings.TrimSpace(attrs["alt"]) { // the author's own fallback
				continue
			}
		} else if !article || inPicture || styled(attrs) {
			continue
		}
		size := p.size(page, attrs["src"], attrs["name"])
		if size.X <= 0 || size.Y <= 0 {
			continue
		}
		lazy := ""
		if _, chosen := attrs["loading"]; wait && !chosen {
			lazy = ` loading="lazy"`
		}
		out.WriteString(body[last:start])
		last = offset
		if isPair {
			// The decoder draws on a canvas and puts it in place of the element's
			// content. An empty one of the same size takes the same space, whatever
			// the styles. Without scripts it shows the description.
			fmt.Fprintf(&out, `%s%s%s<canvas width="%d" height="%d">%s</canvas>`, name, lazy, rest, size.X, size.Y, description)
			last += len(description)
		} else {
			fmt.Fprintf(&out, `%s width="%d" height="%d"%s%s`, name, size.X, size.Y, lazy, rest)
		}
	}
	out.WriteString(body[last:])
	return out.String()
}

// styled reports whether the author gave an ordinary picture more than Markdown
// and @image do. It may then get its size from a style sheet, or have several files.
func styled(attrs map[string]string) bool {
	for key, value := range attrs {
		switch key {
		case "src", "alt", "title", "loading":
		case "class":
			if !strings.HasPrefix(value, "mpress-") {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func (p *pagePictures) size(page, src, name string) image.Point {
	target := check.Target(page, src)
	key := target + "#" + name
	if size, ok := p.sizes.Load(key); ok {
		return size.(image.Point)
	}
	size := pictureSize(p.output, target, name)
	p.sizes.Store(key, size)
	return size
}

// pictureSize reads the size of a published picture. It is zero for one that is
// missing or can't be read. A JPEG can be stored on its side, so its size counts
// as unknown too.
func pictureSize(output, target, name string) image.Point {
	file, err := os.OpenInRoot(output, filepath.FromSlash(target))
	if err != nil {
		return image.Point{}
	}
	defer file.Close()
	var config image.Config
	switch strings.ToLower(path.Ext(target)) {
	case ".pair":
		if images, err := pair.Open(file); err == nil {
			index := 0
			if name != "" {
				index = images.Find(name)
			}
			if index >= 0 && index < len(images.Images) {
				config.Width, config.Height = images.Size(index)
			}
		}
	case ".png":
		config, _ = png.DecodeConfig(file)
	case ".gif":
		config, _ = gif.DecodeConfig(file)
	case ".webp":
		config, _ = webp.DecodeConfig(file)
	}
	return image.Pt(config.Width, config.Height)
}
