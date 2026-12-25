package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestInputAreaStaysVisible(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {12, 2}, {18, 8}, {24, 12}, {40, 14}, {80, 24}, {109, 14}, {110, 14}, {120, 35}} {
		for _, path := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/path=%t", size, path), func(t *testing.T) {
				m, _ := readyModel(t, false)
				m.width, m.height, m.page = size[0], size[1], 1
				m.catalog = selectionCatalog()
				m.searchProvider, m.editingSearch = "codex", !path
				m.searches = map[string]string{"codex": strings.Repeat("日本語", 40)}
				if path {
					m.page, m.editingPath = 2, true
					m.outputPath = "/tmp/" + strings.Repeat("日本語", 40)
					m.pathCursor = len([]rune(m.outputPath))
				}
				check := func() {
					t.Helper()
					rows := strings.Split(ansi.Strip(m.View().Content), "\n")
					if len(rows) > m.height {
						t.Fatalf("height overflow: %d > %d", len(rows), m.height)
					}
					for _, row := range rows {
						if ansi.StringWidth(row) > m.width {
							t.Fatalf("width overflow: %q", row)
						}
					}
					index := m.height - 5
					if m.width < 20 || m.height < 10 {
						index = max(0, m.height-2)
						if m.layout().status {
							index--
						}
					}
					if !strings.Contains(rows[index], "│") {
						t.Fatalf("input cursor missing at row %d: %q", index, rows[index])
					}
					if m.width >= 40 && !strings.Contains(rows[index], map[bool]string{true: "Output path:", false: "Search skills:"}[path]) {
						t.Fatalf("input label missing: %q", rows[index])
					}
				}
				check()
				for _, key := range []string{"ctrl+u", "日本語", "backspace"} {
					m, _ = press(m, key)
					check()
				}
				m, _ = press(m, "esc")
				if m.inputActive() {
					t.Fatal("cancel retained input area")
				}
			})
		}
	}
}

func TestBottomInputPreservesEditingBehavior(t *testing.T) {
	for _, wizard := range []bool{false, true} {
		for _, scoped := range []bool{false, true} {
			m, b := readyModel(t, false)
			m.catalog, m.page, m.wizard = selectionCatalog(), 1, wizard
			if scoped {
				m.skillScope = []string{"ticket-to-plan"}
				m.workflowSetup = true
				m.workflowTargets = []string{"codex", "claude"}
			}
			m.draft.Providers = []string{"codex", "claude"}
			m.storeProvider()
			m, _ = press(m, "/")
			next, _ := m.Update(tea.PasteMsg{Content: "no matches q s ?"})
			m = next.(model)
			if m.searches["codex"] != "no matches q s ?" || m.searches["claude"] != "" || len(b.calls) != 0 {
				t.Fatal("typing activated controls or changed another agent")
			}
			m, _ = press(m, "enter")
			if m.inputActive() || m.searches["codex"] != "no matches q s ?" {
				t.Fatal("accept lost query or retained input")
			}
		}
	}
}

func TestInputCursorScrollsAtPathPositions(t *testing.T) {
	m, _ := readyModel(t, false)
	m.editingPath = true
	m.outputPath = strings.Repeat("日本語", 30) + "\x1b"
	for _, position := range []int{0, 1, 40, len([]rune(m.outputPath))} {
		m.pathCursor = position
		row := m.inputRow(30)
		if !strings.Contains(ansi.Strip(row), "│") || ansi.StringWidth(row) > 30 {
			t.Fatalf("cursor hidden at %d: %q", position, row)
		}
	}
}

func TestInputFrameStaysFixedWhileSearching(t *testing.T) {
	for _, width := range []int{40, 80, 110, 120} {
		m, _ := readyModel(t, false)
		m.width, m.height, m.page = width, 24, 1
		m.catalog = selectionCatalog()
		m, _ = press(m, "/")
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
			m.searches["codex"] = query
			if frame() != want {
				t.Fatal("search results moved pane dividers")
			}
		}
		m.searches["codex"] = "plan"
		t.Logf("Search layout at width %d:\n%s", width, ansi.Strip(m.View().Content))
	}
}
