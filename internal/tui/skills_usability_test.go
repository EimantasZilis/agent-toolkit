package tui

import (
	"reflect"
	"strings"
	"testing"
)

func TestSkillAgentSwitchPreservesBrowsing(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), 1
	m.draft.Providers = []string{"codex", "claude"}
	m.searches = map[string]string{"codex": "plan", "claude": "commit"}
	m.cursor, m.scroll, m.manualScroll = 1, 3, true
	m, _ = press(m, "p")
	if m.provider() != "claude" {
		t.Fatal("agent did not switch")
	}
	for _, r := range m.skillRows() {
		if r.provider != "claude" {
			t.Fatal("other agent visible")
		}
	}
	m.toggleSkill("commit-message")
	m, _ = press(m, "p")
	if m.provider() != "codex" || m.cursor != 1 || m.scroll != 3 || !m.manualScroll || m.searches["codex"] != "plan" {
		t.Fatal("browsing state lost")
	}
	if m.selected()["commit-message"] != "" || m.providerView("claude").selected()["commit-message"] == "" {
		t.Fatal("selection crossed agents")
	}
}

func TestFilteredBulkAndCategorySelection(t *testing.T) {
	for _, key := range []string{"a", "space"} {
		t.Run(key, func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.catalog, m.page = selectionCatalog(), 1
			m.draft.Requested = []string{"ticket-to-plan"}
			m.searches = map[string]string{"codex": "commit"}
			m, _ = press(m, key)
			if m.selected()["commit-message"] == "" || m.selected()["ticket-to-plan"] == "" {
				t.Fatal("matching selection failed")
			}
			m, _ = press(m, key)
			if m.selected()["commit-message"] != "" || m.selected()["ticket-to-plan"] == "" {
				t.Fatal("bulk affected hidden skills")
			}
		})
	}
}

func TestSearchEmptyResultsCanBeEdited(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), 1
	m.searches = map[string]string{"codex": "no matches"}
	before := clone(m.draft)
	m, _ = press(m, "a")
	if !reflect.DeepEqual(before, m.draft) {
		t.Fatal("empty bulk action changed selection")
	}
	m, _ = press(m, "/")
	if !m.editingSearch {
		t.Fatal("cannot edit empty search")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "c")
	if len(m.skillRows()) == 0 {
		t.Fatal("clear did not restore categories")
	}
	if strings.Contains(m.shortcuts(), "D Description") {
		t.Fatal("category advertises skill-only action")
	}
}
