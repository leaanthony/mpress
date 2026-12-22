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
		"html.js .mpress-carousel-slide[hidden] { display: block; visibility: hidden; }",
		// Without scripts every slide shows, one after another.
		"html:not(.js) .mpress-carousel-slide[hidden] { display: block; }",
	} {
		if !strings.Contains(defaultThemeCSS, want) {
			t.Errorf("default theme is missing %q", want)
		}
	}
	// Only a scripted page may hide a slide by visibility; a rule that applies without
	// scripts would leave the fallback's slides blank.
	for _, line := range strings.Split(defaultThemeCSS, "\n") {
		if strings.Contains(line, "mpress-carousel-slide[hidden]") && strings.Contains(line, "visibility: hidden") &&
			!strings.HasPrefix(strings.TrimSpace(line), "html.js ") {
			t.Errorf("visibility must only hide slides when scripts run: %s", strings.TrimSpace(line))
		}
	}
}
