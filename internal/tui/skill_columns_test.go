package tui

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestSkillTableInstallationValues(t *testing.T) {
	for _, width := range []int{24, 40, 80, 120, 180} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.catalog = selectionCatalog()
			m.page = 1
			m.width = width
			m.height = 40
			m.status.Observed = map[string][]string{"codex": {"commit-message"}}
			for _, s := range m.catalog.Skills {
				m.expanded[s.Category] = true
			}
			lines := m.selectionLines()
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
func TestSkillDetailsExplainDependencies(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog = selectionCatalog()
	roles := map[string]string{"ticket-to-plan": "requested", "plan-review": "required"}
	for _, state := range []string{"selected", "installed"} {
		m.status.Observed = map[string][]string{}
		if state == "installed" {
			m.status.Observed[m.provider()] = []string{"ticket-to-plan"}
		}
		want := "Required by the " + state + " ticket-to-plan skill"
		if got := m.skillDetails("plan-review", roles); got != want {
			t.Fatalf("details = %q, want %q", got, want)
		}
	}
	delete(roles, "ticket-to-plan")
	roles["plan-review"] = "retained"
	if got := m.skillDetails("plan-review", roles); got != "Previously installed; kept until explicitly removed" {
		t.Fatalf("retained helper explanation = %q", got)
	}
	roles["concise-output"] = "automatic"
	if got := m.skillDetails("concise-output", roles); got != "Included by Concise replies in Global settings" {
		t.Fatalf("automatic helper explanation = %q", got)
	}
}

func TestSkillStatusColumnsStayCloseToNames(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page, m.height = selectionCatalog(), 1, 40
	installed, reason := -1, -1
	for _, width := range []int{120, 180, 240} {
		m.width = width
		for _, query := range []string{"", "commit", "no matches"} {
			m.searches = map[string]string{m.provider(): query}
			for _, line := range m.selectionLines() {
				if !strings.Contains(line, "Skill / category") {
					continue
				}
				gotInstalled, gotReason := strings.Index(line, "Installed"), strings.Index(line, "Notes")
				if installed < 0 {
					installed, reason = gotInstalled, gotReason
					if installed != 7+m.skillColumnWidth()+2 || reason != installed+11 {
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
