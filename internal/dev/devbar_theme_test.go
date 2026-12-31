package dev

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	styleRule      = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	literalColour  = regexp.MustCompile(`#[0-9a-fA-F]{3,6}\b|rgba?\([^)]*\)|\b(?:white|black)\b`)
	colourProperty = regexp.MustCompile(`^(?:background(?:-color|-image)?|color)$`)
	devbarToken    = regexp.MustCompile(`(--mp-[a-z0-9-]+)\s*:`)
)

// The light theme gives development mode dark text. A rule that sets its own dark
// background, or its own pale text, keeps that colour in the light theme and cannot be read
// there. Use a token from the two blocks at the top of devbar.css, or put a rule with a
// light value below it.
func TestDevelopmentStylesCanBeReadInTheLightTheme(t *testing.T) {
	const light = `:host([data-theme="light"])`
	sameInBothThemes := []string{
		// The area behind a dialog and around an edited picture. Neither has text.
		".image-editor-overlay", ".image-editor-stage",
		// White text on the accent colour.
		".mpress-form-button-primary", ".button.primary", ".welcome-mark",
		// Badges set both of their colours.
		".lighthouse-diagnostic-score", ".check-item.warn .lighthouse-diagnostic-score",
		".translation-findings article > span", ".translation-findings article > span.error",
		// The logos of the publishing providers have a dark tile.
		".provider-logo-cloudflare", ".provider-logo-netlify", light + " .provider-logo",
		// This box shows how the logo looks on a dark page.
		light + " .brand-preview > div:last-child", light + " .brand-preview > div:last-child span",
		// A terminal is dark.
		".markdown-preview .mpress-terminal", ".markdown-preview .mpress-terminal-title",
		".markdown-preview .mpress-terminal pre", ".markdown-preview .mpress-prompt",
		".markdown-preview .mpress-cmd", ".markdown-preview .mpress-output",
		".markdown-preview .mpress-copy", ".markdown-preview .mpress-copy:hover",
		".markdown-preview .mpress-copy:focus-visible",
	}

	type declaration struct{ selector, property, value string }
	var declarations []declaration
	for _, rule := range styleRule.FindAllStringSubmatch(devbarCSS, -1) {
		for _, selector := range strings.Split(rule[1], ",") {
			selector = strings.Join(strings.Fields(selector), " ")
			for _, text := range strings.Split(rule[2], ";") {
				property, value, _ := strings.Cut(strings.TrimSpace(text), ":")
				if colourProperty.MatchString(property) {
					declarations = append(declarations, declaration{selector, property, value})
				}
			}
		}
	}
	hasLightValue := func(item declaration) bool {
		return slices.ContainsFunc(declarations, func(other declaration) bool {
			return other.selector == light+" "+item.selector && other.property == item.property
		})
	}
	for _, item := range declarations {
		if slices.Contains(sameInBothThemes, item.selector) || hasLightValue(item) {
			continue
		}
		for _, colour := range literalColour.FindAllString(item.value, -1) {
			luminance := relativeLuminance(t, colour)
			if item.property != "color" && luminance < .2 {
				t.Errorf("%s has a dark background in the light theme: %s", item.selector, colour)
			}
			if item.property == "color" && luminance > .3 {
				t.Errorf("%s has pale text in the light theme: %s", item.selector, colour)
			}
		}
	}

	tokens := map[string][]string{}
	for _, rule := range styleRule.FindAllStringSubmatch(devbarCSS, -1) {
		for _, match := range devbarToken.FindAllStringSubmatch(rule[2], -1) {
			selector := strings.TrimSpace(rule[1])
			tokens[selector] = append(tokens[selector], match[1])
		}
	}
	if len(tokens[":host"]) == 0 {
		t.Fatal("found no colour tokens at the top of devbar.css")
	}
	for _, token := range tokens[":host"] {
		if !slices.Contains(tokens[light], token) {
			t.Errorf("%s has no value for the light theme", token)
		}
	}
}

// relativeLuminance returns how light a colour is, from 0 for black to 1 for white, as WCAG
// defines it. It ignores transparency.
func relativeLuminance(t *testing.T, colour string) float64 {
	t.Helper()
	var channels [3]float64
	switch {
	case colour == "white":
		return 1
	case colour == "black":
		return 0
	case strings.HasPrefix(colour, "#"):
		digits := colour[1:]
		if len(digits) == 3 {
			digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
		}
		value, err := strconv.ParseUint(digits, 16, 24)
		if err != nil || len(digits) != 6 {
			t.Fatalf("cannot read the colour %q", colour)
		}
		channels = [3]float64{float64(value >> 16), float64(value >> 8 & 0xff), float64(value & 0xff)}
	default:
		_, list, _ := strings.Cut(strings.TrimSuffix(colour, ")"), "(")
		parts := strings.Split(list, ",")
		if len(parts) < 3 {
			t.Fatalf("cannot read the colour %q", colour)
		}
		for index := range channels {
			value, err := strconv.ParseFloat(strings.TrimSpace(parts[index]), 64)
			if err != nil {
				t.Fatalf("cannot read the colour %q: %v", colour, err)
			}
			channels[index] = value
		}
	}
	for index, channel := range channels {
		if channel /= 255; channel <= .04045 {
			channels[index] = channel / 12.92
		} else {
			channels[index] = math.Pow((channel+.055)/1.055, 2.4)
		}
	}
	return .2126*channels[0] + .7152*channels[1] + .0722*channels[2]
}
