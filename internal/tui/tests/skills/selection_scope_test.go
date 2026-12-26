package skills_test

import (
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestWorkflowSkillSelectionScope(t *testing.T) {
	for index, workflow := range session.Guides {
		t.Run(workflow.Name, func(t *testing.T) {
			m, _ := testkit.Workflow(t)
			m.Saved.Providers = []string{"codex", "claude"}
			m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: []string{"concise-output"}}
			m.Cursor = index
			m, _ = testkit.Press(m, "enter")
			m, _ = testkit.Press(m, "enter")
			m.Status.Observed["claude"] = []string{"concise-output"}
			m.Positions[1] = len(m.Catalog) * 2
			m, _ = testkit.Press(m, "enter")
			if m.Cursor < 0 || m.Cursor >= len(m.SkillRows()) {
				t.Fatalf("saved cursor outside workflow selection: %d", m.Cursor)
			}

			want := m.WorkflowSkills()
			var shown []string
			for _, r := range m.SkillRows() {
				if r.Provider != "codex" {
					t.Fatalf("unselected agent shown: %s", r.Provider)
				}
				for _, name := range r.Members {
					if !slices.Contains(want, name) {
						t.Fatalf("bulk action includes unrelated skill %s", name)
					}
				}
				if r.Name != "" {
					shown = append(shown, r.Name)
				}
			}
			slices.Sort(shown)
			slices.Sort(want)
			if !slices.Equal(shown, want) {
				t.Fatalf("shown skills = %v, want %v", shown, want)
			}
			if !strings.Contains(m.Breadcrumb(), workflow.Name+" › Set up required skills › Skills") {
				t.Fatalf("workflow breadcrumb lost: %s", m.Breadcrumb())
			}
			selection := strings.Join(m.SelectionLines(), "\n")
			if !strings.Contains(selection, "Install the skills below to use this workflow.\nSkills cannot be removed from this view.") {
				t.Fatal("workflow selection must explain required skills before the removal restriction")
			}
			for _, redundant := range []string{"installed ·", "to install", "Checked skills will", "Workflow:"} {
				if strings.Contains(selection, redundant) {
					t.Fatalf("workflow selection contains redundant text %q", redundant)
				}
			}
			m.Cursor = 0
			m, _ = testkit.Press(m, "left")
			if m.CategoryExpanded("codex", m.SkillRows()[0].Category) {
				t.Fatal("scoped category did not collapse")
			}
			m, _ = testkit.Press(m, "right")
			if !m.CategoryExpanded("codex", m.SkillRows()[0].Category) {
				t.Fatal("scoped category did not expand")
			}
			for _, size := range [][2]int{{40, 12}, {120, 40}} {
				m.Width, m.Height = size[0], size[1]
				for cursor := range len(m.SkillRows()) {
					m.Cursor = cursor
					view := m.View().Content
					if len(strings.Split(view, "\n")) > m.Height {
						t.Fatal("scoped view exceeds terminal height")
					}
					for _, line := range strings.Split(view, "\n") {
						if ansi.StringWidth(line) > m.Width {
							t.Fatal("scoped view exceeds terminal width")
						}
					}
				}
			}

			m.BeginInstallation()
			m.WorkflowSetup = false
			if m.SkillScope != nil || len(m.Catalog.Matching(m.SkillScope, "").Names()) != len(m.Catalog) {
				t.Fatal("normal installation retained workflow scope")
			}
		})
	}
}

func TestSkillScopeComposesWithSearch(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.SkillScope = []string{"ticket-to-plan", "plan-review"}
	m.Status.Observed = map[string][]string{"codex": {"commit-message", "plan-review"}}
	m.Draft.Requested = []string{"ticket-to-plan", "commit-message"}
	m.Searches = map[string]string{"codex": "review"}
	var shown []string
	for _, r := range m.SkillRows() {
		if r.Name != "" {
			shown = append(shown, r.Name)
		}
	}
	if !slices.Equal(shown, []string{"plan-review"}) {
		t.Fatalf("search escaped scope or lost helper: %v", shown)
	}
}
