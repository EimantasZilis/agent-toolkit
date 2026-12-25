package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestQuitShownAcrossViews(t *testing.T) {
	for _, state := range []string{"home", "skills", "catalog", "settings", "agents", "review", "management", "agent", "workflows", "guide", "help", "error", "conflict", "dialog", "unsaved", "refresh", "loading", "busy", "search", "path"} {
		for _, width := range []int{12, 40, 120} {
			t.Run(fmt.Sprintf("%s/%d", state, width), func(t *testing.T) {
				m, _ := readyModel(t, false)
				m.width, m.height, m.page = width, 24, homePage
				switch state {
				case "skills", "catalog", "search":
					m.page = skillsPage
					m.catalogOnly = state == "catalog"
					m.editingSearch, m.searchProvider = state == "search", "codex"
				case "settings", "path":
					m.page, m.editingPath = settingsPage, state == "path"
				case "agents":
					m.page, m.wizard = agentsSetupPage, true
				case "review":
					m.page, m.wizard = setupReviewPage, true
				case "management":
					m.page = managementPage
				case "agent":
					m.page = agentPage
				case "workflows", "guide":
					m.page, m.workflowOpen = workflowsPage, state == "guide"
				case "help":
					m.setOverlayFlag(helpOverlay, true)
				case "error":
					m.setOverlayFlag(errorOverlay, true)
				case "conflict":
					m.setOverlayFlag(conflictOverlay, true)
				case "dialog":
					m.setReviewDialogs([]dialog{{text: "Apply changes?"}})
				case "unsaved", "refresh":
					m.refreshPending = state == "refresh"
					m.setOverlayFlag(unsavedOverlayKind, true)
				case "loading":
					m.loaded = false
				case "busy":
					m.setWorking(true)
				}
				if view := ansi.Strip(m.View().Content); !strings.Contains(view, "q Quit") {
					t.Fatalf("quit missing:\n%s", view)
				}
			})
		}
	}
}

func TestQuitFromHelpAndReview(t *testing.T) {
	for _, review := range []bool{false, true} {
		m, _ := readyModel(t, false)
		m.setOverlayFlag(helpOverlay, !review)
		if review {
			m.setReviewDialogs([]dialog{{text: "Apply changes?"}})
		}
		m, cmd := press(m, "q")
		if cmd == nil {
			t.Fatal("quit ignored")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("quit did not exit")
		}
	}
}

func TestQuitWaitsForActiveOperation(t *testing.T) {
	m, _ := readyModel(t, false)
	m.setWorking(true)
	m, cmd := press(m, "q")
	if cmd != nil || !m.working() || !m.quitAfter {
		t.Fatal("quit did not wait for active operation")
	}
	_, cmd = m.Update(resultMsg{})
	if cmd == nil {
		t.Fatal("operation completion did not quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("operation completion did not exit")
	}
}

func TestWorkflowOmitsPreviewScrollHint(t *testing.T) {
	for _, configured := range []bool{false, true} {
		for _, help := range []bool{false, true} {
			m, _ := readyModel(t, false)
			m.page, m.workflowOpen = workflowsPage, true
			m.setOverlayFlag(helpOverlay, help)
			m.width, m.height = 120, 80
			if !configured {
				m.saved.Providers = nil
			}
			view := m.View().Content
			for _, hint := range []string{"scroll the guide preview", "scroll preview", "PgUp/PgDn scroll"} {
				if strings.Contains(view, hint) {
					t.Fatalf("workflow shows %q", hint)
				}
			}
		}
	}
}

func TestBackShortcuts(t *testing.T) {
	for _, key := range []string{"backspace", "esc"} {
		for _, tc := range []struct {
			name       string
			page, want int
			wizard     bool
			installed  bool
			quit       bool
		}{
			{"settings", 3, 1, false, true, false},
			{"configure menu", -1, homePage, false, true, false},
			{"management menu", managementPage, settingsMenuPage, false, true, false},
			{"setup menu", -1, homePage, false, false, false},
			{"wizard page", 3, 1, true, false, false},
			{"wizard start", agentsSetupPage, homePage, true, false, false},
		} {
			t.Run(key+"/"+tc.name, func(t *testing.T) {
				m, b := readyModel(t, tc.wizard)
				m.page, m.status.Installed = route(tc.page), tc.installed
				m, cmd := press(m, key)
				if m.page != route(tc.want) || (cmd != nil) != tc.quit || m.overlay == unsavedOverlayKind || len(b.calls) != 0 {
					t.Fatalf("page=%d quit=%t unsaved=%t calls=%v", m.page, cmd != nil, m.overlay == unsavedOverlayKind, b.calls)
				}
			})
		}
	}
}

func TestEscapeCancelsWithoutLosingDraft(t *testing.T) {
	for _, state := range []string{"unsaved", "conflict", "path", "busy"} {
		t.Run(state, func(t *testing.T) {
			m, b := readyModel(t, false)
			m.draft.Concise = true
			switch state {
			case "unsaved":
				m.depart = true
				m.setOverlayFlag(unsavedOverlayKind, true)
			case "conflict":
				m.err = "blocked"
				m.setOverlayFlag(conflictOverlay, true)
			case "path":
				m.editingPath = true
				m.originalPath, m.outputPath, m.draft.Output = "/original", "/edited", "/edited"
			case "busy":
				m.setWorking(true)
			}
			m, cmd := press(m, "esc")
			if cmd != nil || !m.draft.Concise || m.overlay == unsavedOverlayKind || m.depart || m.overlay == conflictOverlay || m.editingPath || len(b.calls) != 0 {
				t.Fatal("escape did not cancel safely while preserving the draft")
			}
			if state == "path" && (m.outputPath != "/original" || m.draft.Output != "/original") {
				t.Fatal("escape did not restore the original path")
			}
			if state == "busy" && !m.working() {
				t.Fatal("escape interrupted an active operation")
			}
		})
	}
}

func TestStorageHidesGuidancePathsShortcut(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page, m.settingsGroup = 2, "storage"
	m.globalOutput = true
	for cursor := range m.storageRows() {
		m.cursor = cursor
		if strings.Contains(m.shortcuts(), "v paths") {
			t.Fatal("guidance paths shortcut shown in artifact storage")
		}
		m, _ = press(m, "v")
		if m.settingsDetails {
			t.Fatal("artifact storage toggled guidance details")
		}
	}
	m.settingsGroup, m.cursor = "guidance", 0
	if !strings.Contains(m.shortcuts(), "v paths") {
		t.Fatal("guidance paths shortcut missing")
	}
	m, _ = press(m, "v")
	if !m.settingsDetails {
		t.Fatal("guidance paths shortcut did not toggle details")
	}
}
