package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestHelpOnlyShowsCurrentPageActions(t *testing.T) {
	for _, tc := range []struct {
		name string
		page route
		want string
	}{
		{"home", homePage, "Enter: open or activate"},
		{"agents", managementPage, "v: show or hide guidance paths"},
		{"agent", agentPage, "Enter: open or activate"},
		{"settings menu", settingsMenuPage, "Enter: open or activate"},
		{"settings", settingsPage, "s: save changes"},
		{"workflows", workflowsPage, "Enter: open the selected workflow"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.page, m.width, m.height = tc.page, 120, 80
			m, _ = press(m, "?")
			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, tc.want) {
				t.Fatalf("missing %q:\n%s", tc.want, view)
			}
			for _, absent := range []string{"Tab / Shift+Tab:", "Left / Right:", "Workflows:", "Workflow guide:", "Workflow setup:", "a: select", "/: search", "c: clear", "p: switch", "v: switch review"} {
				if strings.Contains(view, absent) {
					t.Fatalf("unavailable command %q:\n%s", absent, view)
				}
			}
			m.setOverlayFlag(helpOverlay, false)
			if tc.page == agentPage && strings.Contains(m.pageShortcuts(), "v ") {
				t.Fatal("footer advertises inactive details shortcut")
			}
		})
	}
}

func TestHelpRespectsSetupAndReadOnlyStates(t *testing.T) {
	for _, state := range []string{"catalog", "skills", "wizard", "guide", "unconfigured guide", "workflow agents", "workflow skills", "storage", "review"} {
		t.Run(state, func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.page, m.width, m.height = skillsPage, 120, 80
			switch state {
			case "catalog":
				m.catalogOnly = true
			case "wizard":
				m.wizard = true
			case "guide", "unconfigured guide":
				m.page, m.workflowOpen = workflowsPage, true
				if state == "unconfigured guide" {
					m.saved.Providers = nil
				}
			case "workflow agents":
				m.page, m.workflowSetup = agentsSetupPage, true
				m.status.Observed = map[string][]string{"codex": {"concise-output"}}
			case "workflow skills":
				m.workflowSetup = true
			case "storage":
				m.page, m.settingsGroup = settingsPage, "storage"
			case "review":
				m.page, m.wizard = setupReviewPage, true
			}
			m, _ = press(m, "?")
			view := ansi.Strip(m.View().Content)
			checks := map[string]bool{
				"Tab / Shift+Tab: next / previous installation page": m.wizard,
				"Enter: set up required skills":                      state == "guide",
				"Enter: open required skills for the selected agent": state == "workflow agents",
				"s: save":    state == "skills" || state == "wizard" || state == "workflow skills" || state == "storage" || state == "review",
				"r: refresh": false,
				"/: search":  m.page == skillsPage,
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
	m, _ := readyModel(t, false)
	m.page, m.catalog = skillsPage, selectionCatalog()
	m.loadProvider()
	m.setOverlayFlag(helpOverlay, true)
	view := ansi.Strip(strings.Join(m.bodyRows(120), "\n"))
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
	m.setOverlayFlag(helpOverlay, false)
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	m, _ = press(m, "?")
	view = ansi.Strip(strings.Join(m.bodyRows(120), "\n"))
	if !strings.Contains(view, "Enter / Space: select or deselect the skill") || strings.Contains(view, "Left / Right:") {
		t.Fatalf("skill focus has incorrect help:\n%s", view)
	}
	m.searches = map[string]string{"codex": "no-such-skill"}
	view = ansi.Strip(strings.Join(m.bodyRows(120), "\n"))
	if !strings.Contains(view, "c: clear") || strings.Contains(view, "a: select") || strings.Contains(view, "Enter / Space:") {
		t.Fatalf("empty search has incorrect help:\n%s", view)
	}
}
