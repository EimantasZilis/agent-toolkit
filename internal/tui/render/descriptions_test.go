package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestDescriptionWrappingRetainsIndentAndMutedStyle(t *testing.T) {
	rows := Blocks([]Block{{Text: "A useful menu description that wraps.", Indent: 4}}, 20, "").Rows
	want := []string{"    A useful menu", "    description that", "    wraps."}
	if len(rows) != len(want) {
		t.Fatalf("unexpected wrapped description: %v", rows)
	}
	for i, row := range rows {
		if row != Style(want[i], "muted") {
			t.Fatalf("row %d lost indentation or style: %q", i, row)
		}
	}
	for _, width := range []int{1, 4, 12, 40} {
		for _, row := range Blocks([]Block{{Text: "A longer nested description.", Indent: 6}}, width, "").Rows {
			if ansi.StringWidth(row) > width {
				t.Fatalf("description exceeds width %d", width)
			}
		}
	}
}

func TestInteractiveNestedRowsRemainSelectable(t *testing.T) {
	for _, label := range []string{"[x] commit-message", "[ ] Coding guidance", "[-] category", "Path: /output"} {
		r := Blocks([]Block{{Kind: FieldBlock, Entry: Entry{ID: "field", Label: label, Selected: true}}}, 40, "")
		if r.SelectedID != "field" || !strings.Contains(ansi.Strip(r.Rows[r.SelectedStart]), label) {
			t.Fatalf("field lost selection: %+v", r)
		}
	}
}
