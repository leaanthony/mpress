package content

import (
	"strings"
	"testing"
)

func TestPairImages(t *testing.T) {
	source := "# Screens\n\n" + `![Sign **in** & go](/images/ui.pair?v=3&x=1#sign%20in "Login")

@image{src="/images/ui.pair" name="0" mode="sepia" alt="A & B" expand}

![First](/images/UI.PAIR)

![Normal](/images/ordinary.png?file=ui.pair)

[Download](/images/ui.pair)

<img src="/images/ui.pair" alt="Later" loading="lazy">
`
	p, diags, err := NewRenderer().Parse("index.md", "en", source)
	if err != nil || len(diags) != 0 {
		t.Fatalf("%v %v", err, diags)
	}
	for _, want := range []string{
		`<pair-image src="/images/ui.pair?v=3&amp;x=1"`,
		`title="Login"`,
		`name="sign in"`,
		`>Sign in &amp; go</pair-image>`,
		`class="mpress-image-expand"`,
		`name="0" mode="sepia"`,
		`>A &amp; B</pair-image>`,
		`<pair-image src="/images/ui.pair" alt="Later" loading="lazy">`,
		`<pair-image src="/images/UI.PAIR" alt="First">`,
		`<img src="/images/ordinary.png?file=ui.pair" alt="Normal">`,
		`href="/images/ui.pair"`,
	} {
		if !strings.Contains(p.HTML, want) {
			t.Errorf("missing %q in %s", want, p.HTML)
		}
	}
}

func TestPairImagesPreserveLiteralsAndEscapeSelectors(t *testing.T) {
	for _, body := range []string{
		`<script>const s = '<img src="a.pair">';</script>`,
		`<!-- <pair-image src="a.pair"></pair-image> -->`,
		`<img src="a.png?example=a.pair">`,
		`<a href="a.pair">a.pair</a>`,
		`<pre>&lt;img src="a.pair"&gt;</pre>`,
	} {
		if got, used := pairImages(body); used || got != body {
			t.Errorf("changed literal %q to %q (used=%t)", body, got, used)
		}
	}
	got, used := pairImages(`<img src="/test.PaIr#%22%3E%3Cscript%3E" alt="&lt;example&gt;"/>`)
	if !used || strings.Contains(got, "<script>") || !strings.Contains(got, `>&lt;example&gt;</pair-image>`) {
		t.Fatalf("unsafe result %s", got)
	}
	raw := `<pair-image src="/ui.pair" mode="dark">Custom fallback</pair-image>`
	if got, used := pairImages(raw); !used || got != raw {
		t.Fatalf("unexpected custom element %s (used=%t)", got, used)
	}
}
