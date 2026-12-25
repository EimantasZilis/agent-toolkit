package tui

import (
	"reflect"
	"testing"
)

func TestInstallationStartsWithConfiguredAgents(t *testing.T) {
	for _, providers := range [][]string{nil, {"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(providerListName(providers), func(t *testing.T) {
			m, b := readyModel(t, false)
			m.saved.Providers = providers
			m.page = managementPage
			m.openSkills(managementPage)
			wantPage := 1
			if len(providers) == 1 {
				wantPage = 1
				if m.provider() != providers[0] || m.dirty() {
					t.Fatal("direct Skills entry changed the configured agent or draft")
				}
			}
			if m.page != route(wantPage) || len(b.calls) != 0 {
				t.Fatalf("setup opened page %d, want %d, calls %v", m.page, wantPage, b.calls)
			}
			if len(providers) != 1 {
				return
			}
			before := clone(m.draft)
			m, _ = press(m, "shift+tab")
			if m.page != 1 || !reflect.DeepEqual(before, m.draft) {
				t.Fatal("Agents tab must remain available without changing the draft")
			}
			m, _ = press(m, "tab")
			m, _ = press(m, "esc")
			if m.page != managementPage || m.overlay == unsavedOverlayKind {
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
	for _, id := range providerIDs {
		t.Run(id, func(t *testing.T) {
			m, _ := workflowModel(t)
			m.saved.Providers = []string{id}
			m.status.Observed = map[string][]string{id: {"concise-output"}}
			m, _ = press(m, "enter")
			m, _ = press(m, "enter")
			if m.page != 1 || m.provider() != id || len(m.skillRows()) == 0 {
				t.Fatal("sole configured agent did not open Skills directly")
			}
			m, _ = press(m, "tab")
			m, _ = press(m, "shift+tab")
			if m.page != 1 {
				t.Fatal("single-agent workflow exposed redundant agent navigation")
			}
			m, _ = press(m, "esc")
			if m.overlay == unsavedOverlayKind {
				m, _ = press(m, "d")
			}
			if m.page != workflowsPage || !m.workflowOpen {
				t.Fatal("Back did not restore the workflow")
			}
		})
	}
}
