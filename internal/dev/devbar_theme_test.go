package dev

import (
	"fmt"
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
	devbarToken    = regexp.MustCompile(`(--mp-[a-z0-9-]+)\s*:\s*([^;]+);`)
	accentFill     = regexp.MustCompile(`--mp-accent-fill: color\(from var\(--mp-accent\) xyz calc\(x \* min\(1, ([0-9.]+) / y\)\) min\(y, ([0-9.]+)\) calc\(z \* min\(1, ([0-9.]+) / y\)\)\);`)
	accentText     = regexp.MustCompile(`--mp-accent-text: ([^;]+);`)
	accentShare    = regexp.MustCompile(`^color-mix\(in srgb, var\(--mp-accent\) ([0-9.]+)%, var\(--mp-text\)\)$`)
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

	tokens := map[string]map[string]string{":host": {}, light: {}}
	for _, rule := range styleRule.FindAllStringSubmatch(devbarCSS, -1) {
		for _, match := range devbarToken.FindAllStringSubmatch(rule[2], -1) {
			if values := tokens[strings.TrimSpace(rule[1])]; values != nil {
				values[match[1]] = match[2]
			}
		}
	}
	if len(tokens[":host"]) == 0 {
		t.Fatal("found no colour tokens at the top of devbar.css")
	}
	for token, value := range tokens[":host"] {
		if tokens[light][token] == "" && literalColour.MatchString(value) {
			t.Errorf("%s has no value for the light theme", token)
		}
	}
}

// Each project chooses its own accent colour, so the colour can be too light behind white text
// and too light or too dark for text. Text, icons and buttons need the tokens that are made
// from it.
func TestDevelopmentStylesCanBeReadWithEveryAccentColour(t *testing.T) {
	placeholders := false
	for _, rule := range styleRule.FindAllStringSubmatch(devbarCSS, -1) {
		selector := strings.Join(strings.Fields(rule[1]), " ")
		style := map[string]string{}
		for _, text := range strings.Split(rule[2], ";") {
			property, value, _ := strings.Cut(strings.TrimSpace(text), ":")
			style[property] = strings.TrimSpace(value)
		}
		if strings.Contains(style["color"], "var(--mp-accent)") {
			t.Errorf("%s has text or an icon in the accent colour, not in --mp-accent-text", selector)
		}
		if style["background"] == "var(--mp-accent)" && style["color"] != "" {
			t.Errorf("%s has text on the accent colour, not on --mp-accent-fill", selector)
		}
		placeholders = placeholders || selector == "::placeholder" && style["color"] == "var(--mp-faint)" && style["opacity"] == "1"
	}
	if !placeholders {
		t.Error("the hints in empty fields have the default colour of the browser")
	}

	limits := accentFill.FindStringSubmatch(devbarCSS)
	if limits == nil {
		t.Fatal("no rule makes --mp-accent-fill darker than an accent colour that is too light")
	}
	for _, text := range limits[1:] {
		limit, err := strconv.ParseFloat(text, 64)
		if err != nil {
			t.Fatal(err)
		}
		if contrast := 1.05 / (limit + .05); contrast < 4.5 {
			t.Errorf("white text on --mp-accent-fill can have a contrast of %.2f, less than 4.5", contrast)
		}
	}
}

// A project can set the colours of development mode in its own styles, for example to keep it
// dark on a light site. Text in the accent colour has to fit those colours, not the colours of
// the site.
func TestAccentTextFollowsTheColoursOfDevelopmentMode(t *testing.T) {
	definitions := accentText.FindAllStringSubmatch(devbarCSS, -1)
	if len(definitions) == 0 {
		t.Fatal("devbar.css does not define --mp-accent-text")
	}
	for _, definition := range definitions {
		share := accentShare.FindStringSubmatch(definition[1])
		if share == nil {
			t.Errorf("--mp-accent-text is still %q when a project sets --mp-accent and --mp-text", definition[1])
			continue
		}
		percent, err := strconv.ParseFloat(share[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		// The most difficult accent colour is white in the light theme and black in the dark theme.
		for _, theme := range []struct {
			name        string
			accent      float64
			text        [3]float64
			backgrounds []string
		}{
			{"light", 255, [3]float64{23, 26, 33}, []string{"#ffffff", "#f7f8fa", "#eef1f5"}},
			{"dark", 0, [3]float64{238, 243, 250}, []string{"#0b111b", "#111a27", "#172231"}},
		} {
			mixed := theme.text
			for index := range mixed {
				mixed[index] += (theme.accent - mixed[index]) * percent / 100
			}
			text := relativeLuminance(t, fmt.Sprintf("rgb(%f, %f, %f)", mixed[0], mixed[1], mixed[2]))
			for _, colour := range theme.backgrounds {
				background := relativeLuminance(t, colour)
				if contrast := (max(text, background) + .05) / (min(text, background) + .05); contrast < 4.5 {
					t.Errorf("in the %s theme, --mp-accent-text can have a contrast of %.2f on %s, less than 4.5", theme.name, contrast, colour)
				}
			}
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
