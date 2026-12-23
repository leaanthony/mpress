package content

import (
	"strings"

	"github.com/leaanthony/mpress/internal/components"
	"golang.org/x/net/html"
)

// Avoid another HTML pass for ordinary pages, including those with PNGs.
func mayHavePair(body string) bool {
	if strings.Contains(body, "<pair-image") {
		return true
	}
	if !strings.Contains(body, "<img") {
		return false
	}
	for suffix := range strings.SplitSeq(body, ".") {
		if len(suffix) >= 4 && strings.EqualFold(suffix[:4], "pair") {
			return true
		}
	}
	return false
}

// Convert after Markdown so reference images, titles, formatted alt text and
// component images share one path. Copy untouched spans verbatim, especially
// code samples and scripts where an apparent image may just be text.
func pairImages(body string) (string, bool) {
	if !mayHavePair(body) {
		return body, false
	}
	z := html.NewTokenizer(strings.NewReader(body))
	var out strings.Builder
	offset, last := 0, 0
	used := false
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		start := offset
		offset += len(z.Raw())
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		raw := body[start:offset]
		if strings.HasPrefix(raw, "<pair-image") && z.Token().Data == "pair-image" {
			used = true
			continue
		}
		if !strings.HasPrefix(raw, "<img") {
			continue
		}
		tag := z.Token()
		if tag.Data != "img" {
			continue
		}
		var src, alt, name string
		attrs := tag.Attr[:0]
		for _, attr := range tag.Attr {
			switch attr.Key {
			case "src":
				src = attr.Val
				attr.Val, _, _ = strings.Cut(src, "#")
			case "alt":
				alt = attr.Val
			case "name":
				name = attr.Val
			case "loading":
				continue
			}
			attrs = append(attrs, attr)
		}
		fragment, ok := components.PairSelector(src)
		if !ok {
			continue
		}
		if name == "" && fragment != "" {
			attrs = append(attrs, html.Attribute{Key: "name", Val: fragment})
		}
		used = true
		out.WriteString(body[last:start])
		pair := html.Token{Type: html.StartTagToken, Data: "pair-image", Attr: attrs}
		out.WriteString(pair.String())
		out.WriteString(html.EscapeString(alt))
		out.WriteString("</pair-image>")
		last = offset
	}
	if last == 0 {
		return body, used
	}
	out.WriteString(body[last:])
	return out.String(), used
}
