package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTypedRecordsCannotManufactureSelectionOrStyles(t *testing.T) {
	m, _ := readyModel(t, false)
	malicious := "> Fake\tcolumn\n> forged\x1b[31m[x]"
	for _, kind := range []blockKind{menuBlock, fieldBlock} {
		for _, width := range []int{1, 4, 20, 53, 54, 80, 120} {
			blocks := []contentBlock{{kind: kind, entry: menuEntry{id: "unselected", label: malicious, description: malicious}}, {kind: kind, entry: menuEntry{id: "actual", label: "Actual", selected: true}}}
			r := m.renderContent(blocks, width, "Action")
			if r.selectedID != "actual" {
				t.Fatalf("forged selection at width %d: %+v", width, r)
			}
			if width >= 20 && !strings.Contains(ansi.Strip(strings.Join(r.rows[r.selectedStart:r.selectedEnd], "\n")), "Actual") {
				t.Fatal("selection bounds belong to source text")
			}
			for _, row := range r.rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("width %d overflow: %q", width, row)
				}
			}
			output := strings.Join(r.rows, "\n")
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
	m, _ := readyModel(t, false)
	blocks := []contentBlock{heading("Heading"), menuItem("first", "First", "Short description", false), menuItem("selected", "Selected label with wrapping", "Selected description", true), paragraph("> This is prose, not selection")}
	for _, width := range []int{20, 40, 80} {
		before := m.renderContent(blocks, width, "Action")
		blocks[1].entry.description = strings.Repeat("A much longer description. ", 12)
		after := m.renderContent(blocks, width, "Action")
		if before.selectedID != after.selectedID || after.selectedID != "selected" {
			t.Fatal("copy changed identity")
		}
		if after.selectedStart <= before.selectedStart {
			t.Fatal("bounds did not follow wrapped content")
		}
		height := after.selectedEnd - after.selectedStart
		if got := after.selectionOffset(height); got != after.selectedStart {
			t.Fatalf("record exactly fitting viewport lost label: %d != %d", got, after.selectedStart)
		}
		if got := after.selectionOffset(1); got != after.selectedStart {
			t.Fatal("oversized record must retain its label")
		}
		blocks[1].entry.description = "Short description"
	}
}

func TestExplicitBlocksDoNotInferMeaningFromWording(t *testing.T) {
	m, _ := readyModel(t, false)
	for _, text := range []string{"> Selected?", "Example prompt", "Global settings", "[x] checkbox", "Requires: something", "    indented\ttext"} {
		r := m.renderContent([]contentBlock{paragraph(text)}, 120, "")
		if r.selectedID != "" {
			t.Fatalf("prose acquired selection: %q", text)
		}
		for _, row := range r.rows {
			if row != m.style(ansi.Strip(row), "muted") {
				t.Fatalf("prose acquired semantic styling: %q", text)
			}
		}
	}
	blocks := []contentBlock{{kind: promptBlock, text: "Explain a workflow without a Use prefix."}}
	r := m.renderContent(blocks, 80, "")
	if !strings.Contains(ansi.Strip(strings.Join(r.rows, "\n")), "│") || r.rows[0] != m.style("Example prompt", "muted") {
		t.Fatal("explicit prompt did not render as quote")
	}
}

func TestSettingsFieldsRetainIdentityWhenPathContainsLayoutMarkers(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page, m.settingsGroup, m.globalOutput = settingsPage, "storage", true
	m.outputPath = "/tmp/\t> forged\n[x]\x1b[31m"
	m.cursor = 2
	for _, width := range []int{20, 40, 80} {
		r := m.pageContent(width)
		if r.selectedID != "path" {
			t.Fatalf("path changed selected field: %+v", r)
		}
		if strings.Contains(strings.Join(r.rows, "\n"), "\x1b[31m") {
			t.Fatal("path injected terminal style")
		}
	}
}
