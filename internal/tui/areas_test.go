package tui

import (
	"reflect"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

func TestCatalogCannotApplyOrSelect(t *testing.T) {
	m, b := readyModel(t, false)
	m.saved = settings{}
	m.catalog = selectionCatalog()
	m.openSkills(homePage)
	before := clone(m.draft)
	for _, key := range []string{"space", "a", "s", "r", "enter"} {
		m, cmd := press(m, key)
		if cmd != nil || !reflect.DeepEqual(m.draft, before) {
			t.Fatal("catalog changed preferences", key)
		}
	}
	if len(b.calls) != 0 || m.dirty() {
		t.Fatal("catalog created changes")
	}
	m, _ = press(m, "esc")
	if m.page != homePage || len(m.draft.Providers) != 0 {
		t.Fatal("temporary catalog state escaped")
	}
}

func TestAddAndRemoveAgentPreservesExistingSelection(t *testing.T) {
	m, _ := backendFixture(t)
	m.draft = settings{Providers: []string{"codex"}, Requested: []string{"commit-message"}}
	m = saveFixture(t, m)
	before := m.saved.ForProvider("codex")
	m.page, m.managedAgent, m.cursor = agentPage, "claude", 0
	m, _ = press(m, "enter")
	if !m.wizard || !reflect.DeepEqual(m.skillAgents(), []string{"claude"}) {
		t.Fatal("add agent did not isolate selection")
	}
	if !reflect.DeepEqual(m.draft.ForProvider("codex").Requested, before.Requested) {
		t.Fatal("add reset existing agent")
	}
	m = saveFixture(t, m)
	if !reflect.DeepEqual(m.saved.ForProvider("codex").Requested, before.Requested) {
		t.Fatal("apply changed existing selection")
	}
	m.page, m.managedAgent, m.cursor = agentPage, "claude", 2
	m, cmd := press(m, "enter")
	if cmd == nil || m.applyRequest.Intent != install.Configure {
		t.Fatal("removal did not preview")
	}
	m, _ = complete(m, cmd)
	m = finishDialogs(t, m)
	if !reflect.DeepEqual(m.saved.Providers, []string{"codex"}) {
		t.Fatal("wrong agent removed")
	}
}

func TestGlobalInstructionsStayWithinSelectedAgent(t *testing.T) {
	for _, id := range []string{"codex", "claude"} {
		t.Run(id, func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.saved.Providers = []string{"codex", "claude"}
			m.saved.ByProvider = map[string]install.ProviderSettings{"codex": {}, "claude": {}}
			m.resetDraft()
			m.page, m.managedAgent, m.cursor = agentPage, id, 0
			m, _ = press(m, "enter")
			assertBreadcrumb(t, m, "Home › Settings › Agents › "+providerName(id)+" › Global settings")
			if len(m.globalSettingsRows()) != 3 {
				t.Fatal("instructions must show only the selected agent")
			}
			m, _ = press(m, "enter")
			for _, other := range []string{"codex", "claude"} {
				if m.providerView(other).draft.FullTemplate != (other == id) {
					t.Fatal("instruction toggle crossed agent boundary")
				}
			}
			m, _ = press(m, "esc")
			if m.overlay != unsavedOverlayKind {
				t.Fatal("leaving instructions must resolve pending changes")
			}
			m, _ = press(m, "esc")
			if !m.dirty() || m.page != settingsPage {
				t.Fatal("cancel must preserve instruction edits")
			}
			m, _ = press(m, "esc")
			m, _ = press(m, "d")
			if m.dirty() || m.page != agentPage {
				t.Fatal("discard must return to the agent menu")
			}
			for _, key := range []string{"esc", "esc", "down", "enter", "esc"} {
				m, _ = press(m, key)
			}
			if m.page != settingsMenuPage {
				t.Fatal("storage inherited the instructions return route")
			}
		})
	}
}

func TestGlobalInstructionsSaveReturnsToAgent(t *testing.T) {
	m, _ := backendFixture(t)
	m.draft = settings{Providers: []string{"codex"}, Requested: []string{"commit-message"}, SharedStorage: true}
	m = saveFixture(t, m)
	m.page, m.managedAgent, m.cursor = agentPage, "codex", 0
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	m = saveFixture(t, m)
	if m.page != agentPage || !m.saved.ForProvider("codex").FullTemplate || m.dirty() {
		t.Fatal("save did not persist instructions and return to the agent")
	}
}
