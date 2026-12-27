package components

import (
	"fmt"
	"html"
	"net/url"
	"path"
	"strings"
)

// Button renders the canonical fenced button component. The older
// @button[Label](href) spelling remains supported by processNativeSyntax.
type Button struct {
	Meta    map[string]string
	Content string
}

func (b *Button) Parse(content string) error {
	b.Content = strings.TrimSpace(content)
	return nil
}

func (b *Button) Render() (string, error) {
	label := strings.TrimSpace(b.Meta["label"])
	if label == "" {
		label = b.Content
	}
	if label == "" {
		return "", fmt.Errorf("button component requires body content or a label attribute")
	}
	href := strings.TrimSpace(b.Meta["href"])
	if href == "" {
		return "", fmt.Errorf("button component requires an href attribute")
	}
	variant := safeToken(b.Meta["variant"])
	if variant == "" {
		variant = "secondary"
	}
	return renderButton(label, href, variant, b.Meta), nil
}

// PairSelector distinguishes a PAIR image URL from a link or a query
// mentioning one. The fragment is an image name, never a document anchor.
func PairSelector(src string) (string, bool) {
	u, err := url.Parse(src)
	if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") || !strings.EqualFold(path.Ext(u.Path), ".pair") {
		return "", false
	}
	return u.Fragment, true
}

// ThemeImage renders one image for light mode and another for dark mode. A
// single light or dark source is also valid and becomes an ordinary image.
type ThemeImage struct {
	Meta map[string]string
}

func (i *ThemeImage) Parse(string) error { return nil }

func (i *ThemeImage) Render() (string, error) {
	return renderThemeImage(i.Meta)
}

func renderThemeImage(meta map[string]string) (string, error) {
	alt := html.EscapeString(strings.TrimSpace(meta["alt"]))
	source := strings.TrimSpace(meta["src"])
	light := strings.TrimSpace(meta["light"])
	dark := strings.TrimSpace(meta["dark"])
	if light == "" {
		light = source
	}
	var image string
	if light != "" && dark != "" {
		image = fmt.Sprintf(`<span class="mpress-theme-image"><img class="mpress-theme-image-light" src="%s" alt="%s" loading="lazy"><img class="mpress-theme-image-dark" src="%s" alt="%s" loading="lazy"></span>`, html.EscapeString(light), alt, html.EscapeString(dark), alt)
	} else {
		if light == "" {
			light = dark
		}
		if light == "" {
			return "", fmt.Errorf("image component requires a src, light, or dark source")
		}
		selection := ` loading="lazy"`
		if _, ok := PairSelector(light); ok {
			selection = "" // the page decides which PAIR images wait
			for _, key := range []string{"name", "mode"} {
				if v := meta[key]; v != "" {
					selection += ` ` + key + `="` + html.EscapeString(v) + `"`
				}
			}
		}
		image = fmt.Sprintf(`<img src="%s" alt="%s"%s>`, html.EscapeString(light), alt, selection)
	}
	if meta["expand"] == "true" {
		label := "Expand image"
		if strings.TrimSpace(meta["alt"]) != "" {
			label += ": " + strings.TrimSpace(meta["alt"])
		}
		image = fmt.Sprintf(`<button class="mpress-image-expand" type="button" aria-haspopup="dialog" aria-label="%s"><span class="mpress-image-expand-content">%s</span></button>`, html.EscapeString(label), image)
	}
	return captioned(image, meta["caption"]), nil
}

// captioned puts an image in a figure with a caption under it, when it has one. The
// caption is plain text; the alt text still describes the picture itself.
func captioned(image, caption string) string {
	caption = strings.TrimSpace(caption)
	if caption == "" {
		return image
	}
	return fmt.Sprintf(`<figure class="mpress-figure">%s<figcaption>%s</figcaption></figure>`, image, html.EscapeString(caption))
}
