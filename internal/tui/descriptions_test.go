package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestDescriptionWrappingRetainsIndentAndMutedStyle(t *testing.T) {
	m, _ := readyModel(t, false)
	rows, ok := m.descriptionRows("    A useful menu description that wraps.", 20)
	want := []string{"    A useful menu", "    description that", "    wraps."}
	if !ok || len(rows) != len(want) {
		t.Fatalf("unexpected wrapped description: %v", rows)
	}
	for i, row := range rows {
		if row != m.style(want[i], "muted") {
			t.Fatalf("row %d lost indentation or muted styling: %q", i, row)
		}
	}
	for _, width := range []int{1, 4, 12, 40} {
		rows, _ := m.descriptionRows("      A longer nested description.", width)
		for _, row := range rows {
			if ansi.StringWidth(row) > width {
				t.Fatalf("description exceeds width %d", width)
			}
		}
	}
}

func TestDescriptionsStaySeparateFromSettingsAndMenus(t *testing.T) {
	m, _ := workflowModel(t)
	for _, page := range []int{homePage, managementPage, settingsMenuPage, 0, 2, workflowsPage} {
		m.page = route(page)
		lines := m.viewLines()
		if page == workflowsPage {
			lines = m.workflowNavigationLines()
		}
		descriptions := 0
		for i, line := range lines {
			if label, description, ok := strings.Cut(line, "\t"); ok &&
				(strings.HasPrefix(label, "> ") || strings.HasPrefix(label, "  ")) && description != "" {
				descriptions++
				continue
			}
			if page == 2 || page == int(agentsSetupPage) {
				if _, ok := m.guidanceTableRows(line, 40); ok {
					descriptions++
					continue
				}
			}
			if !strings.HasPrefix(line, "    ") {
				continue
			}
			if _, ok := m.descriptionRows(line, 40); !ok {
				continue
			}
			descriptions++
			if i == 0 || strings.TrimSpace(lines[i-1]) == "" {
				t.Fatalf("page %d has a detached description: %q", page, line)
			}
		}
		if descriptions == 0 {
			t.Fatalf("page %d has no supporting descriptions", page)
		}
	}
}

func TestInteractiveNestedRowsRemainSelectable(t *testing.T) {
	m, _ := readyModel(t, false)
	for _, line := range []string{"    [x] commit-message", "    [ ] Coding guidance", "    [-] category", "      Path: /output"} {
		if _, ok := m.descriptionRows(line, 40); ok {
			t.Fatalf("interactive row treated as description: %q", line)
		}
	}
}
