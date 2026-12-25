package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWorkflowSkillSelectionScope(t *testing.T) {
	for index, workflow := range workflows {
		t.Run(workflow.name, func(t *testing.T) {
			m, _ := workflowModel(t)
			m.saved.Providers = []string{"codex", "claude"}
			m.saved.Requested = []string{"concise-output"}
			m.cursor = index
			m, _ = press(m, "enter")
			m, _ = press(m, "enter")
			m.status.Observed["claude"] = []string{"concise-output"}
			m.positions[1] = len(m.catalog.Skills) * 2
			m, _ = press(m, "enter")
			if m.cursor < 0 || m.cursor >= len(m.skillRows()) {
				t.Fatalf("saved cursor outside workflow selection: %d", m.cursor)
			}

			want := m.workflowSkills()
			var shown []string
			for _, r := range m.skillRows() {
				if r.provider != "codex" {
					t.Fatalf("unselected agent shown: %s", r.provider)
				}
				for _, name := range r.members {
					if !slices.Contains(want, name) {
						t.Fatalf("bulk action includes unrelated skill %s", name)
					}
				}
				if r.name != "" {
					shown = append(shown, r.name)
				}
			}
			slices.Sort(shown)
			slices.Sort(want)
			if !slices.Equal(shown, want) {
				t.Fatalf("shown skills = %v, want %v", shown, want)
			}
			if !strings.Contains(m.breadcrumb(), workflow.name+" › Set up required skills › Skills") {
				t.Fatalf("workflow breadcrumb lost: %s", m.breadcrumb())
			}
			selection := strings.Join(m.selectionLines(), "\n")
			if !strings.Contains(selection, "Install the skills below to use this workflow.\nSkills cannot be removed from this view.") {
				t.Fatal("workflow selection must explain required skills before the removal restriction")
			}
			for _, redundant := range []string{"installed ·", "to install", "Checked skills will", "Workflow:"} {
				if strings.Contains(selection, redundant) {
					t.Fatalf("workflow selection contains redundant text %q", redundant)
				}
			}
			m.cursor = 0
			m, _ = press(m, "left")
			if m.categoryExpanded("codex", m.skillRows()[0].category) {
				t.Fatal("scoped category did not collapse")
			}
			m, _ = press(m, "right")
			if !m.categoryExpanded("codex", m.skillRows()[0].category) {
				t.Fatal("scoped category did not expand")
			}
			for _, size := range [][2]int{{40, 12}, {120, 40}} {
				m.width, m.height = size[0], size[1]
				for cursor := range len(m.skillRows()) {
					m.cursor = cursor
					view := m.View().Content
					if len(strings.Split(view, "\n")) > m.height {
						t.Fatal("scoped view exceeds terminal height")
					}
					for _, line := range strings.Split(view, "\n") {
						if ansi.StringWidth(line) > m.width {
							t.Fatal("scoped view exceeds terminal width")
						}
					}
				}
			}

			m.beginInstallation()
			m.workflowSetup = false
			if m.skillScope != nil || len(m.scopedSkillNames()) != len(m.catalog.Skills) {
				t.Fatal("normal installation retained workflow scope")
			}
		})
	}
}

func TestSkillScopeComposesWithSearch(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page = selectionCatalog(), 1
	m.skillScope = []string{"ticket-to-plan", "plan-review"}
	m.status.Observed = map[string][]string{"codex": {"commit-message", "plan-review"}}
	m.draft.Requested = []string{"ticket-to-plan", "commit-message"}
	m.searches = map[string]string{"codex": "review"}
	var shown []string
	for _, r := range m.skillRows() {
		if r.name != "" {
			shown = append(shown, r.name)
		}
	}
	if !slices.Equal(shown, []string{"plan-review"}) {
		t.Fatalf("search escaped scope or lost helper: %v", shown)
	}
}
