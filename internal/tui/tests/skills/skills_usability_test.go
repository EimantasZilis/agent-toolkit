package skills_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestSkillAgentSwitchPreservesBrowsing(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Draft.Providers = []string{"codex", "claude"}
	m.Searches = map[string]string{"codex": "plan", "claude": "commit"}
	m.Cursor, m.Scroll, m.ManualScroll = 1, 3, true
	m, _ = testkit.Press(m, "p")
	if m.Provider() != "claude" {
		t.Fatal("agent did not switch")
	}
	for _, r := range m.SkillRows() {
		if r.Provider != "claude" {
			t.Fatal("other agent visible")
		}
	}
	m.ToggleSkill("commit-message")
	m, _ = testkit.Press(m, "p")
	if m.Provider() != "codex" || m.Cursor != 1 || m.Scroll != 3 || !m.ManualScroll || m.Searches["codex"] != "plan" {
		t.Fatal("browsing state lost")
	}
	if m.Selected()["commit-message"] != "" || m.ProviderView("claude").Selected()["commit-message"] == "" {
		t.Fatal("selection crossed agents")
	}
}

func TestFilteredBulkAndCategorySelection(t *testing.T) {
	for _, key := range []string{"a", "space"} {
		t.Run(key, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Catalog, m.Page = testkit.SelectionCatalog(), 1
			m.Draft.Requested = []string{"ticket-to-plan"}
			m.Searches = map[string]string{"codex": "commit"}
			m, _ = testkit.Press(m, key)
			if m.Selected()["commit-message"] == "" || m.Selected()["ticket-to-plan"] == "" {
				t.Fatal("matching selection failed")
			}
			m, _ = testkit.Press(m, key)
			if m.Selected()["commit-message"] != "" || m.Selected()["ticket-to-plan"] == "" {
				t.Fatal("bulk affected hidden skills")
			}
		})
	}
}

func TestSearchEmptyResultsCanBeEdited(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Searches = map[string]string{"codex": "no matches"}
	before := m.Draft.Clone()
	m, _ = testkit.Press(m, "a")
	if !reflect.DeepEqual(before, m.Draft) {
		t.Fatal("empty bulk action changed selection")
	}
	m, _ = testkit.Press(m, "/")
	if !m.EditingSearch {
		t.Fatal("cannot edit empty search")
	}
	m, _ = testkit.Press(m, "esc")
	m, _ = testkit.Press(m, "c")
	if len(m.SkillRows()) == 0 {
		t.Fatal("clear did not restore categories")
	}
	if strings.Contains(m.Shortcuts(), "D Description") {
		t.Fatal("category advertises skill-only action")
	}
}
