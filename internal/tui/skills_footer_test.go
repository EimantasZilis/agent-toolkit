package tui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestSkillsContextualFooter(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog = selectionCatalog()
	m.page = 1
	m.width = 180
	if strings.Contains(m.shortcuts(), "D Description") {
		t.Fatal("category advertises description")
	}
	if !strings.Contains(m.shortcuts(), "Enter expand/collapse") {
		t.Fatal("category expansion missing")
	}
	if strings.Contains(m.shortcuts(), "←→ group") || strings.Contains(m.shortcuts(), "Space toggle") {
		t.Fatal("redundant category shortcuts")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	if !strings.Contains(m.shortcuts(), "s save") || strings.Contains(m.shortcuts(), "Enter expand/collapse") {
		t.Fatal(m.shortcuts())
	}
	if !strings.Contains(m.shortcuts(), "Enter toggle") || strings.Contains(m.shortcuts(), "Space toggle") {
		t.Fatal("skill toggle shortcut is not concise")
	}
	for _, width := range []int{12, 24, 40, 80, 120} {
		m.width = width
		if ansi.StringWidth(m.shortcuts()) > width {
			t.Fatal("footer overflow")
		}
	}
}

func TestSkillsStatusAppearsOnlyInFooterForActiveAgent(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), skillsPage
	m.draft.Providers = []string{"codex", "claude"}
	m.status.Observed = map[string][]string{
		"codex":  {"commit-message", "ticket-to-plan"},
		"claude": {"concise-output"},
	}
	m.draft.Requested = []string{"commit-message", "concise-output"}
	for _, agent := range []struct{ id, want string }{
		{"codex", "Codex: 2 installed · 1 to install · 1 to remove"},
		{"claude", "Claude Code: 1 installed · 0 to install · 0 to remove"},
	} {
		m.focusProvider(agent.id)
		m.draft.Requested = []string{"commit-message", "concise-output"}
		if agent.id == "claude" {
			m.draft.Requested = []string{"concise-output"}
		}
		for _, width := range []int{80, 180} {
			m.width, m.height = width, 24
			view := ansi.Strip(m.View().Content)
			if strings.Count(view, agent.want) != 1 || strings.Contains(view, "pending skill changes") {
				t.Fatalf("expected one agent summary %q at width %d:\n%s", agent.want, width, view)
			}
			footer := strings.Split(view, "\n")
			if !strings.Contains(footer[len(footer)-3], agent.want) {
				t.Fatalf("agent summary missing from fixed footer: %s", view)
			}
			if strings.Contains(strings.Join(m.selectionLines(), "\n"), "installed ·") {
				t.Fatal("agent summary repeated above skill list")
			}
		}
	}
}
