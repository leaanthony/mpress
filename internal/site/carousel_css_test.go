package site

import (
	"strings"
	"testing"
)

// A carousel must keep one height as its slides change, or its arrows move out from
// under the pointer and the page below shifts. Hidden slides keep their space for
// that, and stay out of view and out of the accessibility tree with visibility.
func TestCarouselKeepsItsHeightAcrossSlides(t *testing.T) {
	for _, want := range []string{
		"html.js .mpress-carousel-viewport { display: grid; }",
		"html.js .mpress-carousel-slide { grid-area: 1 / 1; }",
		".mpress-carousel-slide[hidden] { display: block; visibility: hidden; }",
	} {
		if !strings.Contains(defaultThemeCSS, want) {
			t.Errorf("default theme is missing %q", want)
		}
	}
	for _, line := range strings.Split(defaultThemeCSS, "\n") {
		if strings.Contains(line, "mpress-carousel-slide[hidden]") && strings.Contains(line, "display: none") {
			t.Errorf("a hidden slide must keep its space: %s", strings.TrimSpace(line))
		}
	}
}
