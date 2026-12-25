package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFiltersRemainVisibleWhileBrowsing(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page, m.width, m.height = selectionCatalog(), 1, 120, 35
	m.draft.Providers = []string{"codex", "claude"}
	m.storeProvider()
	m, _ = press(m, "/")
	m.searches["codex"] = "plan"
	m, _ = press(m, "enter")
	m.searches["claude"] = "review"
	content := ansi.Strip(m.View().Content)
	for _, want := range []string{"Codex filter (focused): plan", "Claude Code filter: review"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q:\n%s", want, content)
		}
	}
	if m.inputActive() {
		t.Fatal("accepted filter still captures input")
	}
	m, _ = press(m, "/")
	m, _ = press(m, "ctrl+u")
	if m.searches["codex"] != "plan" {
		t.Fatal("removed Ctrl+u shortcut changed the search")
	}
	if strings.Contains(m.shortcuts(), "Ctrl+u") {
		t.Fatal("search help advertises removed shortcut")
	}
	m, _ = press(m, "backspace")
	m, _ = press(m, "esc")
	if m.searches["codex"] != "plan" {
		t.Fatal("cancel lost accepted filter")
	}
	m, _ = press(m, "c")
	if m.searches["codex"] != "" || m.searches["claude"] != "review" {
		t.Fatal("clear changed another agent")
	}
	m.searches["claude"] = "   "
	if m.fieldVisible() {
		t.Fatal("blank filters retain field")
	}
}

func TestPersistentFiltersFitTerminal(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {12, 2}, {18, 8}, {40, 14}, {80, 24}, {110, 24}, {120, 35}} {
		m, _ := readyModel(t, false)
		m.catalog, m.page, m.width, m.height = selectionCatalog(), 1, size[0], size[1]
		m.draft.Providers = []string{"codex", "claude"}
		m.storeProvider()
		m.searches = map[string]string{"codex": strings.Repeat("日本語", 40), "claude": "review"}
		rows := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(rows) > m.height {
			t.Fatalf("%v: height overflow: %d", size, len(rows))
		}
		for _, row := range rows {
			if ansi.StringWidth(row) > m.width {
				t.Fatalf("%v: width overflow: %q", size, row)
			}
		}
		m.setOverlayFlag(helpOverlay, true)
		if m.fieldVisible() {
			t.Fatal("filters visible in help")
		}
	}
}

func TestClearFilterShortcutAppliesToFocusedAgent(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), 1
	m.draft.Providers = []string{"codex", "claude"}
	m.storeProvider()

	m.searches = map[string]string{}

	for _, query := range []string{"", "   ", "plan"} {
		m.searches["codex"] = query
		m.searches["claude"] = "review"
		want := strings.TrimSpace(query) != ""
		if got := strings.Contains(m.shortcuts(), "c clear filter"); got != want {
			t.Fatalf("query %q: clear shortcut visible = %v, want %v", query, got, want)
		}
	}
	m, _ = press(m, "c")
	if m.searches["codex"] != "" || m.searches["claude"] != "review" {
		t.Fatal("clear must affect only the focused agent")
	}
	if strings.Contains(m.shortcuts(), "clear filter") {
		t.Fatal("clear shortcut remains after clearing")
	}
	m, _ = press(m, "/")
	m, _ = press(m, "c")
	if m.searches["codex"] != "c" {
		t.Fatal("c must remain text while editing search")
	}
}
