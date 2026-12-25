package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestMenuTableColumnsAndFocus(t *testing.T) {
	m, _ := readyModel(t, false)
	blocks := []contentBlock{heading("Menu"), paragraph(""), menuItem("short", "Short", "First description.", true), menuItem("long", "Longer action", "Second description.", false)}
	rows := m.renderContent(blocks, 80, "Action").rows
	plain := strings.Split(ansi.Strip(strings.Join(rows, "\n")), "\n")
	first := strings.Index(plain[4], "First description.")
	second := strings.Index(plain[5], "Second description.")
	if first < 0 || first != second || first != strings.Index(plain[2], "Description") {
		t.Fatalf("table columns do not align: %q", plain)
	}
	if !strings.Contains(rows[4], m.style("First description.", "muted")) ||
		!strings.HasPrefix(rows[4], m.style(padLine("> Short", first-2), "selected")) ||
		!strings.HasPrefix(rows[5], m.style("  Longer action   ", "value")) {
		t.Fatalf("table lost label/description roles: %q", rows)
	}
	blocks[2].entry.selected, blocks[3].entry.selected = false, true
	moved := m.renderContent(blocks, 80, "Action").rows
	if len(moved) != len(rows) || strings.Index(ansi.Strip(moved[4]), "First") != first ||
		strings.Index(ansi.Strip(moved[5]), "Second") != second {
		t.Fatal("moving focus changed the table layout")
	}
}

func TestMenuTableWrappingAndEscaping(t *testing.T) {
	m, _ := readyModel(t, false)
	for _, width := range []int{1, 4, 20, 53, 54, 80, 120} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			rows := m.renderContent([]contentBlock{menuItem("long", "Long 界界 label that wraps across lines", "A description with averylongunbrokenwordthatmustwrap and terminal \x1b[31m bytes.", true)}, width, "Action").rows
			for _, row := range rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("row exceeds width %d: %q", width, row)
				}
			}
			if strings.Contains(strings.Join(rows, "\n"), "\x1b[31m") {
				t.Fatal("description injected terminal styles")
			}
			if width >= 20 && width < 54 {
				found := false
				for _, row := range rows {
					plain := ansi.Strip(row)
					if strings.HasPrefix(plain, "    A description") && row == m.style(plain, "muted") {
						found = true
					}
				}
				if !found {
					t.Fatal("stacked description lost its indentation or muted style")
				}
			}
		})
	}
}

func TestMenuTablesAcrossPages(t *testing.T) {
	for _, page := range []route{homePage, managementPage, agentPage, settingsMenuPage, workflowsPage, agentsSetupPage} {
		t.Run(fmt.Sprint(page), func(t *testing.T) {
			m, _ := workflowModel(t)
			m.page, m.managedAgent, m.workflowSetup = page, "codex", page == agentsSetupPage
			for _, width := range []int{40, 100} {
				m.width, m.height = width+4, 30
				rows := m.bodyRows(width)
				body := ansi.Strip(strings.Join(rows, "\n"))
				if !strings.Contains(body, "Description") || !strings.Contains(body, strings.Repeat("─", width)) {
					t.Fatalf("page %d width %d is missing its table header: %s", page, width, body)
				}
				for _, row := range rows {
					if ansi.StringWidth(row) > width {
						t.Fatalf("page %d row exceeds width %d: %q", page, width, row)
					}
				}
			}
		})
	}
}

func TestMenuTableSelectionRemainsVisible(t *testing.T) {
	m, _ := workflowModel(t)
	for _, page := range []route{homePage, managementPage, settingsMenuPage, workflowsPage} {
		m.page = page
		for _, size := range [][2]int{{40, 12}, {100, 12}, {18, 8}} {
			m.width, m.height = size[0], size[1]
			count := len(m.homeActions())
			switch page {
			case managementPage:
				count = len(m.agentActions())
			case settingsMenuPage:
				count = 3
			case workflowsPage:
				count = len(workflows)
			}
			for i := 0; i < count; i++ {
				m.cursor = i
				view := ansi.Strip(m.View().Content)
				if !strings.Contains(view, "> ") {
					t.Fatalf("page %d size %v selection %d is hidden: %s", page, size, i, view)
				}
			}
		}
	}
}

func TestMenuTableKeepsTabsInProseVisible(t *testing.T) {
	m, _ := readyModel(t, false)
	for _, line := range []string{"/checkout/with\ta tab", "\tstatus", "    indented\tdescription"} {
		rows := m.renderContent([]contentBlock{paragraph(line)}, 100, "Action").rows
		if len(rows) != 1 || !strings.Contains(ansi.Strip(rows[0]), `\t`) {
			t.Fatalf("prose tab was mistaken for a table column: %q", rows)
		}
	}
}

func TestWorkflowStepTablePreservesSelectionAndPaths(t *testing.T) {
	m, _ := workflowModel(t)
	m.workflowOpen = true
	for index := range workflows {
		m.workflowIndex = index
		for step, entry := range m.workflowEntries() {
			m.workflowStepIndex = step
			for _, width := range []int{24, 80, 120} {
				rows, anchor := m.workflowStepRows(width)
				if !strings.HasPrefix(ansi.Strip(rows[anchor]), "> ") {
					t.Fatal("selected step is not the scrolling anchor")
				}
				body := ansi.Strip(strings.Join(rows, "\n"))
				if !strings.Contains(body, "  Step") || !strings.Contains(body, "Description") {
					t.Fatal("step table must label its Step and Description columns")
				}
				text := strings.Join(strings.Fields(body), " ")
				if !strings.Contains(text, stepSummary(entry.step)) {
					t.Fatal("step description missing from table")
				}
				if entry.group != "" && width >= 80 && !strings.Contains(body, entry.group) {
					t.Fatal("step table lost its alternative path")
				}
				for _, row := range rows {
					if ansi.StringWidth(row) > width {
						t.Fatalf("step row exceeds width %d: %q", width, row)
					}
				}
			}
		}
	}
}
