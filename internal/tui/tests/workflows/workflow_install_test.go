package workflows_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestWorkflowInstalledSkillsAreReadOnly(t *testing.T) {
	for index := range session.Guides {
		m, _ := testkit.Workflow(t)
		m.Cursor = index
		m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: []string{"concise-output", "commit-message"}}
		m.Status.Observed["codex"] = append([]string{"concise-output", "commit-message"}, m.WorkflowSkills()[0])
		m, _ = testkit.Press(m, "enter")
		m, _ = testkit.Press(m, "enter")
		before := m.Draft.Clone()
		for _, name := range m.Status.Observed["codex"] {
			m.ToggleSkill(name)
		}
		if !reflect.DeepEqual(before, m.Draft) {
			t.Fatal("installed skill toggle changed draft")
		}
		for _, key := range []string{"a", "a", "enter", "enter"} {
			m.Cursor = 0
			m, _ = testkit.Press(m, key)
			for _, name := range before.Requested {
				if !slices.Contains(m.Draft.Requested, name) {
					t.Fatalf("%s removed saved skill %s", key, name)
				}
			}
			if len(m.Removed) != 0 {
				t.Fatalf("workflow staged removals: %v", m.Removed)
			}
		}
		if !strings.Contains(strings.Join(m.SelectionLines(), "\n"), "Installed") {
			t.Fatal("installed status missing")
		}
	}
}

func TestWorkflowMissingSelectionCanBeUndone(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	before := m.Draft.Clone()
	m.ToggleSkill("ticket-to-plan")
	if m.Selected()["plan-review"] != "required" {
		t.Fatal("required helper not selected")
	}
	m.ToggleSkill("plan-review")
	if m.Selected()["plan-review"] != "required" {
		t.Fatal("required helper could be deselected")
	}
	m.ToggleSkill("ticket-to-plan")
	if !slices.Equal(before.Requested, m.Draft.Requested) || m.Dirty() {
		t.Fatal("undo did not restore draft")
	}
}

func TestWorkflowPreviewRejectsRemoval(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.WorkflowSetup = true
	got, _ := m.Result(app.Result{Action: "preview", Preview: install.Preview{
		Operations: []install.Operation{{Action: "remove", Name: "commit-message", Provider: "codex"}},
	}})
	if !strings.Contains(got.Err, "cannot remove") || len(got.Dialogs) != 0 {
		t.Fatal("workflow removal preview was accepted")
	}
}

func TestWorkflowInstalledRowsKeepCheckboxAndCategoryPresentation(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: m.WorkflowSkills()}
	m.Status.Observed["codex"] = slices.Clone(m.Saved.ForProvider("codex").Requested)
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	m.Width, m.Height = 120, 40

	var category int
	for i, r := range m.SkillRows() {
		if r.Category != "" {
			category = i
			break
		}
	}
	m.Cursor = 0
	skillFound, categoryFound := false, false
	for _, block := range m.SelectionBlocks() {
		line := block.Text
		if strings.Contains(line, "ticket-to-plan") {
			skillFound = true
			if !strings.Contains(line, "[x]") {
				t.Fatal("installed skill lost its checked presentation")
			}
			if block.Kind != render.SkillBlock {
				t.Fatal("installed skill rendered as a muted description")
			}
		}
		if strings.Contains(line, "▾ ") {
			categoryFound = true
			if !strings.Contains(line, "[x]") {
				t.Fatal("installed category lost its checked presentation")
			}
			if block.Kind != render.SkillBlock {
				t.Fatal("category rendered as a muted description")
			}
		}
	}
	if !skillFound || !categoryFound {
		t.Fatal("workflow skills or categories missing")
	}
	m.Cursor = category
	m, _ = testkit.Press(m, "left")
	if m.CategoryExpanded("codex", m.SkillRows()[category].Category) {
		t.Fatal("installed category cannot collapse")
	}
	m, _ = testkit.Press(m, "right")
	if !m.CategoryExpanded("codex", m.SkillRows()[category].Category) {
		t.Fatal("installed category cannot expand")
	}
}

func TestWorkflowEnterFoldsInstalledCategoryWithoutChangingSelection(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: m.WorkflowSkills()}
	m.Status.Observed["codex"] = slices.Clone(m.Saved.ForProvider("codex").Requested)
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	for i, r := range m.SkillRows() {
		if r.Category != "" {
			m.Cursor = i
			break
		}
	}
	r := m.SkillRows()[m.Cursor]
	before := m.Draft.Clone()
	for _, key := range []string{"enter", "enter"} {
		wasExpanded := m.CategoryExpanded(r.Provider, r.Category)
		m, _ = testkit.Press(m, key)
		if m.CategoryExpanded(r.Provider, r.Category) == wasExpanded {
			t.Fatalf("%q did not toggle category expansion", key)
		}
		if !reflect.DeepEqual(before, m.Draft) || m.Dirty() {
			t.Fatal("folding changed the installation selection")
		}
	}
}
