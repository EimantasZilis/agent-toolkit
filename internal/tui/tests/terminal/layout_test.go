package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestAdaptiveLayoutVisibility(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {4, 5}, {12, 2}, {20, 8}, {40, 14}, {80, 24}, {109, 24}, {110, 14}, {120, 24}, {180, 40}} {
		for _, state := range []string{"skills", "empty", "search", "path", "workflow", "review", "home"} {
			t.Run(fmt.Sprintf("%s/%dx%d", state, size[0], size[1]), func(t *testing.T) {
				m, _ := testkit.Workflow(t)
				m.Width, m.Height, m.Page = size[0], size[1], session.SkillsPage
				m.Searches = map[string]string{}
				for _, item := range m.Catalog {
					m.Expanded[item.Category] = true
				}
				m.Cursor = len(m.SkillRows()) - 1
				switch state {
				case "empty":
					m.Searches[m.Provider()] = "no matching skill"
					m.Cursor = 0
				case "search":
					m.EditingSearch, m.SearchProvider = true, m.Provider()
					m.Searches[m.Provider()] = strings.Repeat("日本語", 40)
				case "path":
					m.Page, m.EditingPath = session.SettingsPage, true
					m.OutputPath = strings.Repeat("/日本語", 40)
					m.PathCursor = len([]rune(m.OutputPath))
				case "workflow":
					m.Page, m.WorkflowOpen, m.WorkflowStepIndex = session.WorkflowsPage, true, 2
				case "review":
					m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "install"}}
					m.SetReviewDialogs(m.Confirmations())
				case "home":
					m.Page, m.Cursor = session.HomePage, 0
				}
				view := ansi.Strip(m.View().Content)
				rows := strings.Split(view, "\n")
				if len(rows) > m.Height {
					t.Fatalf("height overflow:\n%s", view)
				}
				for _, row := range rows {
					if ansi.StringWidth(row) > m.Width {
						t.Fatalf("width overflow: %q", row)
					}
				}
				if size[0] < 20 || size[1] < 8 {
					return
				}
				if state == "review" {
					if !strings.Contains(view, "[y/N]") || !strings.Contains(view, "> fixture") {
						t.Fatalf("review selection or confirmation hidden:\n%s", view)
					}
				} else if state == "path" || state == "search" {
					label := "Output path:"
					if state == "search" {
						label = "Search skills:"
					}
					if !strings.Contains(view, label) || !strings.Contains(view, "│") {
						t.Fatalf("input hidden:\n%s", view)
					}
				} else if state != "empty" && !strings.Contains(view, "> ") {
					t.Fatalf("selection hidden:\n%s", view)
				}
				if state == "skills" || state == "empty" {
					if !strings.Contains(view, "Description") {
						t.Fatalf("preview hidden:\n%s", view)
					}
				}
				if state == "workflow" && !strings.Contains(view, session.Guides[m.WorkflowIndex].Entries()[2].Step.Skill) {
					t.Fatalf("selected workflow step hidden:\n%s", view)
				}
			})
		}
	}
}

func TestResizeClampsIndependentScrolls(t *testing.T) {
	for _, state := range []string{"skills", "workflow", "review", "help"} {
		t.Run(state, func(t *testing.T) {
			m, _ := testkit.Workflow(t)
			m.Page = session.SkillsPage
			m.Cursor = 1
			switch state {
			case "workflow":
				m.Page, m.WorkflowOpen = session.WorkflowsPage, true
			case "review":
				m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "install"}}
				m.SetReviewDialogs(m.Confirmations())
			case "help":
				m.ShowOverlay(session.HelpOverlay)
			}
			m.DescriptionScroll, m.WorkflowScroll, m.ReviewScroll, m.Scroll = 10000, 10000, 10000, 10000
			for _, size := range [][2]int{{20, 8}, {180, 40}, {40, 14}} {
				cursor := m.Cursor
				next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				m = next.(app.Model)
				if m.Cursor != cursor {
					t.Fatal("resize changed selection")
				}
				before := m
				m.ClampLayoutScroll()
				if m.DescriptionScroll != before.DescriptionScroll || m.WorkflowScroll != before.WorkflowScroll || m.ReviewScroll != before.ReviewScroll || m.Scroll != before.Scroll {
					t.Fatal("resize left scrolling outside its bounds")
				}
				var offset int
				switch state {
				case "skills":
					offset = m.DescriptionScroll
				case "workflow":
					offset = m.WorkflowScroll
				case "review":
					offset = m.ReviewScroll
				case "help":
					offset = m.Scroll
				}
				if offset >= 10000 {
					t.Fatal("resize did not clamp scroll")
				}
			}
		})
	}
}

func TestCompactFiltersRetainAgentLabels(t *testing.T) {
	for _, size := range [][2]int{{20, 8}, {40, 14}, {80, 24}, {110, 14}} {
		m, _ := testkit.Workflow(t)
		m.Width, m.Height, m.Page = size[0], size[1], session.SkillsPage
		m.Draft.Providers = []string{"codex", "claude"}
		m.Searches = map[string]string{"codex": "plan", "claude": "review"}
		view := ansi.Strip(m.View().Content)
		for _, label := range []string{"Codex", "Claude Code"} {
			if !strings.Contains(view, label) {
				t.Fatalf("agent filter label %q hidden at %v:\n%s", label, size, view)
			}
		}
		for _, field := range m.FilterRows(m.Layout().BodyWidth) {
			if strings.Contains(ansi.Strip(field), "│") {
				t.Fatal("browsing filter contains an input cursor")
			}
		}
	}
}

func TestCompactEmptyReviewOmitsConfirmation(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Width, m.Height = 12, 8
	m.Preview.Desired = session.CloneSettings(m.Saved)
	m.SetReviewDialogs(m.Confirmations())
	if strings.Contains(m.View().Content, "[y/N]") {
		t.Fatal("empty review advertises confirmation")
	}
}
