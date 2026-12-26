package skills_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestSearchVisibilityAndProviderIndependence(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Draft.Providers = []string{"codex", "claude"}
	m.StoreProvider()
	m.Status.Observed = map[string][]string{"codex": {"ticket-to-plan"}}
	before := m.Draft.Clone()
	m, _ = testkit.Press(m, "/")
	for _, key := range []string{"p", "l", "a", "n", "enter"} {
		m, _ = testkit.Press(m, key)
	}
	if m.Searches["codex"] != "plan" || m.Searches["claude"] != "" {
		t.Fatal("discovery leaked between agents")
	}
	var shown []string
	for _, row := range m.SkillRows() {
		if row.Name != "" {
			shown = append(shown, row.Name)
		}
	}
	if !slices.Equal(shown, []string{"plan-review", "ticket-to-plan"}) {
		t.Fatalf("search results = %v, want both matching skills regardless of status", shown)
	}
	beforeRows := m.SkillRows()
	m, _ = testkit.Press(m, "f")
	if !reflect.DeepEqual(beforeRows, m.SkillRows()) || m.EditingSearch {
		t.Fatal("removed filter shortcut changed the search view")
	}
	if !reflect.DeepEqual(before, m.Draft) || len(b.Calls) != 0 {
		t.Fatal("discovery mutated configuration")
	}
	m, _ = testkit.Press(m, "/")
	m, _ = testkit.Press(m, "z")
	m, _ = testkit.Press(m, "enter")
	if !strings.Contains(strings.Join(m.SelectionLines(), "\n"), "No matching skills") {
		t.Fatal("missing empty-state help")
	}
	m, _ = testkit.Press(m, "/")
	m, _ = testkit.Press(m, "ctrl+u")
	m, _ = testkit.Press(m, "esc")
	if m.Searches["codex"] != "planz" {
		t.Fatal("cancel did not restore query")
	}
}

func TestSearchBulkLeavesHiddenSkillsUnchanged(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Searches = map[string]string{"codex": "no matches"}
	before := m.Draft.Clone()
	m, _ = testkit.Press(m, "a")
	if !reflect.DeepEqual(before, m.Draft) {
		t.Fatal("bulk action changed hidden skills")
	}
	m.Searches["codex"] = ""
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if m.Cursor >= len(m.SkillRows()) {
		t.Fatal("selection change left focus outside filtered rows")
	}
}
