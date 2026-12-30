package content

import (
	"reflect"
	"strings"
	"testing"
)

func TestStructureRendererKeepsHeadingsWithoutDiagrams(t *testing.T) {
	source := []byte("# Title\n\n## Before\n\n```d2\na -> b\n```\n\n## After\n")
	full, _, err := NewRenderer().ParseBytes("page.md", "en", source)
	if err != nil {
		t.Fatal(err)
	}
	structure, _, err := NewStructureRenderer().ParseBytes("page.md", "en", source)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(full.Headings, structure.Headings) {
		t.Fatalf("headings differ: %v and %v", full.Headings, structure.Headings)
	}
	if !strings.Contains(full.HTML, "mpress-diagram-d2") || strings.Contains(structure.HTML, "mpress-diagram-d2") {
		t.Fatal("only the full renderer should lay out diagrams")
	}
}
