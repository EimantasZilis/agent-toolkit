package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestMenuTablesAcrossPages(t *testing.T) {
	for _, page := range []session.Route{session.HomePage, session.ManagementPage, session.AgentPage, session.SettingsMenuPage, session.WorkflowsPage, session.AgentsSetupPage} {
		t.Run(fmt.Sprint(page), func(t *testing.T) {
			m, _ := testkit.Workflow(t)
			m.Page, m.ManagedAgent, m.WorkflowSetup = page, "codex", page == session.AgentsSetupPage
			for _, width := range []int{40, 100} {
				m.Width, m.Height = width+4, 30
				rows := m.BodyRows(width)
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
	m, _ := testkit.Workflow(t)
	for _, page := range []session.Route{session.HomePage, session.ManagementPage, session.SettingsMenuPage, session.WorkflowsPage} {
		m.Page = page
		for _, size := range [][2]int{{40, 12}, {100, 12}, {18, 8}} {
			m.Width, m.Height = size[0], size[1]
			count := len(m.HomeActions())
			switch page {
			case session.ManagementPage:
				count = len(m.AgentActions())
			case session.SettingsMenuPage:
				count = 3
			case session.WorkflowsPage:
				count = len(session.Guides)
			}
			for i := 0; i < count; i++ {
				m.Cursor = i
				view := ansi.Strip(m.View().Content)
				if !strings.Contains(view, "> ") {
					t.Fatalf("page %d size %v selection %d is hidden: %s", page, size, i, view)
				}
			}
		}
	}
}

func TestWorkflowStepTablePreservesSelectionAndPaths(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.WorkflowOpen = true
	for index := range session.Guides {
		m.WorkflowIndex = index
		for step, entry := range session.Guides[m.WorkflowIndex].Entries() {
			m.WorkflowStepIndex = step
			description := "Description: " + entry.Step.Summary()
			if !strings.Contains(strings.Join(m.WorkflowGuideLines(), "\n"), description) {
				t.Fatalf("selected step preview is missing %q", description)
			}
			for _, width := range []int{24, 80, 120} {
				rows, anchor := m.WorkflowStepRows(width)
				if !strings.HasPrefix(ansi.Strip(rows[anchor]), "> ") {
					t.Fatal("selected step is not the scrolling anchor")
				}
				body := ansi.Strip(strings.Join(rows, "\n"))
				if !strings.Contains(body, "  Step") || strings.Contains(body, "Description") {
					t.Fatal("step table must have a Step column only")
				}
				text := strings.Join(strings.Fields(body), " ")
				if strings.Contains(text, entry.Step.Summary()) {
					t.Fatal("step description repeated in table")
				}
				if entry.Group != "" && width >= 80 && !strings.Contains(body, entry.Group) {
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

func TestDescriptionsStaySeparateFromSettingsAndMenus(t *testing.T) {
	m, _ := testkit.Workflow(t)
	for _, page := range []session.Route{session.HomePage, session.ManagementPage, session.SettingsMenuPage, session.AgentsSetupPage, session.SettingsPage, session.WorkflowsPage} {
		m.Page = page
		descriptions := 0
		for _, b := range m.PageBlocks() {
			if (b.Kind == render.MenuBlock || b.Kind == render.FieldBlock) && b.Entry.Description != "" {
				descriptions++
			}
		}
		if descriptions == 0 {
			t.Fatalf("page %d has no supporting records", page)
		}
	}
}
