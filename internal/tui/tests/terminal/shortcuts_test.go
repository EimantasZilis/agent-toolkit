package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestQuitShownAcrossViews(t *testing.T) {
	for _, state := range []string{"home", "skills", "catalog", "settings", "agents", "review", "management", "agent", "workflows", "guide", "help", "error", "conflict", "dialog", "unsaved", "refresh", "loading", "busy", "search", "path"} {
		for _, width := range []int{12, 40, 120} {
			t.Run(fmt.Sprintf("%s/%d", state, width), func(t *testing.T) {
				m, _ := testkit.Ready(t, false)
				m.Width, m.Height, m.Page = width, 24, session.HomePage
				switch state {
				case "skills", "catalog", "search":
					m.Page = session.SkillsPage
					m.CatalogOnly = state == "catalog"
					m.EditingSearch, m.SearchProvider = state == "search", "codex"
				case "settings", "path":
					m.Page, m.EditingPath = session.SettingsPage, state == "path"
				case "agents":
					m.Page, m.Wizard = session.AgentsSetupPage, true
				case "review":
					m.Page, m.Wizard = session.SetupReviewPage, true
				case "management":
					m.Page = session.ManagementPage
				case "agent":
					m.Page = session.AgentPage
				case "workflows", "guide":
					m.Page, m.WorkflowOpen = session.WorkflowsPage, state == "guide"
				case "help":
					m.SetOverlayFlag(session.HelpOverlay, true)
				case "error":
					m.SetOverlayFlag(session.ErrorOverlay, true)
				case "conflict":
					m.SetOverlayFlag(session.ConflictOverlay, true)
				case "dialog":
					m.SetReviewDialogs([]session.Dialog{{Text: "Apply changes?"}})
				case "unsaved", "refresh":
					m.RefreshPending = state == "refresh"
					m.SetOverlayFlag(session.UnsavedOverlayKind, true)
				case "loading":
					m.Loaded = false
				case "busy":
					testkit.SetWorking(&m, true)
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
		m, _ := testkit.Ready(t, false)
		m.SetOverlayFlag(session.HelpOverlay, !review)
		if review {
			m.SetReviewDialogs([]session.Dialog{{Text: "Apply changes?"}})
		}
		m, cmd := testkit.Press(m, "q")
		if cmd == nil {
			t.Fatal("quit ignored")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("quit did not exit")
		}
	}
}

func TestQuitWaitsForActiveOperation(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	testkit.SetWorking(&m, true)
	m, cmd := testkit.Press(m, "q")
	if cmd != nil || !m.Working() || !m.QuitAfter {
		t.Fatal("quit did not wait for active operation")
	}
	_, cmd = m.Update(app.Result{})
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
			m, _ := testkit.Ready(t, false)
			m.Page, m.WorkflowOpen = session.WorkflowsPage, true
			m.SetOverlayFlag(session.HelpOverlay, help)
			m.Width, m.Height = 120, 80
			if !configured {
				m.Saved.Providers = nil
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
			{"configure menu", -1, session.HomePage, false, true, false},
			{"management menu", session.ManagementPage, session.SettingsMenuPage, false, true, false},
			{"setup menu", -1, session.HomePage, false, false, false},
			{"wizard page", 3, 1, true, false, false},
			{"wizard start", session.AgentsSetupPage, session.HomePage, true, false, false},
		} {
			t.Run(key+"/"+tc.name, func(t *testing.T) {
				m, b := testkit.Ready(t, tc.wizard)
				m.Page, m.Status.Installed = session.Route(tc.page), tc.installed
				m, cmd := testkit.Press(m, key)
				if m.Page != session.Route(tc.want) || (cmd != nil) != tc.quit || m.Overlay == session.UnsavedOverlayKind || len(b.Calls) != 0 {
					t.Fatalf("page=%d quit=%t unsaved=%t calls=%v", m.Page, cmd != nil, m.Overlay == session.UnsavedOverlayKind, b.Calls)
				}
			})
		}
	}
}

func TestEscapeCancelsWithoutLosingDraft(t *testing.T) {
	for _, state := range []string{"unsaved", "conflict", "path", "busy"} {
		t.Run(state, func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			m.Draft.Concise = true
			switch state {
			case "unsaved":
				m.Depart = true
				m.SetOverlayFlag(session.UnsavedOverlayKind, true)
			case "conflict":
				m.Err = "blocked"
				m.SetOverlayFlag(session.ConflictOverlay, true)
			case "path":
				m.EditingPath = true
				m.OriginalPath, m.OutputPath, m.Draft.Output = "/original", "/edited", "/edited"
			case "busy":
				testkit.SetWorking(&m, true)
			}
			m, cmd := testkit.Press(m, "esc")
			if cmd != nil || !m.Draft.Concise || m.Overlay == session.UnsavedOverlayKind || m.Depart || m.Overlay == session.ConflictOverlay || m.EditingPath || len(b.Calls) != 0 {
				t.Fatal("escape did not cancel safely while preserving the draft")
			}
			if state == "path" && (m.OutputPath != "/original" || m.Draft.Output != "/original") {
				t.Fatal("escape did not restore the original path")
			}
			if state == "busy" && !m.Working() {
				t.Fatal("escape interrupted an active operation")
			}
		})
	}
}

func TestStorageHidesGuidancePathsShortcut(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page, m.SettingsGroup = 2, "storage"
	m.GlobalOutput = true
	for cursor := range m.StorageRows() {
		m.Cursor = cursor
		if strings.Contains(m.Shortcuts(), "v paths") {
			t.Fatal("guidance paths shortcut shown in artifact storage")
		}
		m, _ = testkit.Press(m, "v")
		if m.SettingsDetails {
			t.Fatal("artifact storage toggled guidance details")
		}
	}
	m.SettingsGroup, m.Cursor = "guidance", 0
	if !strings.Contains(m.Shortcuts(), "v paths") {
		t.Fatal("guidance paths shortcut missing")
	}
	m, _ = testkit.Press(m, "v")
	if !m.SettingsDetails {
		t.Fatal("guidance paths shortcut did not toggle details")
	}
}
