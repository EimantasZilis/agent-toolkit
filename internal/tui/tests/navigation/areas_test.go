package navigation_test

import (
	"reflect"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestCatalogCannotApplyOrSelect(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Saved = install.Settings{}
	m.Catalog = testkit.SelectionCatalog()
	m.OpenSkills(session.HomePage)
	before := m.Draft.Clone()
	for _, key := range []string{"space", "a", "s", "r", "enter"} {
		m, cmd := testkit.Press(m, key)
		if cmd != nil || !reflect.DeepEqual(m.Draft, before) {
			t.Fatal("catalog changed preferences", key)
		}
	}
	if len(b.Calls) != 0 || m.Dirty() {
		t.Fatal("catalog created changes")
	}
	m, _ = testkit.Press(m, "esc")
	if m.Page != session.HomePage || len(m.Draft.Providers) != 0 {
		t.Fatal("temporary catalog state escaped")
	}
}

func TestAddAndRemoveAgentPreservesExistingSelection(t *testing.T) {
	m, _ := testkit.Installation(t)
	m.Draft = session.NewDraft(install.Settings{
		Providers: []string{"codex"},
		ByProvider: map[string]install.ProviderSettings{
			"codex": {Requested: []string{"commit-message"}},
		},
	})
	m = testkit.SaveFixture(t, m)
	before := m.Saved.ForProvider("codex")
	m.Page, m.ManagedAgent, m.Cursor = session.AgentPage, "claude", 0
	m, _ = testkit.Press(m, "enter")
	if !m.Wizard || !reflect.DeepEqual(m.SkillAgents(), []string{"claude"}) {
		t.Fatal("add agent did not isolate selection")
	}
	if !reflect.DeepEqual(m.Draft.ForProvider("codex").Requested, before.Requested) {
		t.Fatal("add reset existing agent")
	}
	m = testkit.SaveFixture(t, m)
	if !reflect.DeepEqual(m.Saved.ForProvider("codex").Requested, before.Requested) {
		t.Fatal("apply changed existing selection")
	}
	m.Page, m.ManagedAgent, m.Cursor = session.AgentPage, "claude", 2
	m, cmd := testkit.Press(m, "enter")
	if cmd == nil || m.ApplyRequest.Intent != install.Configure {
		t.Fatal("removal did not preview")
	}
	m, _ = testkit.Complete(m, cmd)
	m = testkit.FinishDialogs(t, m)
	if !reflect.DeepEqual(m.Saved.Providers, []string{"codex"}) {
		t.Fatal("wrong agent removed")
	}
}

func TestGlobalInstructionsStayWithinSelectedAgent(t *testing.T) {
	for _, id := range []string{"codex", "claude"} {
		t.Run(id, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Saved.Providers = []string{"codex", "claude"}
			m.Saved.ByProvider = map[string]install.ProviderSettings{"codex": {}, "claude": {}}
			m.ResetDraft()
			m.Page, m.ManagedAgent, m.Cursor = session.AgentPage, id, 0
			m, _ = testkit.Press(m, "enter")
			testkit.AssertBreadcrumb(t, m, "Home › Settings › Agents › "+labels.Provider(id)+" › Global settings")
			if len(m.GlobalSettingsRows()) != 3 {
				t.Fatal("instructions must show only the selected agent")
			}
			m, _ = testkit.Press(m, "enter")
			for _, other := range []string{"codex", "claude"} {
				if m.ProviderView(other).Draft.FullTemplate != (other == id) {
					t.Fatal("instruction toggle crossed agent boundary")
				}
			}
			m, _ = testkit.Press(m, "esc")
			if m.Overlay != session.UnsavedOverlayKind {
				t.Fatal("leaving instructions must resolve pending changes")
			}
			m, _ = testkit.Press(m, "esc")
			if !m.Dirty() || m.Page != session.SettingsPage {
				t.Fatal("cancel must preserve instruction edits")
			}
			m, _ = testkit.Press(m, "esc")
			m, _ = testkit.Press(m, "d")
			if m.Dirty() || m.Page != session.AgentPage {
				t.Fatal("discard must return to the agent menu")
			}
			for _, key := range []string{"esc", "esc", "down", "enter", "esc"} {
				m, _ = testkit.Press(m, key)
			}
			if m.Page != session.SettingsMenuPage {
				t.Fatal("storage inherited the instructions return route")
			}
		})
	}
}

func TestGlobalInstructionsSaveReturnsToAgent(t *testing.T) {
	m, _ := testkit.Installation(t)
	m.Draft = session.NewDraft(install.Settings{
		Providers: []string{"codex"},
		ByProvider: map[string]install.ProviderSettings{
			"codex": {Requested: []string{"commit-message"}},
		},
	})
	m = testkit.SaveFixture(t, m)
	m.Page, m.ManagedAgent, m.Cursor = session.AgentPage, "codex", 0
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	m = testkit.SaveFixture(t, m)
	if m.Page != session.AgentPage || !m.Saved.ForProvider("codex").FullTemplate || m.Dirty() {
		t.Fatal("save did not persist instructions and return to the agent")
	}
}
