package skills_test

import (
	"reflect"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestInstallationStartsWithConfiguredAgents(t *testing.T) {
	for _, providers := range [][]string{nil, {"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(providerListName(providers), func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			m.Saved.Providers = providers
			m.Page = session.ManagementPage
			m.OpenSkills(session.ManagementPage)
			wantPage := 1
			if len(providers) == 1 {
				wantPage = 1
				if m.Provider() != providers[0] || m.Dirty() {
					t.Fatal("direct Skills entry changed the configured agent or draft")
				}
			}
			if m.Page != session.Route(wantPage) || len(b.Calls) != 0 {
				t.Fatalf("setup opened page %d, want %d, calls %v", m.Page, wantPage, b.Calls)
			}
			if len(providers) != 1 {
				return
			}
			before := m.Draft.Clone()
			m, _ = testkit.Press(m, "shift+tab")
			if m.Page != 1 || !reflect.DeepEqual(before, m.Draft) {
				t.Fatal("Agents tab must remain available without changing the draft")
			}
			m, _ = testkit.Press(m, "tab")
			m, _ = testkit.Press(m, "esc")
			if m.Page != session.ManagementPage || m.Overlay == session.UnsavedOverlayKind {
				t.Fatal("Back from unchanged Skills did not return to Installation")
			}
		})
	}
}

func providerListName(providers []string) string {
	if len(providers) == 0 {
		return "none"
	}
	name := providers[0]
	if len(providers) > 1 {
		name += "+" + providers[1]
	}
	return name
}

func TestWorkflowSkipsPickerForSoleConfiguredAgent(t *testing.T) {
	for _, id := range session.ProviderIDs {
		t.Run(id, func(t *testing.T) {
			m, _ := testkit.Workflow(t)
			m.Saved.Providers = []string{id}
			m.Status.Observed = map[string][]string{id: {"concise-output"}}
			m, _ = testkit.Press(m, "enter")
			m, _ = testkit.Press(m, "enter")
			if m.Page != 1 || m.Provider() != id || len(m.SkillRows()) == 0 {
				t.Fatal("sole configured agent did not open Skills directly")
			}
			m, _ = testkit.Press(m, "tab")
			m, _ = testkit.Press(m, "shift+tab")
			if m.Page != 1 {
				t.Fatal("single-agent workflow exposed redundant agent navigation")
			}
			m, _ = testkit.Press(m, "esc")
			if m.Overlay == session.UnsavedOverlayKind {
				m, _ = testkit.Press(m, "d")
			}
			if m.Page != session.WorkflowsPage || !m.WorkflowOpen {
				t.Fatal("Back did not restore the workflow")
			}
		})
	}
}
