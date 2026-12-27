package skills_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestFiltersRemainVisibleWhileBrowsing(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page, m.Width, m.Height = testkit.SelectionCatalog(), 1, 120, 35
	m.Draft.Providers = []string{"codex", "claude"}
	m.StoreProvider()
	m, _ = testkit.Press(m, "/")
	m.Searches["codex"] = "plan"
	m, _ = testkit.Press(m, "enter")
	m.Searches["claude"] = "review"
	content := ansi.Strip(m.View().Content)
	for _, want := range []string{"Codex filter (focused): plan", "Claude Code filter: review"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q:\n%s", want, content)
		}
	}
	if m.InputActive() {
		t.Fatal("accepted filter still captures input")
	}
	m, _ = testkit.Press(m, "/")
	m, _ = testkit.Press(m, "ctrl+u")
	if m.Searches["codex"] != "plan" {
		t.Fatal("removed Ctrl+u shortcut changed the search")
	}
	if strings.Contains(m.Shortcuts(), "Ctrl+u") {
		t.Fatal("search help advertises removed shortcut")
	}
	m, _ = testkit.Press(m, "backspace")
	m, _ = testkit.Press(m, "esc")
	if m.Searches["codex"] != "plan" {
		t.Fatal("cancel lost accepted filter")
	}
	m, _ = testkit.Press(m, "c")
	if m.Searches["codex"] != "" || m.Searches["claude"] != "review" {
		t.Fatal("clear changed another agent")
	}
	m.Searches["claude"] = "   "
	if m.FieldVisible() {
		t.Fatal("blank filters retain field")
	}
}

func TestPersistentFiltersFitTerminal(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {12, 2}, {18, 8}, {40, 14}, {80, 24}, {110, 24}, {120, 35}} {
		m, _ := testkit.Ready(t, false)
		m.Catalog, m.Page, m.Width, m.Height = testkit.SelectionCatalog(), 1, size[0], size[1]
		m.Draft.Providers = []string{"codex", "claude"}
		m.StoreProvider()
		m.Searches = map[string]string{"codex": strings.Repeat("日本語", 40), "claude": "review"}
		rows := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(rows) > m.Height {
			t.Fatalf("%v: height overflow: %d", size, len(rows))
		}
		for _, row := range rows {
			if ansi.StringWidth(row) > m.Width {
				t.Fatalf("%v: width overflow: %q", size, row)
			}
		}
		m.SetOverlayFlag(session.HelpOverlay, true)
		if m.FieldVisible() {
			t.Fatal("filters visible in help")
		}
	}
}

func TestClearFilterShortcutAppliesToFocusedAgent(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Draft.Providers = []string{"codex", "claude"}
	m.StoreProvider()

	m.Searches = map[string]string{}

	for _, query := range []string{"", "   ", "plan"} {
		m.Searches["codex"] = query
		m.Searches["claude"] = "review"
		want := strings.TrimSpace(query) != ""
		if got := strings.Contains(m.Shortcuts(), "c clear filter"); got != want {
			t.Fatalf("query %q: clear shortcut visible = %v, want %v", query, got, want)
		}
	}
	m, _ = testkit.Press(m, "c")
	if m.Searches["codex"] != "" || m.Searches["claude"] != "review" {
		t.Fatal("clear must affect only the focused agent")
	}
	if strings.Contains(m.Shortcuts(), "clear filter") {
		t.Fatal("clear shortcut remains after clearing")
	}
	m, _ = testkit.Press(m, "/")
	m, _ = testkit.Press(m, "c")
	if m.Searches["codex"] != "c" {
		t.Fatal("c must remain text while editing search")
	}
}
