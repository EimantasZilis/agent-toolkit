package skills_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestSkillTableInstallationValues(t *testing.T) {
	for _, width := range []int{24, 40, 80, 120, 180} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Catalog = testkit.SelectionCatalog()
			m.Page = 1
			m.Width = width
			m.Height = 40
			m.Status.Observed = map[string][]string{"codex": {"commit-message"}}
			for _, s := range m.Catalog {
				m.Expanded[s.Category] = true
			}
			lines := m.SelectionLines()
			column := -1
			found := 0
			for _, line := range lines {
				if strings.Contains(line, "Skill / category") {
					column = strings.Index(line, "Installed")
					continue
				}
				if !strings.Contains(line, "[") || strings.Contains(line, "[Codex]") {
					continue
				}
				if ansi.StringWidth(line) > width-4 {
					t.Fatalf("overflow: %q", line)
				}
				if column < 0 {
					continue
				}
				cell := strings.TrimSpace(ansi.Cut(line, column, column+9))
				if strings.ContainsAny(line, "▾▸") {
					if cell != "" {
						t.Fatalf("category installed value: %q", line)
					}
				} else {
					found++
					want := ""
					if strings.Contains(line, "commit-message") {
						want = "✓"
					}
					if cell != want {
						t.Fatalf("installed=%q want %q: %s", cell, want, line)
					}
					if want == "✓" && ansi.StringWidth(line[:strings.Index(line, "✓")]) != column+4 {
						t.Fatalf("installed tick is not centered: %q", line)
					}
				}
			}
			if width >= 40 && found != 4 {
				t.Fatalf("missing skills: %v", lines)
			}
		})
	}
}

func TestSkillGroupInstallationValue(t *testing.T) {
	for _, tc := range []struct {
		name     string
		observed []string
		expanded bool
		search   string
		want     string
	}{
		{name: "collapsed with none installed"},
		{name: "collapsed with some installed", observed: []string{"commit-message"}},
		{name: "collapsed with all installed", observed: []string{"commit-message", "concise-output"}, want: "✓"},
		{name: "expanded with some installed", observed: []string{"commit-message"}, expanded: true},
		{name: "expanded with all installed", observed: []string{"commit-message", "concise-output"}, expanded: true, want: "✓"},
		{name: "search hides missing skill", observed: []string{"commit-message"}, search: "commit"},
		{name: "search with all installed", observed: []string{"commit-message", "concise-output"}, search: "commit", want: "✓"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Catalog, m.Page, m.Width, m.Height = testkit.SelectionCatalog(), 1, 80, 40
			m.Status.Observed = map[string][]string{m.Provider(): tc.observed}
			m.Expanded["productivity"] = tc.expanded
			m.Searches = map[string]string{m.Provider(): tc.search}
			label := "▸ Productivity"
			if tc.expanded || tc.search != "" {
				label = "▾ Productivity"
			}

			column := -1
			for _, line := range m.SelectionLines() {
				if strings.Contains(line, "Skill / category") {
					column = strings.Index(line, "Installed")
				}
				if column >= 0 && strings.Contains(line, label) {
					if got := strings.TrimSpace(ansi.Cut(line, column, column+9)); got != tc.want {
						t.Fatalf("group installed value = %q, want %q", got, tc.want)
					}
					return
				}
			}
			t.Fatalf("missing %q row or Installed column", label)
		})
	}
}

func TestSkillStatusColumnsStayCloseToNames(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page, m.Height = testkit.SelectionCatalog(), 1, 40
	installed, reason := -1, -1
	for _, width := range []int{120, 180, 240} {
		m.Width = width
		for _, query := range []string{"", "commit", "no matches"} {
			m.Searches = map[string]string{m.Provider(): query}
			for _, line := range m.SelectionLines() {
				if !strings.Contains(line, "Skill / category") {
					continue
				}
				gotInstalled, gotReason := strings.Index(line, "Installed"), strings.Index(line, "Notes")
				if installed < 0 {
					installed, reason = gotInstalled, gotReason
					if installed != 7+m.Catalog.LabelWidth(m.SkillScope)+2 || reason != installed+11 {
						t.Fatalf("unexpected column spacing: %q", line)
					}
				}
				if gotInstalled != installed || gotReason != reason {
					t.Fatalf("width %d, query %q moved columns: %q", width, query, line)
				}
			}
		}
	}
}
