package tui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/charmbracelet/x/ansi"
)

func TestSkillDescriptionOmitsInstallationStatus(t *testing.T) {
	for _, installed := range []bool{false, true} {
		for _, selected := range []bool{false, true} {
			t.Run(fmt.Sprintf("installed=%t/selected=%t", installed, selected), func(t *testing.T) {
				m, _ := readyModel(t, false)
				m.catalog, m.page = selectionCatalog(), 1
				m.catalog.Skills[0].Description = "Create an implementation plan."
				m.expanded["scoping"] = true
				m.draft.Requested = nil
				if selected {
					m.draft.Requested = []string{"ticket-to-plan"}
				}
				m.status.Observed = map[string][]string{}
				if installed {
					m.status.Observed["codex"] = []string{"ticket-to-plan"}
				}
				for i, row := range m.skillRows() {
					if row.name == "ticket-to-plan" {
						m.cursor = i
					}
				}
				for _, width := range []int{40, 72} {
					view := ansi.Strip(strings.Join(m.skillDescriptionRows(width), "\n"))
					if !strings.Contains(view, m.catalog.Skills[0].Description) {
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
		m, b := readyModel(t, false)
		m.width, m.height, m.page, m.catalog = width, 24, skillsPage, selectionCatalog()
		m.catalog.Skills[0].Description = strings.Repeat("Long description text. ", 100) + "LASTWORD"
		m.expanded["scoping"] = true
		for i, row := range m.skillRows() {
			if row.name == m.catalog.Skills[0].Name {
				m.cursor = i
			}
		}
		before, draft, cursor := m.View().Content, clone(m.draft), m.cursor
		if strings.Contains(m.shortcuts(), "D Description") {
			t.Fatal("obsolete shortcut")
		}
		for i := 0; i < 200; i++ {
			m, _ = press(m, "pgdown")
		}
		if !strings.Contains(m.View().Content, "LASTWORD") {
			t.Fatal("end of description inaccessible")
		}
		if m.cursor != cursor || !reflect.DeepEqual(draft, m.draft) || len(b.calls) != 0 {
			t.Fatal("description scroll changed selection")
		}
		for i := 0; i < 200; i++ {
			m, _ = press(m, "pgup")
		}
		if m.View().Content != before {
			t.Fatal("scroll did not restore preview")
		}
		m, _ = press(m, "up")
		if m.descriptionScroll != 0 {
			t.Fatal("selection did not reset preview")
		}
	}
}

func TestWorkflowOmitsManagementDetails(t *testing.T) {
	m, _ := workflowModel(t)
	m.draft.Requested = []string{"ticket-to-plan"}
	m.status.Observed["codex"] = []string{"ticket-to-plan"}
	roles := m.selected()
	if !strings.Contains(m.skillDetails("plan-review", roles), "Required by the installed ticket-to-plan skill") {
		t.Fatal("management dependency explanation missing")
	}
	for _, workflow := range workflows {
		t.Run(workflow.name, func(t *testing.T) {
			m.workflowSetup = true
			for _, role := range []string{"requested", "required", "retained", "automatic", ""} {
				if got := m.skillDetails("plan-review", map[string]string{"plan-review": role}); got != "" {
					t.Fatalf("workflow includes unhelpful details for %q: %s", role, got)
				}
			}
		})
	}
}

func TestSkillGroupDescriptionsAndStablePanes(t *testing.T) {
	c, err := catalog.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{40, 80, 110, 180} {
		m, _ := readyModel(t, false)
		m.catalog, m.page, m.width, m.height = catalogResponse(c), skillsPage, width, 30
		for _, item := range m.catalog.Skills {
			m.expanded[item.Category] = true
		}
		height := -1
		for i, r := range m.skillRows() {
			m.cursor = i
			rows := m.bodyRows(width - 4)
			if height < 0 {
				height = len(rows)
			}
			if len(rows) != height {
				t.Fatal("selection changed pane height")
			}
			if r.category != "" {
				description := skillGroupDescription(r.category)
				if strings.HasPrefix(description, "Skills grouped under") {
					t.Fatalf("group %s has no purpose description", r.category)
				}
				text := strings.Join(strings.Fields(ansi.Strip(strings.Join(m.skillDescriptionRows(width), " "))), " ")
				if !strings.Contains(text, description) {
					t.Fatalf("group description missing: %s", r.category)
				}
			}
			for _, line := range rows {
				if ansi.StringWidth(line) > width-4 {
					t.Fatalf("pane overflow at %d: %s", width, line)
				}
			}
		}
		m.catalog.Skills = nil
		if len(m.bodyRows(width-4)) != height {
			t.Fatal("empty result changed pane height")
		}
	}
}
