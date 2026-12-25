package tui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestDescriptionWrappingRetainsIndentAndMutedStyle(t *testing.T) {
	m, _ := readyModel(t, false)
	rows := m.renderContent([]contentBlock{{text: "A useful menu description that wraps.", indent: 4}}, 20, "").rows
	want := []string{"    A useful menu", "    description that", "    wraps."}
	if len(rows) != len(want) {
		t.Fatalf("unexpected wrapped description: %v", rows)
	}
	for i, row := range rows {
		if row != m.style(want[i], "muted") {
			t.Fatalf("row %d lost indentation or style: %q", i, row)
		}
	}
	for _, width := range []int{1, 4, 12, 40} {
		for _, row := range m.renderContent([]contentBlock{{text: "A longer nested description.", indent: 6}}, width, "").rows {
			if ansi.StringWidth(row) > width {
				t.Fatalf("description exceeds width %d", width)
			}
		}
	}
}

func TestDescriptionsStaySeparateFromSettingsAndMenus(t *testing.T) {
	m, _ := workflowModel(t)
	for _, page := range []route{homePage, managementPage, settingsMenuPage, agentsSetupPage, settingsPage, workflowsPage} {
		m.page = page
		descriptions := 0
		for _, b := range m.pageBlocks() {
			if (b.kind == menuBlock || b.kind == fieldBlock) && b.entry.description != "" {
				descriptions++
			}
		}
		if descriptions == 0 {
			t.Fatalf("page %d has no supporting records", page)
		}
	}
}

func TestInteractiveNestedRowsRemainSelectable(t *testing.T) {
	m, _ := readyModel(t, false)
	for _, label := range []string{"[x] commit-message", "[ ] Coding guidance", "[-] category", "Path: /output"} {
		r := m.renderContent([]contentBlock{{kind: fieldBlock, entry: menuEntry{id: "field", label: label, selected: true}}}, 40, "")
		if r.selectedID != "field" || !strings.Contains(ansi.Strip(r.rows[r.selectedStart]), label) {
			t.Fatalf("field lost selection: %+v", r)
		}
	}
}
