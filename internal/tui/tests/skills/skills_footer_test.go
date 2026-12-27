package skills_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestSkillsContextualFooter(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog = testkit.SelectionCatalog()
	m.Page = 1
	m.Width = 180
	if strings.Contains(m.Shortcuts(), "D Description") {
		t.Fatal("category advertises description")
	}
	if !strings.Contains(m.Shortcuts(), "Enter expand/collapse") {
		t.Fatal("category expansion missing")
	}
	if strings.Contains(m.Shortcuts(), "←→ group") || strings.Contains(m.Shortcuts(), "Space toggle") {
		t.Fatal("redundant category shortcuts")
	}
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "down")
	if !strings.Contains(m.Shortcuts(), "s save") || strings.Contains(m.Shortcuts(), "Enter expand/collapse") {
		t.Fatal(m.Shortcuts())
	}
	if !strings.Contains(m.Shortcuts(), "Enter toggle") || strings.Contains(m.Shortcuts(), "Space toggle") {
		t.Fatal("skill toggle shortcut is not concise")
	}
	for _, width := range []int{12, 24, 40, 80, 120} {
		m.Width = width
		if ansi.StringWidth(m.Shortcuts()) > width {
			t.Fatal("footer overflow")
		}
	}
}

func TestSkillsStatusAppearsOnlyInFooterForActiveAgent(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), session.SkillsPage
	m.Draft.Providers = []string{"codex", "claude"}
	m.Status.Observed = map[string][]string{
		"codex":  {"commit-message", "ticket-to-plan"},
		"claude": {"concise-output"},
	}
	m.Draft.Requested = []string{"commit-message", "concise-output"}
	for _, agent := range []struct{ id, want string }{
		{"codex", "Codex: 2 installed · 1 to install · 1 to remove"},
		{"claude", "Claude Code: 1 installed · 0 to install · 0 to remove"},
	} {
		m.FocusProvider(agent.id)
		m.Draft.Requested = []string{"commit-message", "concise-output"}
		if agent.id == "claude" {
			m.Draft.Requested = []string{"concise-output"}
		}
		for _, width := range []int{80, 180} {
			m.Width, m.Height = width, 24
			view := ansi.Strip(m.View().Content)
			if strings.Count(view, agent.want) != 1 || strings.Contains(view, "pending skill changes") {
				t.Fatalf("expected one agent summary %q at width %d:\n%s", agent.want, width, view)
			}
			footer := strings.Split(view, "\n")
			if !strings.Contains(footer[len(footer)-3], agent.want) {
				t.Fatalf("agent summary missing from fixed footer: %s", view)
			}
			if strings.Contains(strings.Join(m.SelectionLines(), "\n"), "installed ·") {
				t.Fatal("agent summary repeated above skill list")
			}
		}
	}
}
