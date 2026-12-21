package tui

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSearchVisibilityAndProviderIndependence(t *testing.T) {
	m, b := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), 1
	m.draft.Providers = []string{"codex", "claude"}
	m.storeProvider()
	m.status.Observed = map[string][]string{"codex": {"ticket-to-plan"}}
	before := clone(m.draft)
	m, _ = press(m, "/")
	for _, key := range []string{"p", "l", "a", "n", "enter"} {
		m, _ = press(m, key)
	}
	if m.searches["codex"] != "plan" || m.searches["claude"] != "" {
		t.Fatal("discovery leaked between agents")
	}
	var shown []string
	for _, row := range m.providerSkillRows("codex") {
		if row.name != "" {
			shown = append(shown, row.name)
		}
	}
	if !slices.Equal(shown, []string{"plan-review", "ticket-to-plan"}) {
		t.Fatalf("search results = %v, want both matching skills regardless of status", shown)
	}
	beforeRows := m.skillRows()
	m, _ = press(m, "f")
	if !reflect.DeepEqual(beforeRows, m.skillRows()) || m.editingSearch {
		t.Fatal("removed filter shortcut changed the search view")
	}
	if !reflect.DeepEqual(before, m.draft) || len(b.calls) != 0 {
		t.Fatal("discovery mutated configuration")
	}
	m, _ = press(m, "/")
	m, _ = press(m, "z")
	m, _ = press(m, "enter")
	if !strings.Contains(strings.Join(m.selectionLines(), "\n"), "No matching skills") {
		t.Fatal("missing empty-state help")
	}
	m, _ = press(m, "/")
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "esc")
	if m.searches["codex"] != "planz" {
		t.Fatal("cancel did not restore query")
	}
}

func TestSearchBulkLeavesHiddenSkillsUnchanged(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), 1
	m.searches = map[string]string{"codex": "no matches"}
	before := clone(m.draft)
	m, _ = press(m, "a")
	if !reflect.DeepEqual(before, m.draft) {
		t.Fatal("bulk action changed hidden skills")
	}
	m.searches["codex"] = ""
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.cursor >= len(m.skillRows()) {
		t.Fatal("selection change left focus outside filtered rows")
	}
}
