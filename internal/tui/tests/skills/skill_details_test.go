package skills_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/screen"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestSkillDescriptionOmitsInstallationStatus(t *testing.T) {
	for _, installed := range []bool{false, true} {
		for _, selected := range []bool{false, true} {
			t.Run(fmt.Sprintf("installed=%t/selected=%t", installed, selected), func(t *testing.T) {
				m, _ := testkit.Ready(t, false)
				m.Catalog, m.Page = testkit.SelectionCatalog(), 1
				m.Catalog[0].Description = "Create an implementation plan."
				m.Expanded["scoping"] = true
				m.Draft.Requested = nil
				if selected {
					m.Draft.Requested = []string{"ticket-to-plan"}
				}
				m.Status.Observed = map[string][]string{}
				if installed {
					m.Status.Observed["codex"] = []string{"ticket-to-plan"}
				}
				for i, row := range m.SkillRows() {
					if row.Name == "ticket-to-plan" {
						m.Cursor = i
					}
				}
				for _, width := range []int{40, 72} {
					view := ansi.Strip(strings.Join(m.SkillDescriptionRows(width), "\n"))
					if !strings.Contains(view, m.Catalog[0].Description) {
						t.Fatalf("description missing at width %d:\n%s", width, view)
					}
					for _, unwanted := range []string{`\n`, "Current status:", "Status after apply:", "Installed:", "After apply:"} {
						if strings.Contains(view, unwanted) {
							t.Fatalf("description includes %q:\n%s", unwanted, view)
						}
					}
				}
			})
		}
	}
}

func TestSkillDescriptionPanePreservesBrowsing(t *testing.T) {
	for _, width := range []int{40, 80, 109, 110, 150} {
		m, b := testkit.Ready(t, false)
		m.Width, m.Height, m.Page, m.Catalog = width, 24, session.SkillsPage, testkit.SelectionCatalog()
		m.Catalog[0].Description = strings.Repeat("Long description text. ", 100) + "LASTWORD"
		m.Expanded["scoping"] = true
		for i, row := range m.SkillRows() {
			if row.Name == m.Catalog[0].Name {
				m.Cursor = i
			}
		}
		before, draft, cursor := m.View().Content, m.Draft.Clone(), m.Cursor
		if strings.Contains(m.Shortcuts(), "D Description") {
			t.Fatal("obsolete shortcut")
		}
		for i := 0; i < 200; i++ {
			m, _ = testkit.Press(m, "pgdown")
		}
		if !strings.Contains(m.View().Content, "LASTWORD") {
			t.Fatal("end of description inaccessible")
		}
		if m.Cursor != cursor || !reflect.DeepEqual(draft, m.Draft) || len(b.Calls) != 0 {
			t.Fatal("description scroll changed selection")
		}
		for i := 0; i < 200; i++ {
			m, _ = testkit.Press(m, "pgup")
		}
		if m.View().Content != before {
			t.Fatal("scroll did not restore preview")
		}
		m, _ = testkit.Press(m, "up")
		if m.DescriptionScroll != 0 {
			t.Fatal("selection did not reset preview")
		}
	}
}

func TestWorkflowOmitsManagementDetails(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.Draft.Requested = []string{"ticket-to-plan"}
	m.Status.Observed["codex"] = []string{"ticket-to-plan"}
	roles := m.Selected()
	if !strings.Contains(m.SkillDetails("plan-review", roles), "Required by the installed ticket-to-plan skill") {
		t.Fatal("management dependency explanation missing")
	}
	for _, workflow := range session.Guides {
		t.Run(workflow.Name, func(t *testing.T) {
			m.WorkflowSetup = true
			for _, role := range []string{"requested", "required", "retained", "automatic", ""} {
				if got := m.SkillDetails("plan-review", map[string]string{"plan-review": role}); got != "" {
					t.Fatalf("workflow includes unhelpful details for %q: %s", role, got)
				}
			}
		})
	}
}

func TestSkillGroupDescriptionsAndStablePanes(t *testing.T) {
	c, err := catalog.Load(testkit.SourceRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{40, 80, 110, 180} {
		m, _ := testkit.Ready(t, false)
		m.Catalog, m.Page, m.Width, m.Height = skills.FromCatalog(c), session.SkillsPage, width, 30
		for _, item := range m.Catalog {
			m.Expanded[item.Category] = true
		}
		height := -1
		for i, r := range m.SkillRows() {
			m.Cursor = i
			rows := m.BodyRows(width - 4)
			if height < 0 {
				height = len(rows)
			}
			if len(rows) != height {
				t.Fatal("selection changed pane height")
			}
			if r.Category != "" {
				description := screen.SkillGroupDescription(r.Category)
				if strings.HasPrefix(description, "Skills grouped under") {
					t.Fatalf("group %s has no purpose description", r.Category)
				}
				text := strings.Join(strings.Fields(ansi.Strip(strings.Join(m.SkillDescriptionRows(width), " "))), " ")
				if !strings.Contains(text, description) {
					t.Fatalf("group description missing: %s", r.Category)
				}
			}
			for _, line := range rows {
				if ansi.StringWidth(line) > width-4 {
					t.Fatalf("pane overflow at %d: %s", width, line)
				}
			}
		}
		m.Catalog = nil
		if len(m.BodyRows(width-4)) != height {
			t.Fatal("empty result changed pane height")
		}
	}
}
