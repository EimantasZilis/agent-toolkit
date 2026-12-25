package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type actionID uint8

const (
	actionQuit actionID = iota
	actionBack
	actionHelp
	actionCloseHelp
	actionError
	actionRetry
	actionMove
	actionActivate
	actionExpand
	actionToggle
	actionGroup
	actionExplain
	actionFold
	actionBulk
	actionAgent
	actionSearch
	actionClearFilter
	actionPaths
	actionSave
	actionTabs
	actionScroll
	actionScrollLines
	actionApply
	actionCancelReview
	actionDiscard
	actionCancelDeparture
	actionAcceptInput
	actionRestoreInput
	actionClearInput
	actionDeleteInput
	actionMoveInput
)

type contextualAction struct {
	id                   actionID
	keys                 []string
	label, compact, help string
	priority             int
	available, hidden    bool
}

func command(id actionID, keys []string, label, compact, help string, priority int, available bool) contextualAction {
	return contextualAction{id: id, keys: keys, label: label, compact: compact, help: help, priority: priority, available: available}
}

// contextActions owns availability for dispatch and both help surfaces. Labels
// carry no dispatch meaning; key aliases always resolve to a semantic action ID.
func (m model) contextActions() []contextualAction {
	quit := command(actionQuit, []string{"q", "ctrl+c"}, "q Quit", "q Quit", "q: quit · unsaved changes are protected", 40, true)
	if m.working() {
		quit.help = "q: quit after the active operation finishes"
		return []contextualAction{quit}
	}
	if m.inputActive() {
		return m.inputActions()
	}
	if !m.loaded {
		return []contextualAction{command(actionRetry, []string{"r"}, "r retry", "r retry", "r: retry loading", 10, true), quit}
	}
	switch m.overlay {
	case helpOverlay:
		return []contextualAction{command(actionCloseHelp, []string{"?", "f1", "esc", "backspace"}, "? / Esc close help", "Esc close", "? / Esc / Backspace: close help", 10, true), m.scrollAction(m.pageOverflows()), quit}
	case reviewOverlay:
		items := m.reviewItems()
		apply := command(actionApply, []string{"y", "Y"}, "", "", "", 0, len(items) > 0)
		apply.hidden = true
		return []contextualAction{apply, command(actionCancelReview, []string{"n", "enter", "esc", "backspace"}, "Esc back", "Esc", "Enter / n / Esc / Backspace: return without applying", 30, true), command(actionMove, []string{"up", "k", "down", "j"}, "↑↓ select", "↑↓ select", "Up / Down: select a changed item", 60, len(items) > 1), m.scrollAction(m.reviewOverflows()), quit}
	case conflictOverlay, errorOverlay:
		return []contextualAction{command(actionBack, []string{"enter", "esc", "backspace"}, "Enter/Esc back", "Esc", "Enter / Esc / Backspace: return to editing", 30, true), command(actionScrollLines, []string{"up", "k", "down", "j"}, "↑↓ scroll", "↑↓ scroll", "Up / Down: scroll diagnostics", 70, m.pageOverflows()), m.scrollAction(m.pageOverflows()), quit}
	case unsavedOverlayKind:
		actions := []contextualAction{command(actionCancelDeparture, []string{"esc"}, "Esc cancel", "Esc cancel", "Esc: cancel departure", 10, true), command(actionDiscard, []string{"d", "D"}, "d discard", "d discard", "d: discard pending changes", 20, true), quit}
		if !m.refreshPending {
			actions = append(actions, command(actionSave, []string{"s", "S"}, "s save", "s save", "s: review and save changes", 20, true))
		}
		return actions
	}
	actions := []contextualAction{quit, command(actionBack, []string{"esc", "backspace"}, "Esc back", "Esc", "Esc / Backspace: return to the previous view", 30, m.page != homePage), command(actionHelp, []string{"?", "f1"}, "? help", "? help", "?: open keyboard help", 90, true), command(actionError, []string{"e"}, "e full error", "e error", "e: view the full error", 50, m.err != "")}
	if m.page == homePage {
		actions[0].keys = append(actions[0].keys, "esc", "backspace")
	}
	move := command(actionMove, []string{"up", "k", "down", "j"}, "↑↓ move", "↑↓ move", "Up / Down: move between rows", 95, m.rowCount() > 1)
	activate := command(actionActivate, []string{"enter"}, "Enter open", "↵ open", "Enter: open or activate", 10, m.rowCount() > 0)
	switch m.page {
	case homePage, settingsMenuPage, managementPage, agentPage, configurePage:
		if m.page == agentPage || m.page == managementPage || m.page == configurePage {
			activate.keys = append(activate.keys, "space", " ")
		}
		actions = append(actions, move, activate)
		if m.page == managementPage {
			actions = append(actions, m.pathsAction())
		}
		if m.page == settingsMenuPage && m.dirty() {
			actions = append(actions, m.saveAction())
		}
	case workflowsPage:
		if m.workflowOpen {
			move.help, move.label, move.compact = "Up / Down: select a guide step", "↑↓ step", "↑↓ step"
			move.available = len(m.workflowEntries()) > 1
			activate.help, activate.label, activate.compact = "Enter: set up required skills", "Enter set up skills", "↵ setup"
			activate.keys = []string{"enter", "space", " "}
			activate.available = len(m.saved.Providers) > 0
			actions = append(actions, move, activate, m.scrollAction(m.workflowPreviewOverflows()))
		} else {
			activate.keys = []string{"enter", "space", " "}
			activate.help = "Enter: open the selected workflow"
			move.help = "Up / Down: select a workflow"
			actions = append(actions, move, activate)
		}
	case agentsSetupPage:
		move.help = "Up / Down: move between agents"
		if m.workflowSetup {
			activate.help = "Enter: open required skills for the selected agent"
			activate.label = "Enter open skills"
			activate.compact = "↵ skills"
		} else {
			activate.keys = []string{"enter", "space", " "}
			activate.help = "Enter / Space: select or deselect the agent"
			activate.label = "Enter select"
			activate.compact = "↵ select"
			actions = append(actions, m.saveAction())
		}
		actions = append(actions, move, activate)
	case settingsPage:
		move.help = "Up / Down: move between settings"
		activate.keys = []string{"enter", "space", " "}
		activate.label, activate.compact, activate.help = "Enter select", "↵ select", "Enter / Space: select the setting"
		if m.focusedSetting("path") {
			activate.label, activate.compact, activate.help = "Enter edit path", "↵ path", "Enter: edit the output path"
		}
		actions = append(actions, move, activate, m.saveAction())
		if m.wizard || m.settingsGroup != "storage" {
			actions = append(actions, m.pathsAction())
		}
	case skillsPage:
		actions = append(actions, m.skillActions()...)
	case setupReviewPage:
		actions = append(actions, m.saveAction())
	}
	if m.wizard && (m.page == agentsSetupPage || m.page == skillsPage || m.page == settingsPage || m.page == setupReviewPage) {
		actions = append(actions, command(actionTabs, []string{"tab", "shift+tab"}, "Tab next page", "Tab next", "Tab / Shift+Tab: next / previous installation page", 18, true))
	} else if m.workflowSetup && m.page == skillsPage && !m.skipWorkflowAgentPicker() {
		actions = append(actions, command(actionTabs, []string{"tab", "shift+tab"}, "Tab agents", "Tab agents", "Tab / Shift+Tab: return to agent selection", 18, true))
	}
	if m.page != skillsPage && m.page != workflowsPage {
		actions = append(actions, m.scrollAction(m.pageOverflows()))
	}
	return actions
}

func (m model) saveAction() contextualAction {
	return command(actionSave, []string{"s"}, "s save", "s save", "s: save changes", 20, true)
}
func (m model) pathsAction() contextualAction {
	return command(actionPaths, []string{"v"}, "v paths", "v paths", "v: show or hide guidance paths", 85, true)
}
func (m model) scrollAction(available bool) contextualAction {
	a := command(actionScroll, []string{"pgup", "pgdown"}, "PgUp/PgDn scroll", "PgUp/PgDn", "Page Up / Page Down: scroll this view", 80, available)
	if m.page == skillsPage && m.overlay == noOverlay {
		a.label = "PgUp/PgDn description"
		a.help = "Page Up / Page Down: scroll the skill description"
	}
	if m.page == workflowsPage && m.workflowOpen && m.overlay == noOverlay {
		a.keys = append(a.keys, "ctrl+u", "ctrl+d")
		a.help = "Page Up / Page Down: scroll the guide preview"
	}
	return a
}
func (m model) pageOverflows() bool {
	width, height := m.viewportSize()
	return len(m.pageContent(width).rows) > height
}
func (m model) reviewOverflows() bool {
	width, height := m.viewportSize()
	rows, _ := m.reviewTableRows(m.reviewItems(), width)
	return len(rows) > height
}
func (m model) rowCount() int {
	switch m.page {
	case homePage:
		return len(m.homeActions())
	case settingsMenuPage, configurePage:
		return 3
	case managementPage, agentPage:
		return len(m.agentActions())
	case workflowsPage:
		return len(workflows)
	case agentsSetupPage:
		if m.workflowSetup {
			return len(m.installedProviders())
		}
		return len(providerIDs)
	case settingsPage:
		return len(m.globalSettingsRows())
	case skillsPage:
		return len(m.skillRows())
	}
	return 0
}

// Bulk selection has helper-retention rules. Project its effect on independent
// slices so availability follows those rules without mutating the real draft.
func (m model) canToggleGroup(names []string) bool {
	view := m
	view.draft = clone(m.draft)
	view.removed = slices.Clone(m.removed)
	view.toggleGroup(names)
	return !sameNames(view.draft.Requested, m.draft.Requested) || !sameNames(view.draft.Retained, m.draft.Retained) || !sameNames(view.removed, m.removed)
}
func (m model) allEditableSelected(names []string) bool {
	names = m.workflowEditableSkills(names)
	if len(names) == 0 {
		return false
	}
	roles := m.selected()
	for _, name := range names {
		if roles[name] == "" {
			return false
		}
	}
	return true
}

func (m model) skillActions() []contextualAction {
	actions := []contextualAction{command(actionMove, []string{"up", "k", "down", "j"}, "↑↓ move", "↑↓ move", "Up / Down: move between rows", 95, len(m.skillRows()) > 1), command(actionSearch, []string{"/"}, "/ search", "/ search", "/: search skills for the focused agent", 60, true), command(actionClearFilter, []string{"c"}, "c clear filter", "c clear filter", "c: clear the focused agent’s filter", 55, strings.TrimSpace(m.searches[m.provider()]) != ""), command(actionAgent, []string{"p"}, "p agent", "p agent", "p: switch agent; each agent keeps its position", 65, len(m.skillAgents()) > 1)}
	width, height := m.viewportSize()
	_, _, pw, ph := skillsPaneSize(width, height)
	actions = append(actions, m.scrollAction(ph > 0 && len(m.skillDescriptionRows(pw)) > ph))
	if !m.catalogOnly {
		actions = append(actions, m.saveAction())
	}
	rows := m.skillRows()
	if len(rows) > 0 {
		r := rows[min(m.cursor, len(rows)-1)]
		if r.category != "" {
			actions = append(actions, command(actionExpand, []string{"enter"}, "Enter expand/collapse", "↵ expand", "Enter: expand or collapse the category", 10, true), command(actionFold, []string{"left"}, "← collapse", "← fold", "Left: collapse the category", 88, m.categoryExpanded(m.provider(), r.category)), command(actionFold, []string{"right"}, "→ expand", "→ expand", "Right: expand the category", 88, !m.categoryExpanded(m.provider(), r.category)))
			label := "Space select matches"
			if m.allEditableSelected(r.members) {
				label = "Space deselect matches"
			}
			actions = append(actions, command(actionGroup, []string{"space", " "}, label, "Space", "Space: select or deselect matching skills in the category", 15, !m.catalogOnly && m.canToggleGroup(r.members)))
		} else if !m.catalogOnly && len(m.workflowEditableSkills([]string{r.name})) > 0 {
			role := m.selected()[r.name]
			if role == "automatic" || role == "required" {
				a := command(actionExplain, []string{"enter", "space", " "}, "", "", "", 10, true)
				a.hidden = true
				actions = append(actions, a)
			} else {
				actions = append(actions, command(actionToggle, []string{"enter", "space", " "}, "Enter toggle", "↵ toggle", "Enter / Space: select or deselect the skill", 10, true))
			}
		}
	}
	if !m.catalogOnly {
		names := m.matchingMembers(m.scopedSkillNames())
		label := "a select all"
		if strings.TrimSpace(m.searches[m.provider()]) != "" {
			label = "a select matches"
		}
		if m.allEditableSelected(names) {
			label = strings.Replace(label, "select", "deselect", 1)
		}
		help := "a: select or deselect matching skills for this agent"
		if m.workflowSetup {
			help = "a: select or deselect matching missing workflow skills"
		}
		actions = append(actions, command(actionBulk, []string{"a"}, label, "a matches", help, 75, m.canToggleGroup(names)))
	}
	return actions
}

func (m model) inputActions() []contextualAction {
	actions := []contextualAction{command(actionAcceptInput, []string{"enter"}, "Enter accept", "↵ accept", "Enter: accept the field", 10, true), command(actionRestoreInput, []string{"esc", "ctrl+c"}, "Esc restore → q Quit", "Esc → q Quit", "Esc / Ctrl+C: restore the field; q quits after leaving the editor", 15, true)}
	actions = append(actions, command(actionHelp, []string{"f1"}, "F1 help", "F1 help", "F1: show field keyboard help", 90, true))
	value := m.searches[m.searchProvider]
	if m.editingPath {
		value = m.outputPath
		actions[0].keys = append(actions[0].keys, "tab")
		actions = append(actions, command(actionClearInput, []string{"ctrl+u"}, "Ctrl+u clear", "^U clear", "Ctrl+u: clear the output path", 60, value != ""))
		for _, keys := range [][]string{{"left"}, {"right"}, {"home", "ctrl+a"}, {"end", "ctrl+e"}} {
			available := m.pathCursor > 0
			if keys[0] == "right" || keys[0] == "end" {
				available = m.pathCursor < len([]rune(value))
			}
			actions = append(actions, command(actionMoveInput, keys, strings.Join(keys, "/")+" cursor", keys[0]+" cursor", strings.Join(keys, " / ")+": move the path cursor", 80, available))
		}
		actions = append(actions, command(actionDeleteInput, []string{"delete"}, "Delete character", "Del char", "Delete: remove the next character", 75, m.pathCursor < len([]rune(value))))
	}
	canDelete := value != ""
	if m.editingPath {
		canDelete = m.pathCursor > 0
	}
	return append(actions, command(actionDeleteInput, []string{"backspace"}, "Backspace delete", "⌫ delete", "Backspace: remove the previous character", 70, canDelete))
}

func availableActions(actions []contextualAction, advertised bool) []contextualAction {
	result := []contextualAction{}
	for _, a := range actions {
		if a.available && (!advertised || !a.hidden) {
			result = append(result, a)
		}
	}
	slices.SortStableFunc(result, func(a, b contextualAction) int { return a.priority - b.priority })
	return result
}
func (m model) actionForKey(key string) (contextualAction, bool) {
	for _, a := range availableActions(m.contextActions(), false) {
		if slices.Contains(a.keys, key) {
			return a, true
		}
	}
	return contextualAction{}, false
}

// actionFooter compacts the complete list before dropping secondary commands.
// Quit (or restoring an editor before quitting) remains visible when it fits.
func (m model) actionFooter(width int, includeQuit bool) string {
	actions := availableActions(m.contextActions(), true)
	if !includeQuit {
		actions = slices.DeleteFunc(actions, func(a contextualAction) bool { return a.id == actionQuit })
	}
	// Keep the exit control at the same end of the footer at every width.
	var exit []contextualAction
	actions = slices.DeleteFunc(actions, func(a contextualAction) bool {
		if a.id == actionQuit || a.id == actionRestoreInput {
			exit = append(exit, a)
			return true
		}
		return false
	})
	actions = append(actions, exit...)

	labels := func(compact bool) []string {
		var out []string
		for _, a := range actions {
			label := a.label
			if compact {
				label = a.compact
			}
			if label != "" {
				out = append(out, label)
			}
		}
		return out
	}
	for _, compact := range []bool{false, true} {
		text := strings.Join(labels(compact), " · ")
		if ansi.StringWidth(text) <= width {
			return text
		}
	}
	anchor := ""
	for _, a := range actions {
		if a.id == actionQuit || a.id == actionRestoreInput {
			anchor = a.compact
		}
	}
	if ansi.StringWidth(anchor) > width {
		return ""
	}
	room := width
	if anchor != "" {
		room -= ansi.StringWidth(anchor) + 3
	}
	var selected []string
	for _, a := range actions {
		if a.id == actionQuit || a.id == actionRestoreInput {
			continue
		}
		label := a.compact
		next := strings.Join(append(append([]string{}, selected...), label), " · ")
		if label != "" && ansi.StringWidth(next) <= room {
			selected = append(selected, label)
		}
	}
	if anchor != "" {
		selected = append(selected, anchor)
	}
	return strings.Join(selected, " · ")
}
