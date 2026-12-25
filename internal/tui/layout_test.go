package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestAdaptiveLayoutVisibility(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {4, 5}, {12, 2}, {20, 8}, {40, 14}, {80, 24}, {109, 24}, {110, 14}, {120, 24}, {180, 40}} {
		for _, state := range []string{"skills", "empty", "search", "path", "workflow", "review", "home"} {
			t.Run(fmt.Sprintf("%s/%dx%d", state, size[0], size[1]), func(t *testing.T) {
				m, _ := workflowModel(t)
				m.width, m.height, m.page = size[0], size[1], skillsPage
				m.searches = map[string]string{}
				for _, item := range m.catalog.Skills {
					m.expanded[item.Category] = true
				}
				m.cursor = len(m.skillRows()) - 1
				switch state {
				case "empty":
					m.searches[m.provider()] = "no matching skill"
					m.cursor = 0
				case "search":
					m.editingSearch, m.searchProvider = true, m.provider()
					m.searches[m.provider()] = strings.Repeat("日本語", 40)
				case "path":
					m.page, m.editingPath = settingsPage, true
					m.outputPath = strings.Repeat("/日本語", 40)
					m.pathCursor = len([]rune(m.outputPath))
				case "workflow":
					m.page, m.workflowOpen, m.workflowStepIndex = workflowsPage, true, 2
				case "review":
					m.preview.Operations = []operation{{Provider: "codex", Name: "fixture", Action: "install"}}
					m.setReviewDialogs(m.confirmations())
				case "home":
					m.page, m.cursor = homePage, 0
				}
				view := ansi.Strip(m.View().Content)
				rows := strings.Split(view, "\n")
				if len(rows) > m.height {
					t.Fatalf("height overflow:\n%s", view)
				}
				for _, row := range rows {
					if ansi.StringWidth(row) > m.width {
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
				if state == "workflow" && !strings.Contains(view, m.workflowEntries()[2].step.skill) {
					t.Fatalf("selected workflow step hidden:\n%s", view)
				}
			})
		}
	}
}

func TestResizeClampsIndependentScrolls(t *testing.T) {
	for _, state := range []string{"skills", "workflow", "review", "help"} {
		t.Run(state, func(t *testing.T) {
			m, _ := workflowModel(t)
			m.page = skillsPage
			m.cursor = 1
			switch state {
			case "workflow":
				m.page, m.workflowOpen = workflowsPage, true
			case "review":
				m.preview.Operations = []operation{{Provider: "codex", Name: "fixture", Action: "install"}}
				m.setReviewDialogs(m.confirmations())
			case "help":
				m.showOverlay(helpOverlay)
			}
			m.descriptionScroll, m.workflowScroll, m.reviewScroll, m.scroll = 10000, 10000, 10000, 10000
			for _, size := range [][2]int{{20, 8}, {180, 40}, {40, 14}} {
				cursor := m.cursor
				next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				m = next.(model)
				if m.cursor != cursor {
					t.Fatal("resize changed selection")
				}
				before := m
				m.clampLayoutScroll()
				if m.descriptionScroll != before.descriptionScroll || m.workflowScroll != before.workflowScroll || m.reviewScroll != before.reviewScroll || m.scroll != before.scroll {
					t.Fatal("resize left scrolling outside its bounds")
				}
				var offset int
				switch state {
				case "skills":
					offset = m.descriptionScroll
				case "workflow":
					offset = m.workflowScroll
				case "review":
					offset = m.reviewScroll
				case "help":
					offset = m.scroll
				}
				if offset >= 10000 {
					t.Fatal("resize did not clamp scroll")
				}
			}
		})
	}
}

func TestPaneAllocationKeepsBothRegions(t *testing.T) {
	for _, kind := range []paneKind{skillsPane, workflowPane} {
		for _, width := range []int{20, 40, 80, 89, 90, 99, 100, 180} {
			for height := 2; height <= 20; height++ {
				p := allocatePanes(width, height, kind)
				if p.listHeight < 1 || p.previewHeight < 1 {
					t.Fatalf("missing pane at %dx%d: %+v", width, height, p)
				}
			}
		}
	}
}

func TestCompactFiltersRetainAgentLabels(t *testing.T) {
	for _, size := range [][2]int{{20, 8}, {40, 14}, {80, 24}, {110, 14}} {
		m, _ := workflowModel(t)
		m.width, m.height, m.page = size[0], size[1], skillsPage
		m.draft.Providers = []string{"codex", "claude"}
		m.searches = map[string]string{"codex": "plan", "claude": "review"}
		view := ansi.Strip(m.View().Content)
		for _, label := range []string{"Codex", "Claude Code"} {
			if !strings.Contains(view, label) {
				t.Fatalf("agent filter label %q hidden at %v:\n%s", label, size, view)
			}
		}
		for _, field := range m.filterRows(m.layout().bodyWidth) {
			if strings.Contains(ansi.Strip(field), "│") {
				t.Fatal("browsing filter contains an input cursor")
			}
		}
	}
}

func TestCompactEmptyReviewOmitsConfirmation(t *testing.T) {
	m, _ := readyModel(t, false)
	m.width, m.height = 12, 8
	m.preview.Desired = clone(m.saved)
	m.setReviewDialogs(m.confirmations())
	if strings.Contains(m.View().Content, "[y/N]") {
		t.Fatal("empty review advertises confirmation")
	}
}
