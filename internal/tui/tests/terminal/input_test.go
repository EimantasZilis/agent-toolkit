package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestInputAreaStaysVisible(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {12, 2}, {18, 8}, {24, 12}, {40, 14}, {80, 24}, {109, 14}, {110, 14}, {120, 35}} {
		for _, path := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/path=%t", size, path), func(t *testing.T) {
				m, _ := testkit.Ready(t, false)
				m.Width, m.Height, m.Page = size[0], size[1], 1
				m.Catalog = testkit.SelectionCatalog()
				m.SearchProvider, m.EditingSearch = "codex", !path
				m.Searches = map[string]string{"codex": strings.Repeat("日本語", 40)}
				if path {
					m.Page, m.EditingPath = 2, true
					m.OutputPath = "/tmp/" + strings.Repeat("日本語", 40)
					m.PathCursor = len([]rune(m.OutputPath))
				}
				check := func() {
					t.Helper()
					rows := strings.Split(ansi.Strip(m.View().Content), "\n")
					if len(rows) > m.Height {
						t.Fatalf("height overflow: %d > %d", len(rows), m.Height)
					}
					for _, row := range rows {
						if ansi.StringWidth(row) > m.Width {
							t.Fatalf("width overflow: %q", row)
						}
					}
					index := m.Height - 5
					if m.Width < 20 || m.Height < 10 {
						index = max(0, m.Height-2)
						if m.Layout().Status {
							index--
						}
					}
					if !strings.Contains(rows[index], "│") {
						t.Fatalf("input cursor missing at row %d: %q", index, rows[index])
					}
					if m.Width >= 40 && !strings.Contains(rows[index], map[bool]string{true: "Output path:", false: "Search skills:"}[path]) {
						t.Fatalf("input label missing: %q", rows[index])
					}
				}
				check()
				for _, key := range []string{"ctrl+u", "日本語", "backspace"} {
					m, _ = testkit.Press(m, key)
					check()
				}
				m, _ = testkit.Press(m, "esc")
				if m.InputActive() {
					t.Fatal("cancel retained input area")
				}
			})
		}
	}
}

func TestBottomInputPreservesEditingBehavior(t *testing.T) {
	for _, wizard := range []bool{false, true} {
		for _, scoped := range []bool{false, true} {
			m, b := testkit.Ready(t, false)
			m.Catalog, m.Page, m.Wizard = testkit.SelectionCatalog(), 1, wizard
			if scoped {
				m.SkillScope = []string{"ticket-to-plan"}
				m.WorkflowSetup = true
				m.WorkflowTargets = []string{"codex", "claude"}
			}
			m.Draft.Providers = []string{"codex", "claude"}
			m.StoreProvider()
			m, _ = testkit.Press(m, "/")
			next, _ := m.Update(tea.PasteMsg{Content: "no matches q s ?"})
			m = next.(app.Model)
			if m.Searches["codex"] != "no matches q s ?" || m.Searches["claude"] != "" || len(b.Calls) != 0 {
				t.Fatal("typing activated controls or changed another agent")
			}
			m, _ = testkit.Press(m, "enter")
			if m.InputActive() || m.Searches["codex"] != "no matches q s ?" {
				t.Fatal("accept lost query or retained input")
			}
		}
	}
}

func TestInputCursorScrollsAtPathPositions(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.EditingPath = true
	m.OutputPath = strings.Repeat("日本語", 30) + "\x1b"
	for _, position := range []int{0, 1, 40, len([]rune(m.OutputPath))} {
		m.PathCursor = position
		row := m.InputRow(30)
		if !strings.Contains(ansi.Strip(row), "│") || ansi.StringWidth(row) > 30 {
			t.Fatalf("cursor hidden at %d: %q", position, row)
		}
	}
}

func TestInputFrameStaysFixedWhileSearching(t *testing.T) {
	for _, width := range []int{40, 80, 110, 120} {
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height, m.Page = width, 24, 1
		m.Catalog = testkit.SelectionCatalog()
		m, _ = testkit.Press(m, "/")
		frame := func() string {
			var rules []string
			for i, row := range strings.Split(ansi.Strip(m.View().Content), "\n") {
				if strings.HasPrefix(row, "├") {
					rules = append(rules, fmt.Sprintf("%d:%s", i, row))
				}
			}
			return strings.Join(rules, "\n")
		}
		want := frame()
		for _, query := range []string{"", "plan", "no matches", strings.Repeat("日本語", 40)} {
			m.Searches["codex"] = query
			if frame() != want {
				t.Fatal("search results moved pane dividers")
			}
		}
		m.Searches["codex"] = "plan"
		t.Logf("Search layout at width %d:\n%s", width, ansi.Strip(m.View().Content))
	}
}
