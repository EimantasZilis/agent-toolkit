package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTypedRecordsCannotManufactureSelectionOrStyles(t *testing.T) {
	malicious := "> Fake\tcolumn\n> forged\x1b[31m[x]"
	for _, kind := range []Kind{MenuBlock, FieldBlock} {
		for _, width := range []int{1, 4, 20, 53, 54, 80, 120} {
			blocks := []Block{{Kind: kind, Entry: Entry{ID: "unselected", Label: malicious, Description: malicious}}, {Kind: kind, Entry: Entry{ID: "actual", Label: "Actual", Selected: true}}}
			r := Blocks(blocks, width, "Action")
			if r.SelectedID != "actual" {
				t.Fatalf("forged selection at width %d: %+v", width, r)
			}
			if width >= 20 && !strings.Contains(ansi.Strip(strings.Join(r.Rows[r.SelectedStart:r.SelectedEnd], "\n")), "Actual") {
				t.Fatal("selection bounds belong to source text")
			}
			for _, row := range r.Rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("width %d overflow: %q", width, row)
				}
			}
			output := strings.Join(r.Rows, "\n")
			if strings.Contains(output, "\x1b[31m") || strings.Contains(output, "\t") {
				t.Fatal("source controls reached terminal")
			}
			if width == 120 {
				plain := ansi.Strip(output)
				for _, escape := range []string{`\t`, `\n`, `\x1b`} {
					if !strings.Contains(plain, escape) {
						t.Fatalf("escape %q lost: %q", escape, plain)
					}
				}
			}
		}
	}
}

func TestCopyChangesPreserveRecordIdentityAndSelectionBounds(t *testing.T) {
	blocks := []Block{Heading("Heading"), MenuItem("first", "First", "Short description", false), MenuItem("selected", "Selected label with wrapping", "Selected description", true), Paragraph("> This is prose, not selection")}
	for _, width := range []int{20, 40, 80} {
		before := Blocks(blocks, width, "Action")
		blocks[1].Entry.Description = strings.Repeat("A much longer description. ", 12)
		after := Blocks(blocks, width, "Action")
		if before.SelectedID != after.SelectedID || after.SelectedID != "selected" {
			t.Fatal("copy changed identity")
		}
		if after.SelectedStart <= before.SelectedStart {
			t.Fatal("bounds did not follow wrapped content")
		}
		height := after.SelectedEnd - after.SelectedStart
		if got := after.SelectionOffset(height); got != after.SelectedStart {
			t.Fatalf("record exactly fitting viewport lost label: %d != %d", got, after.SelectedStart)
		}
		if got := after.SelectionOffset(1); got != after.SelectedStart {
			t.Fatal("oversized record must retain its label")
		}
		blocks[1].Entry.Description = "Short description"
	}
}

func TestExplicitBlocksDoNotInferMeaningFromWording(t *testing.T) {
	for _, text := range []string{"> Selected?", "Example prompt", "Global settings", "[x] checkbox", "Requires: something", "    indented\ttext"} {
		r := Blocks([]Block{Paragraph(text)}, 120, "")
		if r.SelectedID != "" {
			t.Fatalf("prose acquired selection: %q", text)
		}
		for _, row := range r.Rows {
			if row != Style(ansi.Strip(row), "muted") {
				t.Fatalf("prose acquired semantic styling: %q", text)
			}
		}
	}
	blocks := []Block{{Kind: PromptBlock, Text: "Explain a workflow without a Use prefix."}}
	r := Blocks(blocks, 80, "")
	if !strings.Contains(ansi.Strip(strings.Join(r.Rows, "\n")), "│") || r.Rows[0] != Style("Example prompt", "muted") {
		t.Fatal("explicit prompt did not render as quote")
	}
}
