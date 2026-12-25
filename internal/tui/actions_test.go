package tui

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func hasAction(m model, id actionID, advertised bool) bool {
	return slices.ContainsFunc(availableActions(m.contextActions(), advertised), func(a contextualAction) bool { return a.id == id })
}

func TestActionsCategorySpaceAndReadOnlyCatalog(t *testing.T) {
	m, b := journeyModel(t)
	m = journeyKeys(m, "down", "enter")
	if !hasAction(m, actionExpand, true) || !hasAction(m, actionGroup, true) {
		t.Fatal("category controls undiscoverable")
	}
	before := clone(m.draft)
	m = journeyKeys(m, "space")
	if reflect.DeepEqual(before, m.draft) || len(b.calls) != 0 {
		t.Fatal("Space did not stage matching category skills locally")
	}
	if !slices.ContainsFunc(m.contextActions(), func(a contextualAction) bool {
		return a.id == actionGroup && a.available && a.label == "Space deselect matches"
	}) {
		t.Fatal("category action did not describe its new result")
	}

	m = journeyKeys(m, "enter", "down")
	if !hasAction(m, actionToggle, true) {
		t.Fatal("skill toggle unavailable")
	}
	m.catalogOnly = true
	before = clone(m.draft)
	for _, id := range []actionID{actionToggle, actionGroup, actionBulk, actionSave} {
		if hasAction(m, id, true) {
			t.Fatalf("catalog advertises mutation %d", id)
		}
	}
	m = journeyKeys(m, "space", "a", "s")
	if !reflect.DeepEqual(before, m.draft) || len(b.calls) != 0 {
		t.Fatal("catalog mutation escaped dispatch")
	}
}

func TestActionsProtectedHelpersExplainWithoutAdvertisingMutation(t *testing.T) {
	for _, kind := range []string{"required", "automatic"} {
		t.Run(kind, func(t *testing.T) {
			m, b := journeyModel(t)
			if kind == "required" {
				m.saved.Requested = []string{"ticket-to-plan"}
			} else {
				m.saved.Concise = true
			}
			m.resetDraft()
			m.openSkills(homePage)
			name := "plan-review"
			if kind == "automatic" {
				name = "concise-output"
			}
			m = searchStatusSkill(m, name)
			before := clone(m.draft)
			if hasAction(m, actionToggle, true) || hasAction(m, actionExplain, true) || !hasAction(m, actionExplain, false) {
				t.Fatal("protected action advertised as mutation")
			}
			m = journeyKeys(m, "enter")
			if !reflect.DeepEqual(m.draft, before) || m.noticeKind != feedbackAttention || len(b.calls) != 0 {
				t.Fatal("protected action lost explanation or mutated")
			}
		})
	}
}

func TestActionProjectionDoesNotMutateDraftOrInventBulkWork(t *testing.T) {
	m, _ := journeyModel(t)
	m.saved.Concise = true
	m.catalog.Skills = []skill{{Name: "concise-output", Category: "productivity"}}
	m.openSkills(homePage)
	before := clone(m.draft)
	m.setNotice("Keep this feedback", feedbackSuccess)
	for range 3 {
		_ = m.shortcuts()
		_ = m.helpLines()
		_ = m.contextActions()
	}
	if !reflect.DeepEqual(before, m.draft) || m.notice != "Keep this feedback" || m.noticeKind != feedbackSuccess {
		t.Fatal("action projection changed draft or feedback")
	}
	if hasAction(m, actionBulk, true) || hasAction(m, actionGroup, true) {
		t.Fatal("automatic-only selection advertises a no-op")
	}
}

func TestActionFooterKeepsPrimaryControlsAndCompleteCommands(t *testing.T) {
	m, _ := journeyModel(t)
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	for _, width := range []int{36, 40, 76, 80} {
		footer := m.actionFooter(width, true)
		for _, id := range []actionID{actionToggle, actionSave, actionBack, actionQuit} {
			a := availableActions(m.contextActions(), true)
			item := a[slices.IndexFunc(a, func(a contextualAction) bool { return a.id == id })]
			if !strings.Contains(footer, item.label) && !strings.Contains(footer, item.compact) {
				t.Fatalf("width %d hides primary action %d: %q", width, id, footer)
			}
		}
		if ansi.StringWidth(footer) > width || strings.Contains(footer, "…") {
			t.Fatal("footer clipped a command")
		}
		for _, label := range strings.Split(footer, " · ") {
			if !slices.ContainsFunc(m.contextActions(), func(a contextualAction) bool {
				return a.available && !a.hidden && (label == a.label || label == a.compact)
			}) {
				t.Fatalf("unrecognized partial label %q", label)
			}
		}
	}
	if !strings.Contains(strings.Join(m.helpLines(), "\n"), "search skills") {
		t.Fatal("omitted secondary action disappeared from Help")
	}
}

func TestActionEditorsKeepCommandCharactersAsText(t *testing.T) {
	for _, path := range []bool{false, true} {
		m, b := journeyModel(t)
		if path {
			m.page = settingsPage
			m.editingPath = true
			m.outputPath = "/tmp/"
			m.originalPath = m.outputPath
			m.pathCursor = len([]rune(m.outputPath))
		} else {
			m.openSkills(homePage)
			m = journeyKeys(m, "/")
		}
		if hasAction(m, actionQuit, false) || hasAction(m, actionApply, false) || hasAction(m, actionSave, false) {
			t.Fatal("editor allows external commands")
		}
		next, _ := m.Update(tea.KeyPressMsg{Text: "q?s"})
		m = next.(model)
		next, _ = m.Update(tea.PasteMsg{Content: " /a y"})
		m = next.(model)
		value := m.searches[m.searchProvider]
		if path {
			value = m.outputPath
		}
		if !strings.Contains(value, "q?s /a y") || len(b.calls) != 0 {
			t.Fatal("editor text activated a command")
		}
		if hasAction(m, actionClearInput, true) != path {
			t.Fatal("clear availability disagrees with editor")
		}
		if path {
			m = journeyKeys(m, "ctrl+u")
			if m.outputPath != "" || hasAction(m, actionClearInput, true) {
				t.Fatal("path clear did not clear or remained available")
			}
		} else {
			before := value
			m = journeyKeys(m, "ctrl+u")
			if m.searches[m.searchProvider] != before {
				t.Fatal("search accepted unsupported clear")
			}
		}
		m = journeyKeys(m, "esc")
		if m.inputActive() || len(b.calls) != 0 {
			t.Fatal("restore retained editor or performed I/O")
		}
	}
}

func TestActionReviewKeysCannotEscapeIntoPageCommands(t *testing.T) {
	m, b := journeyModel(t)
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m = journeyKeys(m, "enter")
	m, cmd := press(m, "s")
	m, _ = complete(m, cmd)
	before := clone(m.draft)
	footer := m.shortcuts()
	if strings.Contains(footer, "Apply") || strings.Contains(footer, "y ") || hasAction(m, actionApply, true) {
		t.Fatal("confirmation duplicated in keyboard help")
	}
	m = journeyKeys(m, "s", "a", "/", "?", "space")
	if m.overlay != reviewOverlay || !reflect.DeepEqual(before, m.draft) || !slices.Equal(b.calls, []string{"preview"}) {
		t.Fatal("review keys reached underlying page")
	}
	m = journeyKeys(m, "enter")
	if m.overlay != noOverlay || !m.dirty() || !slices.Equal(b.calls, []string{"preview"}) {
		t.Fatal("Enter must cancel review")
	}
	m.setReviewDialogs(m.confirmations())
	m.preview = response{Desired: clone(m.saved)}
	m.saved = clone(m.preview.Desired)
	// With no pending review items, y is unavailable and cannot invoke Apply.
	m.preview.Operations = nil
	if len(m.reviewItems()) != 0 {
		t.Fatal("empty review fixture contains changes")
	}
	if _, ok := m.actionForKey("y"); ok {
		t.Fatal("unchanged review permits apply")
	}
}

func TestActionKeysAreUnambiguousInEachContext(t *testing.T) {
	for _, state := range []string{"home", "skills", "category", "catalog", "settings", "workflow", "review", "help", "conflict", "unsaved", "search", "path", "busy"} {
		t.Run(state, func(t *testing.T) {
			m, _ := journeyModel(t)
			switch state {
			case "skills":
				m.openSkills(homePage)
				m = searchStatusSkill(m, "commit-message")
			case "category":
				m.openSkills(homePage)
			case "catalog":
				m.openSkills(homePage)
				m.catalogOnly = true
			case "settings":
				m.page = settingsPage
			case "workflow":
				m.page = workflowsPage
				m.workflowOpen = true
			case "review":
				m.setReviewDialogs(m.confirmations())
			case "help":
				m.showOverlay(helpOverlay)
			case "conflict":
				m.showOverlay(conflictOverlay)
			case "unsaved":
				m.showOverlay(unsavedOverlayKind)
			case "search":
				m.openSkills(homePage)
				m.startSearch()
			case "path":
				m.editingPath = true
				m.outputPath = "/tmp/path"
				m.pathCursor = 3
			case "busy":
				m.operation = applyingOperation
			}
			keys := map[string]actionID{}
			for _, a := range availableActions(m.contextActions(), false) {
				for _, key := range a.keys {
					if other, ok := keys[key]; ok {
						t.Fatalf("key %q resolves to %d and %d", key, other, a.id)
					}
					keys[key] = a.id
				}
				if !a.hidden && a.help == "" {
					t.Fatalf("advertised action %d has no full help", a.id)
				}
			}
		})
	}
}

func TestActionOverlayBlocksStaleEditorInput(t *testing.T) {
	m, b := journeyModel(t)
	m.openSkills(homePage)
	m.startSearch()
	m.searches[m.searchProvider] = "accepted"
	m.setReviewDialogs(m.confirmations())
	next, _ := m.Update(tea.PasteMsg{Content: "new text"})
	m = next.(model)
	next, _ = m.Update(tea.KeyPressMsg{Text: "s"})
	m = next.(model)
	if m.searches[m.searchProvider] != "accepted" || m.overlay != reviewOverlay || len(b.calls) != 0 {
		t.Fatal("stale editor captured review input")
	}
}

func TestActionSetupProgressFitsNarrowFooter(t *testing.T) {
	m, _ := journeyModel(t)
	m.openSkills(homePage)
	m.wizard = true
	footer := m.actionFooter(36, true)
	for _, label := range []string{"↵ expand", "Space", "Tab next", "q Quit"} {
		if !strings.Contains(footer, label) {
			t.Fatalf("setup control %q hidden: %q", label, footer)
		}
	}
}

func TestActionEditorHelpKeepsOmittedControlsAccessible(t *testing.T) {
	for _, path := range []bool{false, true} {
		m, b := journeyModel(t)
		if path {
			m.editingPath = true
			m.outputPath = "/tmp/path"
			m.pathCursor = 3
			m.originalPath = "/original"
		} else {
			m.openSkills(homePage)
			m.startSearch()
			m.appendSearch("query")
		}
		beforeValue, beforeCursor := m.outputPath, m.pathCursor
		query := m.searches[m.searchProvider]
		m = journeyKeys(m, "f1")
		if m.overlay != helpOverlay || m.inputActive() {
			t.Fatal("field Help did not take command focus")
		}
		text := strings.Join(m.helpLines(), "\n")
		if !strings.Contains(text, "accept the field") || strings.Contains(text, "clear the output path") != path {
			t.Fatal("field Help lost context")
		}
		m = journeyKeys(m, "esc")
		if !m.inputActive() || m.outputPath != beforeValue || m.pathCursor != beforeCursor || m.searches[m.searchProvider] != query || len(b.calls) != 0 {
			t.Fatal("closing field Help changed input or performed I/O")
		}
	}
}
