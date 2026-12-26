package terminal_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/keymap"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func hasAction(m app.Model, id keymap.ID, advertised bool) bool {
	return slices.ContainsFunc(m.ContextActions().Available(advertised), func(a keymap.Binding) bool { return a.ID == id })
}

func TestActionsCategorySpaceAndReadOnlyCatalog(t *testing.T) {
	m, b := testkit.Journey(t)
	m = testkit.PressKeys(m, "down", "enter")
	if !hasAction(m, keymap.Expand, true) || !hasAction(m, keymap.Group, true) {
		t.Fatal("category controls undiscoverable")
	}
	before := m.Draft.Clone()
	m = testkit.PressKeys(m, "space")
	if reflect.DeepEqual(before, m.Draft) || len(b.Calls) != 0 {
		t.Fatal("Space did not stage matching category skills locally")
	}
	if !slices.ContainsFunc(m.ContextActions(), func(a keymap.Binding) bool {
		return a.ID == keymap.Group && a.Available && a.Label == "Space deselect matches"
	}) {
		t.Fatal("category action did not describe its new result")
	}

	m = testkit.PressKeys(m, "enter", "down")
	if !hasAction(m, keymap.Toggle, true) {
		t.Fatal("skill toggle unavailable")
	}
	m.CatalogOnly = true
	before = m.Draft.Clone()
	for _, id := range []keymap.ID{keymap.Toggle, keymap.Group, keymap.Bulk, keymap.Save} {
		if hasAction(m, id, true) {
			t.Fatalf("catalog advertises mutation %d", id)
		}
	}
	m = testkit.PressKeys(m, "space", "a", "s")
	if !reflect.DeepEqual(before, m.Draft) || len(b.Calls) != 0 {
		t.Fatal("catalog mutation escaped dispatch")
	}
}

func TestActionsProtectedHelpersExplainWithoutAdvertisingMutation(t *testing.T) {
	for _, kind := range []string{"required", "automatic"} {
		t.Run(kind, func(t *testing.T) {
			m, b := testkit.Journey(t)
			if kind == "required" {
				m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: []string{"ticket-to-plan"}}
			} else {
				m.Saved.ByProvider["codex"] = install.ProviderSettings{Concise: true}
			}
			m.ResetDraft()
			m.OpenSkills(session.HomePage)
			name := "plan-review"
			if kind == "automatic" {
				name = "concise-output"
			}
			m = testkit.SearchStatusSkill(m, name)
			before := m.Draft.Clone()
			if hasAction(m, keymap.Toggle, true) || hasAction(m, keymap.Explain, true) || !hasAction(m, keymap.Explain, false) {
				t.Fatal("protected action advertised as mutation")
			}
			m = testkit.PressKeys(m, "enter")
			if !reflect.DeepEqual(m.Draft, before) || m.NoticeKind != session.FeedbackAttention || len(b.Calls) != 0 {
				t.Fatal("protected action lost explanation or mutated")
			}
		})
	}
}

func TestActionProjectionDoesNotMutateDraftOrInventBulkWork(t *testing.T) {
	m, _ := testkit.Journey(t)
	m.Saved.ByProvider["codex"] = install.ProviderSettings{Concise: true}
	m.Catalog = []catalog.Skill{{Name: "concise-output", Category: "productivity"}}
	m.OpenSkills(session.HomePage)
	before := m.Draft.Clone()
	m.SetNotice("Keep this feedback", session.FeedbackSuccess)
	for range 3 {
		_ = m.Shortcuts()
		_ = m.HelpLines()
		_ = m.ContextActions()
	}
	if !reflect.DeepEqual(before, m.Draft) || m.Notice != "Keep this feedback" || m.NoticeKind != session.FeedbackSuccess {
		t.Fatal("action projection changed draft or feedback")
	}
	if hasAction(m, keymap.Bulk, true) || hasAction(m, keymap.Group, true) {
		t.Fatal("automatic-only selection advertises a no-op")
	}
}

func TestActionFooterKeepsPrimaryControlsAndCompleteCommands(t *testing.T) {
	m, _ := testkit.Journey(t)
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	for _, width := range []int{36, 40, 76, 80} {
		footer := m.ContextActions().Footer(width, true)
		for _, id := range []keymap.ID{keymap.Toggle, keymap.Save, keymap.Back, keymap.Quit} {
			a := m.ContextActions().Available(true)
			item := a[slices.IndexFunc(a, func(a keymap.Binding) bool { return a.ID == id })]
			if !strings.Contains(footer, item.Label) && !strings.Contains(footer, item.Compact) {
				t.Fatalf("width %d hides primary action %d: %q", width, id, footer)
			}
		}
		if ansi.StringWidth(footer) > width || strings.Contains(footer, "…") {
			t.Fatal("footer clipped a command")
		}
		for _, label := range strings.Split(footer, " · ") {
			if !slices.ContainsFunc(m.ContextActions(), func(a keymap.Binding) bool {
				return a.Available && !a.Hidden && (label == a.Label || label == a.Compact)
			}) {
				t.Fatalf("unrecognized partial label %q", label)
			}
		}
	}
	if !strings.Contains(strings.Join(m.HelpLines(), "\n"), "search skills") {
		t.Fatal("omitted secondary action disappeared from Help")
	}
}

func TestActionEditorsKeepCommandCharactersAsText(t *testing.T) {
	for _, path := range []bool{false, true} {
		m, b := testkit.Journey(t)
		if path {
			m.Page = session.SettingsPage
			m.EditingPath = true
			m.OutputPath = "/tmp/"
			m.OriginalPath = m.OutputPath
			m.PathCursor = len([]rune(m.OutputPath))
		} else {
			m.OpenSkills(session.HomePage)
			m = testkit.PressKeys(m, "/")
		}
		if hasAction(m, keymap.Quit, false) || hasAction(m, keymap.Apply, false) || hasAction(m, keymap.Save, false) {
			t.Fatal("editor allows external commands")
		}
		next, _ := m.Update(tea.KeyPressMsg{Text: "q?s"})
		m = next.(app.Model)
		next, _ = m.Update(tea.PasteMsg{Content: " /a y"})
		m = next.(app.Model)
		value := m.Searches[m.SearchProvider]
		if path {
			value = m.OutputPath
		}
		if !strings.Contains(value, "q?s /a y") || len(b.Calls) != 0 {
			t.Fatal("editor text activated a command")
		}
		if hasAction(m, keymap.ClearInput, true) != path {
			t.Fatal("clear availability disagrees with editor")
		}
		if path {
			m = testkit.PressKeys(m, "ctrl+u")
			if m.OutputPath != "" || hasAction(m, keymap.ClearInput, true) {
				t.Fatal("path clear did not clear or remained available")
			}
		} else {
			before := value
			m = testkit.PressKeys(m, "ctrl+u")
			if m.Searches[m.SearchProvider] != before {
				t.Fatal("search accepted unsupported clear")
			}
		}
		m = testkit.PressKeys(m, "esc")
		if m.InputActive() || len(b.Calls) != 0 {
			t.Fatal("restore retained editor or performed I/O")
		}
	}
}

func TestActionReviewKeysCannotEscapeIntoPageCommands(t *testing.T) {
	m, b := testkit.Journey(t)
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m = testkit.PressKeys(m, "enter")
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	before := m.Draft.Clone()
	footer := m.Shortcuts()
	if strings.Contains(footer, "Apply") || strings.Contains(footer, "y ") || hasAction(m, keymap.Apply, true) {
		t.Fatal("confirmation duplicated in keyboard help")
	}
	m = testkit.PressKeys(m, "s", "a", "/", "?", "space")
	if m.Overlay != session.ReviewOverlay || !reflect.DeepEqual(before, m.Draft) || !slices.Equal(b.Calls, []string{"preview"}) {
		t.Fatal("review keys reached underlying page")
	}
	m = testkit.PressKeys(m, "enter")
	if m.Overlay != session.NoOverlay || !m.Dirty() || !slices.Equal(b.Calls, []string{"preview"}) {
		t.Fatal("Enter must cancel review")
	}
	m.SetReviewDialogs(m.Confirmations())
	m.Preview = install.Preview{Desired: session.CloneSettings(m.Saved)}
	m.Saved = session.CloneSettings(m.Preview.Desired)
	// With no pending review items, y is unavailable and cannot invoke Apply.
	m.Preview.Operations = nil
	if len(m.ReviewItems()) != 0 {
		t.Fatal("empty review fixture contains changes")
	}
	if _, ok := m.ContextActions().ForKey("y"); ok {
		t.Fatal("unchanged review permits apply")
	}
}

func TestActionKeysAreUnambiguousInEachContext(t *testing.T) {
	for _, state := range []string{"home", "skills", "category", "catalog", "settings", "workflow", "review", "help", "conflict", "unsaved", "search", "path", "busy"} {
		t.Run(state, func(t *testing.T) {
			m, _ := testkit.Journey(t)
			switch state {
			case "skills":
				m.OpenSkills(session.HomePage)
				m = testkit.SearchStatusSkill(m, "commit-message")
			case "category":
				m.OpenSkills(session.HomePage)
			case "catalog":
				m.OpenSkills(session.HomePage)
				m.CatalogOnly = true
			case "settings":
				m.Page = session.SettingsPage
			case "workflow":
				m.Page = session.WorkflowsPage
				m.WorkflowOpen = true
			case "review":
				m.SetReviewDialogs(m.Confirmations())
			case "help":
				m.ShowOverlay(session.HelpOverlay)
			case "conflict":
				m.ShowOverlay(session.ConflictOverlay)
			case "unsaved":
				m.ShowOverlay(session.UnsavedOverlayKind)
			case "search":
				m.OpenSkills(session.HomePage)
				m.StartSearch()
			case "path":
				m.EditingPath = true
				m.OutputPath = "/tmp/path"
				m.PathCursor = 3
			case "busy":
				m.Operation = session.ApplyingOperation
			}
			keys := map[string]keymap.ID{}
			for _, a := range m.ContextActions().Available(false) {
				for _, key := range a.Keys {
					if other, ok := keys[key]; ok {
						t.Fatalf("key %q resolves to %d and %d", key, other, a.ID)
					}
					keys[key] = a.ID
				}
				if !a.Hidden && a.Help == "" {
					t.Fatalf("advertised action %d has no full help", a.ID)
				}
			}
		})
	}
}

func TestActionOverlayBlocksStaleEditorInput(t *testing.T) {
	m, b := testkit.Journey(t)
	m.OpenSkills(session.HomePage)
	m.StartSearch()
	m.Searches[m.SearchProvider] = "accepted"
	m.SetReviewDialogs(m.Confirmations())
	next, _ := m.Update(tea.PasteMsg{Content: "new text"})
	m = next.(app.Model)
	next, _ = m.Update(tea.KeyPressMsg{Text: "s"})
	m = next.(app.Model)
	if m.Searches[m.SearchProvider] != "accepted" || m.Overlay != session.ReviewOverlay || len(b.Calls) != 0 {
		t.Fatal("stale editor captured review input")
	}
}

func TestActionSetupProgressFitsNarrowFooter(t *testing.T) {
	m, _ := testkit.Journey(t)
	m.OpenSkills(session.HomePage)
	m.Wizard = true
	footer := m.ContextActions().Footer(36, true)
	for _, label := range []string{"↵ expand", "Space", "Tab next", "q Quit"} {
		if !strings.Contains(footer, label) {
			t.Fatalf("setup control %q hidden: %q", label, footer)
		}
	}
}

func TestActionEditorHelpKeepsOmittedControlsAccessible(t *testing.T) {
	for _, path := range []bool{false, true} {
		m, b := testkit.Journey(t)
		if path {
			m.EditingPath = true
			m.OutputPath = "/tmp/path"
			m.PathCursor = 3
			m.OriginalPath = "/original"
		} else {
			m.OpenSkills(session.HomePage)
			m.StartSearch()
			m.AppendSearch("query")
		}
		beforeValue, beforeCursor := m.OutputPath, m.PathCursor
		query := m.Searches[m.SearchProvider]
		m = testkit.PressKeys(m, "f1")
		if m.Overlay != session.HelpOverlay || m.InputActive() {
			t.Fatal("field Help did not take command focus")
		}
		text := strings.Join(m.HelpLines(), "\n")
		if !strings.Contains(text, "accept the field") || strings.Contains(text, "clear the output path") != path {
			t.Fatal("field Help lost context")
		}
		m = testkit.PressKeys(m, "esc")
		if !m.InputActive() || m.OutputPath != beforeValue || m.PathCursor != beforeCursor || m.Searches[m.SearchProvider] != query || len(b.Calls) != 0 {
			t.Fatal("closing field Help changed input or performed I/O")
		}
	}
}
