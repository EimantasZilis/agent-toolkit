package tui

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestWorkflowInstalledSkillsAreReadOnly(t *testing.T) {
	for index := range workflows {
		m, _ := workflowModel(t)
		m.cursor = index
		m.saved.Requested = []string{"concise-output", "commit-message"}
		m.status.Observed["codex"] = append([]string{"concise-output", "commit-message"}, m.workflowSkills()[0])
		m, _ = press(m, "enter")
		m, _ = press(m, "enter")
		before := clone(m.draft)
		for _, name := range m.status.Observed["codex"] {
			m.toggleSkill(name)
		}
		if !reflect.DeepEqual(before, m.draft) {
			t.Fatal("installed skill toggle changed draft")
		}
		for _, key := range []string{"a", "a", "enter", "enter"} {
			m.cursor = 0
			m, _ = press(m, key)
			for _, name := range before.Requested {
				if !slices.Contains(m.draft.Requested, name) {
					t.Fatalf("%s removed saved skill %s", key, name)
				}
			}
			if len(m.removed) != 0 {
				t.Fatalf("workflow staged removals: %v", m.removed)
			}
		}
		if !strings.Contains(strings.Join(m.selectionLines(), "\n"), "Installed") {
			t.Fatal("installed status missing")
		}
	}
}

func TestWorkflowMissingSelectionCanBeUndone(t *testing.T) {
	m, _ := workflowModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	before := clone(m.draft)
	m.toggleSkill("ticket-to-plan")
	if m.selected()["plan-review"] != "required" {
		t.Fatal("required helper not selected")
	}
	m.toggleSkill("plan-review")
	if m.selected()["plan-review"] != "required" {
		t.Fatal("required helper could be deselected")
	}
	m.toggleSkill("ticket-to-plan")
	if !slices.Equal(before.Requested, m.draft.Requested) || m.dirty() {
		t.Fatal("undo did not restore draft")
	}
}

func TestWorkflowPreviewRejectsRemoval(t *testing.T) {
	m, _ := workflowModel(t)
	m.workflowSetup = true
	next, _ := m.result(resultMsg{action: "preview", response: response{
		Operations: []operation{{Action: "remove", Name: "commit-message", Provider: "codex"}},
	}})
	got := next.(model)
	if !strings.Contains(got.err, "cannot remove") || len(got.dialogs) != 0 {
		t.Fatal("workflow removal preview was accepted")
	}
}

func TestWorkflowInstalledRowsKeepCheckboxAndCategoryPresentation(t *testing.T) {
	m, _ := workflowModel(t)
	m.saved.Requested = m.workflowSkills()
	m.status.Observed["codex"] = slices.Clone(m.saved.Requested)
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	m.width, m.height = 120, 40

	var category int
	for i, r := range m.skillRows() {
		if r.category != "" {
			category = i
			break
		}
	}
	m.cursor = 0
	skillFound, categoryFound := false, false
	for _, line := range m.selectionLines() {
		if strings.Contains(line, "ticket-to-plan") {
			skillFound = true
			if !strings.Contains(line, "[x]") {
				t.Fatal("installed skill lost its checked presentation")
			}
			if _, description := m.descriptionRows(line, 100); description {
				t.Fatal("installed skill rendered as a muted description")
			}
		}
		if strings.Contains(line, "▾ ") {
			categoryFound = true
			if !strings.Contains(line, "[x]") {
				t.Fatal("installed category lost its checked presentation")
			}
			if _, description := m.descriptionRows(line, 100); description {
				t.Fatal("category rendered as a muted description")
			}
		}
	}
	if !skillFound || !categoryFound {
		t.Fatal("workflow skills or categories missing")
	}
	m.cursor = category
	m, _ = press(m, "left")
	if m.categoryExpanded("codex", m.skillRows()[category].category) {
		t.Fatal("installed category cannot collapse")
	}
	m, _ = press(m, "right")
	if !m.categoryExpanded("codex", m.skillRows()[category].category) {
		t.Fatal("installed category cannot expand")
	}
}

func TestWorkflowEnterFoldsInstalledCategoryWithoutChangingSelection(t *testing.T) {
	m, _ := workflowModel(t)
	m.saved.Requested = m.workflowSkills()
	m.status.Observed["codex"] = slices.Clone(m.saved.Requested)
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	for i, r := range m.skillRows() {
		if r.category != "" {
			m.cursor = i
			break
		}
	}
	r := m.skillRows()[m.cursor]
	before := clone(m.draft)
	for _, key := range []string{"enter", "enter"} {
		wasExpanded := m.categoryExpanded(r.provider, r.category)
		m, _ = press(m, key)
		if m.categoryExpanded(r.provider, r.category) == wasExpanded {
			t.Fatalf("%q did not toggle category expansion", key)
		}
		if !reflect.DeepEqual(before, m.draft) || m.dirty() {
			t.Fatal("folding changed the installation selection")
		}
	}
}
