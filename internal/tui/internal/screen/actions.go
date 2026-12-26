package screen

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/keymap"
)

// ContextActions owns availability for dispatch and both help surfaces. Labels
// carry no dispatch meaning; key aliases always resolve to a semantic action ID.
func (m Screen) ContextActions() keymap.Bindings {
	quit := keymap.Command(keymap.Quit, []string{"q", "ctrl+c"}, "q Quit", "q Quit", "q: quit · unsaved changes are protected", 40, true)
	if m.Working() {
		quit.Help = "q: quit after the active operation finishes"
		return keymap.Bindings{quit}
	}
	if m.InputActive() {
		return m.inputActions()
	}
	if !m.Loaded {
		return keymap.Bindings{keymap.Command(keymap.Retry, []string{"r"}, "r retry", "r retry", "r: retry loading", 10, true), quit}
	}
	switch m.Overlay {
	case session.HelpOverlay:
		return keymap.Bindings{
			keymap.Command(keymap.CloseHelp, []string{"?", "f1", "esc", "backspace"}, "? / Esc close help", "Esc close", "? / Esc / Backspace: close help", 10, true),
			m.scrollAction(m.pageOverflows()),
			quit,
		}
	case session.ReviewOverlay:
		items := m.ReviewItems()
		apply := keymap.Command(keymap.Apply, []string{"y", "Y"}, "", "", "", 0, len(items) > 0)
		apply.Hidden = true
		return keymap.Bindings{
			apply,
			keymap.Command(keymap.CancelReview, []string{"n", "enter", "esc", "backspace"}, "Esc back", "Esc", "Enter / n / Esc / Backspace: return without applying", 30, true),
			keymap.Command(keymap.Move, []string{"up", "k", "down", "j"}, "↑↓ select", "↑↓ select", "Up / Down: select a changed item", 60, len(items) > 1),
			m.scrollAction(m.reviewOverflows()),
			quit,
		}
	case session.ConflictOverlay, session.ErrorOverlay:
		overflows := m.pageOverflows()
		return keymap.Bindings{
			keymap.Command(keymap.Back, []string{"enter", "esc", "backspace"}, "Enter/Esc back", "Esc", "Enter / Esc / Backspace: return to editing", 30, true),
			keymap.Command(keymap.ScrollLines, []string{"up", "k", "down", "j"}, "↑↓ scroll", "↑↓ scroll", "Up / Down: scroll diagnostics", 70, overflows),
			m.scrollAction(overflows),
			quit,
		}
	case session.UnsavedOverlayKind:
		actions := keymap.Bindings{
			keymap.Command(keymap.CancelDeparture, []string{"esc"}, "Esc cancel", "Esc cancel", "Esc: cancel departure", 10, true),
			keymap.Command(keymap.Discard, []string{"d", "D"}, "d discard", "d discard", "d: discard pending changes", 20, true),
			quit,
		}
		if !m.RefreshPending {
			actions = append(actions, keymap.Command(keymap.Save, []string{"s", "S"}, "s save", "s save", "s: review and save changes", 20, true))
		}
		return actions
	}
	actions := keymap.Bindings{
		quit,
		keymap.Command(keymap.Back, []string{"esc", "backspace"}, "Esc back", "Esc", "Esc / Backspace: return to the previous view", 30, m.Page != session.HomePage),
		keymap.Command(keymap.Help, []string{"?", "f1"}, "? help", "? help", "?: open keyboard help", 90, true),
		keymap.Command(keymap.Error, []string{"e"}, "e full error", "e error", "e: view the full error", 50, m.Err != ""),
	}
	if m.Page == session.HomePage {
		actions[0].Keys = append(actions[0].Keys, "esc", "backspace")
	}
	rowCount := m.RowCount()
	move := keymap.Command(keymap.Move, []string{"up", "k", "down", "j"}, "↑↓ move", "↑↓ move", "Up / Down: move between rows", 95, rowCount > 1)
	activate := keymap.Command(keymap.Activate, []string{"enter"}, "Enter open", "↵ open", "Enter: open or activate", 10, rowCount > 0)
	switch m.Page {
	case session.HomePage, session.SettingsMenuPage, session.ManagementPage, session.AgentPage, session.ConfigurePage:
		if m.Page == session.AgentPage || m.Page == session.ManagementPage || m.Page == session.ConfigurePage {
			activate.Keys = append(activate.Keys, "space", " ")
		}
		actions = append(actions, move, activate)
		if m.Page == session.ManagementPage {
			actions = append(actions, m.pathsAction())
		}
		if m.Page == session.SettingsMenuPage && m.Dirty() {
			actions = append(actions, m.saveAction())
		}
	case session.WorkflowsPage:
		if m.WorkflowOpen {
			move.Help, move.Label, move.Compact = "Up / Down: select a guide step", "↑↓ step", "↑↓ step"
			move.Available = len(session.Guides[m.WorkflowIndex].Entries()) > 1
			activate.Help, activate.Label, activate.Compact = "Enter: set up required skills", "Enter set up skills", "↵ setup"
			activate.Keys = []string{"enter", "space", " "}
			activate.Available = len(m.Saved.Providers) > 0
			actions = append(actions, move, activate, m.scrollAction(m.WorkflowPreviewOverflows()))
		} else {
			activate.Keys = []string{"enter", "space", " "}
			activate.Help = "Enter: open the selected workflow"
			move.Help = "Up / Down: select a workflow"
			actions = append(actions, move, activate)
		}
	case session.AgentsSetupPage:
		move.Help = "Up / Down: move between agents"
		if m.WorkflowSetup {
			activate.Help = "Enter: open required skills for the selected agent"
			activate.Label = "Enter open skills"
			activate.Compact = "↵ skills"
		} else {
			activate.Keys = []string{"enter", "space", " "}
			activate.Help = "Enter / Space: select or deselect the agent"
			activate.Label = "Enter select"
			activate.Compact = "↵ select"
			actions = append(actions, m.saveAction())
		}
		actions = append(actions, move, activate)
	case session.SettingsPage:
		move.Help = "Up / Down: move between settings"
		activate.Keys = []string{"enter", "space", " "}
		activate.Label, activate.Compact, activate.Help = "Enter select", "↵ select", "Enter / Space: select the setting"
		if m.FocusedSetting("path") {
			activate.Label, activate.Compact, activate.Help = "Enter edit path", "↵ path", "Enter: edit the output path"
		}
		actions = append(actions, move, activate, m.saveAction())
		if m.Wizard || m.SettingsGroup != "storage" {
			actions = append(actions, m.pathsAction())
		}
	case session.SkillsPage:
		actions = append(actions, m.skillActions()...)
	case session.SetupReviewPage:
		actions = append(actions, m.saveAction())
	}
	if m.Wizard && (m.Page == session.AgentsSetupPage || m.Page == session.SkillsPage || m.Page == session.SettingsPage || m.Page == session.SetupReviewPage) {
		actions = append(actions, keymap.Command(keymap.Tabs, []string{"tab", "shift+tab"}, "Tab next page", "Tab next", "Tab / Shift+Tab: next / previous installation page", 18, true))
	} else if m.WorkflowSetup && m.Page == session.SkillsPage && !m.SkipWorkflowAgentPicker() {
		actions = append(actions, keymap.Command(keymap.Tabs, []string{"tab", "shift+tab"}, "Tab agents", "Tab agents", "Tab / Shift+Tab: return to agent selection", 18, true))
	}
	if m.Page != session.SkillsPage && m.Page != session.WorkflowsPage {
		actions = append(actions, m.scrollAction(m.pageOverflows()))
	}
	return actions
}

func (m Screen) saveAction() keymap.Binding {
	return keymap.Command(keymap.Save, []string{"s"}, "s save", "s save", "s: save changes", 20, true)
}

func (m Screen) pathsAction() keymap.Binding {
	return keymap.Command(keymap.Paths, []string{"v"}, "v paths", "v paths", "v: show or hide guidance paths", 85, true)
}

func (m Screen) scrollAction(available bool) keymap.Binding {
	a := keymap.Command(keymap.Scroll, []string{"pgup", "pgdown"}, "PgUp/PgDn scroll", "PgUp/PgDn", "Page Up / Page Down: scroll this view", 80, available)
	if m.Page == session.SkillsPage && m.Overlay == session.NoOverlay {
		a.Label = "PgUp/PgDn description"
		a.Help = "Page Up / Page Down: scroll the skill description"
	}
	if m.Page == session.WorkflowsPage && m.WorkflowOpen && m.Overlay == session.NoOverlay {
		a.Keys = append(a.Keys, "ctrl+u", "ctrl+d")
		a.Help = "Page Up / Page Down: scroll the guide preview"
	}
	return a
}

func (m Screen) pageOverflows() bool {
	width, height := m.ViewportSize()
	return len(m.PageContent(width).Rows) > height
}

func (m Screen) reviewOverflows() bool {
	width, height := m.ViewportSize()
	rows, _ := m.ReviewTableRows(m.ReviewItems(), width)
	return len(rows) > height
}

// Bulk selection has helper-retention rules. Project its effect on independent
// slices so availability follows those rules without mutating the real draft.
func (m Screen) canToggleGroup(names []string) bool {
	view := m
	view.Draft = m.Draft.Clone()
	view.Removed = slices.Clone(m.Removed)
	view.ToggleGroup(names)
	return !session.SameNames(view.Draft.Requested, m.Draft.Requested) || !session.SameNames(view.Draft.Retained, m.Draft.Retained) || !session.SameNames(view.Removed, m.Removed)
}

func (m Screen) allEditableSelected(names []string) bool {
	names = m.WorkflowEditableSkills(names)
	if len(names) == 0 {
		return false
	}
	roles := m.Selected()
	for _, name := range names {
		if roles[name] == "" {
			return false
		}
	}
	return true
}

func (m Screen) skillActions() keymap.Bindings {
	rows := m.SkillRows()
	filtered := strings.TrimSpace(m.Searches[m.Provider()]) != ""
	actions := keymap.Bindings{
		keymap.Command(keymap.Move, []string{"up", "k", "down", "j"}, "↑↓ move", "↑↓ move", "Up / Down: move between rows", 95, len(rows) > 1),
		keymap.Command(keymap.Search, []string{"/"}, "/ search", "/ search", "/: search skills for the focused agent", 60, true),
		keymap.Command(keymap.ClearFilter, []string{"c"}, "c clear filter", "c clear filter", "c: clear the focused agent’s filter", 55, filtered),
		keymap.Command(keymap.Agent, []string{"p"}, "p agent", "p agent", "p: switch agent; each agent keeps its position", 65, len(m.SkillAgents()) > 1),
	}
	width, height := m.ViewportSize()
	_, _, pw, ph := skillsPaneSize(width, height)
	actions = append(actions, m.scrollAction(ph > 0 && len(m.SkillDescriptionRows(pw)) > ph))
	if !m.CatalogOnly {
		actions = append(actions, m.saveAction())
	}
	if len(rows) > 0 {
		r := rows[min(m.Cursor, len(rows)-1)]
		if r.Category != "" {
			expanded := m.CategoryExpanded(m.Provider(), r.Category)
			actions = append(actions,
				keymap.Command(keymap.Expand, []string{"enter"}, "Enter expand/collapse", "↵ expand", "Enter: expand or collapse the category", 10, true),
				keymap.Command(keymap.Fold, []string{"left"}, "← collapse", "← fold", "Left: collapse the category", 88, expanded),
				keymap.Command(keymap.Fold, []string{"right"}, "→ expand", "→ expand", "Right: expand the category", 88, !expanded),
			)
			label := "Space select matches"
			if m.allEditableSelected(r.Members) {
				label = "Space deselect matches"
			}
			actions = append(actions, keymap.Command(keymap.Group, []string{"space", " "}, label, "Space", "Space: select or deselect matching skills in the category", 15, !m.CatalogOnly && m.canToggleGroup(r.Members)))
		} else if !m.CatalogOnly && len(m.WorkflowEditableSkills([]string{r.Name})) > 0 {
			role := m.Selected()[r.Name]
			if role == "automatic" || role == "required" {
				a := keymap.Command(keymap.Explain, []string{"enter", "space", " "}, "", "", "", 10, true)
				a.Hidden = true
				actions = append(actions, a)
			} else {
				actions = append(actions, keymap.Command(keymap.Toggle, []string{"enter", "space", " "}, "Enter toggle", "↵ toggle", "Enter / Space: select or deselect the skill", 10, true))
			}
		}
	}
	if !m.CatalogOnly {
		names := m.MatchingSkillNames()
		label := "a select all"
		if filtered {
			label = "a select matches"
		}
		if m.allEditableSelected(names) {
			label = strings.Replace(label, "select", "deselect", 1)
		}
		help := "a: select or deselect matching skills for this agent"
		if m.WorkflowSetup {
			help = "a: select or deselect matching missing workflow skills"
		}
		actions = append(actions, keymap.Command(keymap.Bulk, []string{"a"}, label, "a matches", help, 75, m.canToggleGroup(names)))
	}
	return actions
}

func (m Screen) inputActions() keymap.Bindings {
	actions := keymap.Bindings{
		keymap.Command(keymap.AcceptInput, []string{"enter"}, "Enter accept", "↵ accept", "Enter: accept the field", 10, true),
		keymap.Command(keymap.RestoreInput, []string{"esc", "ctrl+c"}, "Esc restore → q Quit", "Esc → q Quit", "Esc / Ctrl+C: restore the field; q quits after leaving the editor", 15, true),
	}
	actions = append(actions, keymap.Command(keymap.Help, []string{"f1"}, "F1 help", "F1 help", "F1: show field keyboard help", 90, true))
	value := m.Searches[m.SearchProvider]
	if m.EditingPath {
		value = m.OutputPath
		actions[0].Keys = append(actions[0].Keys, "tab")
		actions = append(actions, keymap.Command(keymap.ClearInput, []string{"ctrl+u"}, "Ctrl+u clear", "^U clear", "Ctrl+u: clear the output path", 60, value != ""))
		for _, keys := range [][]string{{"left"}, {"right"}, {"home", "ctrl+a"}, {"end", "ctrl+e"}} {
			available := m.PathCursor > 0
			if keys[0] == "right" || keys[0] == "end" {
				available = m.PathCursor < len([]rune(value))
			}
			actions = append(actions, keymap.Command(keymap.MoveInput, keys, strings.Join(keys, "/")+" cursor", keys[0]+" cursor", strings.Join(keys, " / ")+": move the path cursor", 80, available))
		}
		actions = append(actions, keymap.Command(keymap.DeleteInput, []string{"delete"}, "Delete character", "Del char", "Delete: remove the next character", 75, m.PathCursor < len([]rune(value))))
	}
	canDelete := value != ""
	if m.EditingPath {
		canDelete = m.PathCursor > 0
	}
	return append(actions, keymap.Command(keymap.DeleteInput, []string{"backspace"}, "Backspace delete", "⌫ delete", "Backspace: remove the previous character", 70, canDelete))
}
