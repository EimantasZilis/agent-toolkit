package terminal_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestHelpOnlyShowsCurrentPageActions(t *testing.T) {
	for _, tc := range []struct {
		name string
		page session.Route
		want string
	}{
		{"home", session.HomePage, "Enter: open or activate"},
		{"agents", session.ManagementPage, "v: show or hide guidance paths"},
		{"agent", session.AgentPage, "Enter: open or activate"},
		{"settings menu", session.SettingsMenuPage, "Enter: open or activate"},
		{"settings", session.SettingsPage, "s: save changes"},
		{"workflows", session.WorkflowsPage, "Enter: open the selected workflow"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Page, m.Width, m.Height = tc.page, 120, 80
			m, _ = testkit.Press(m, "?")
			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, tc.want) {
				t.Fatalf("missing %q:\n%s", tc.want, view)
			}
			for _, absent := range []string{"Tab / Shift+Tab:", "Left / Right:", "Workflows:", "Workflow guide:", "Workflow setup:", "a: select", "/: search", "c: clear", "p: switch", "v: switch review"} {
				if strings.Contains(view, absent) {
					t.Fatalf("unavailable command %q:\n%s", absent, view)
				}
			}
			m.SetOverlayFlag(session.HelpOverlay, false)
			if tc.page == session.AgentPage && strings.Contains(m.PageShortcuts(), "v ") {
				t.Fatal("footer advertises inactive details shortcut")
			}
		})
	}
}

func TestHelpRespectsSetupAndReadOnlyStates(t *testing.T) {
	for _, state := range []string{"catalog", "skills", "wizard", "guide", "unconfigured guide", "workflow agents", "workflow skills", "storage", "review"} {
		t.Run(state, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Page, m.Width, m.Height = session.SkillsPage, 120, 80
			switch state {
			case "catalog":
				m.CatalogOnly = true
			case "wizard":
				m.Wizard = true
			case "guide", "unconfigured guide":
				m.Page, m.WorkflowOpen = session.WorkflowsPage, true
				if state == "unconfigured guide" {
					m.Saved.Providers = nil
				}
			case "workflow agents":
				m.Page, m.WorkflowSetup = session.AgentsSetupPage, true
				m.Status.Observed = map[string][]string{"codex": {"concise-output"}}
			case "workflow skills":
				m.WorkflowSetup = true
			case "storage":
				m.Page, m.SettingsGroup = session.SettingsPage, "storage"
			case "review":
				m.Page, m.Wizard = session.SetupReviewPage, true
			}
			m, _ = testkit.Press(m, "?")
			view := ansi.Strip(m.View().Content)
			checks := map[string]bool{
				"Tab / Shift+Tab: next / previous installation page": m.Wizard,
				"Enter: set up required skills":                      state == "guide",
				"Enter: open required skills for the selected agent": state == "workflow agents",
				"s: save":    state == "skills" || state == "wizard" || state == "workflow skills" || state == "storage" || state == "review",
				"r: refresh": false,
				"/: search":  m.Page == session.SkillsPage,
			}
			for text, want := range checks {
				if strings.Contains(view, text) != want {
					t.Fatalf("%q present=%t, want %t:\n%s", text, !want, want, view)
				}
			}
			if state == "catalog" || state == "storage" || state == "review" {
				for _, text := range []string{"a: select", "Enter / Space: select or deselect the skill", "v: show"} {
					if strings.Contains(view, text) {
						t.Fatalf("inactive command %q:\n%s", text, view)
					}
				}
			}
		})
	}
}

func TestSkillHelpTracksFocusAndFilters(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page, m.Catalog = session.SkillsPage, testkit.SelectionCatalog()
	m.LoadProvider()
	m.SetOverlayFlag(session.HelpOverlay, true)
	view := ansi.Strip(strings.Join(m.BodyRows(120), "\n"))
	for _, text := range []string{"Enter: expand or collapse", "Space: select or deselect matching", "a: select or deselect"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %q:\n%s", text, view)
		}
	}
	for _, text := range []string{"c: clear", "p: switch", "Left / Right:"} {
		if strings.Contains(view, text) {
			t.Fatalf("inactive command %q:\n%s", text, view)
		}
	}
	m.SetOverlayFlag(session.HelpOverlay, false)
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "?")
	view = ansi.Strip(strings.Join(m.BodyRows(120), "\n"))
	if !strings.Contains(view, "Enter / Space: select or deselect the skill") || strings.Contains(view, "Left / Right:") {
		t.Fatalf("skill focus has incorrect help:\n%s", view)
	}
	m.Searches = map[string]string{"codex": "no-such-skill"}
	view = ansi.Strip(strings.Join(m.BodyRows(120), "\n"))
	if !strings.Contains(view, "c: clear") || strings.Contains(view, "a: select") || strings.Contains(view, "Enter / Space:") {
		t.Fatalf("empty search has incorrect help:\n%s", view)
	}
}
