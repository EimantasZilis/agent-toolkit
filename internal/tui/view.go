package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m model) wrappedLines() []string {
	if m.workflowVisible() || m.skillsPreviewVisible() || m.reviewVisible() {
		width, _ := m.viewportSize()
		return m.bodyRows(width)
	}
	lines := []string{}
	if m.loaded && !m.help && len(m.dialogs) == 0 && !m.errorReview && !m.conflictReview &&
		(m.page == homePage || m.page == settingsMenuPage || m.page == agentsSetupPage && m.workflowSetup) {
		width, _ := m.viewportSize()
		return m.bodyRows(width)
	}
	width, _ := m.viewportSize()
	if m.loaded && (m.page == managementPage || m.page == agentPage) && !m.help && !m.conflictReview && !m.errorReview && len(m.dialogs) == 0 {
		return m.overviewRows(width)
	}

	for _, line := range m.viewLines() {
		// Newlines here separate trusted layout rows. Escape every other control
		// before wrapping; stripping ANSI alone would silently hide source bytes.
		for _, row := range strings.Split(line, "\n") {
			lines = append(lines, strings.Split(ansi.Hardwrap(terminalText(row), width, true), "\n")...)
		}
	}

	return lines
}

func (m model) viewportSize() (width, height int) {
	if m.fieldVisible() && (m.width < 20 || m.height < 10) {
		return max(1, m.width), max(1, m.height-3)
	}
	// Omit the frame when it would leave no room for content.
	if m.width < 5 || m.height < 6 {
		return max(1, m.width), max(1, m.height-2)
	}
	width, height = m.width-4, m.height-7-m.inputHeight()
	if m.width < 20 || m.height < 10 {
		return max(1, m.width), max(1, m.height-2)
	}
	return max(1, width), max(1, height)
}

func (m model) viewOffset() int {
	if m.workflowVisible() || m.skillsPreviewVisible() || m.reviewVisible() {
		return 0
	}
	lines := m.wrappedLines()
	_, height := m.viewportSize()
	limit := max(0, len(lines)-height)
	if m.manualScroll {
		return min(m.scroll, limit)
	}
	anchor := 0
	for i, line := range lines {
		if strings.HasPrefix(ansi.Strip(line), "> ") {
			anchor = i
		}
	}
	// Dialog choices and errors take priority over the selected page row.
	if m.unsaved || len(m.dialogs) > 0 || m.err != "" {
		anchor = len(lines) - 1
	}
	return min(limit, max(0, anchor-height+2))
}

// View keeps navigation and actions outside the independently scrolling body.
func (m model) View() tea.View {
	if m.unsaved {
		background := m
		background.unsaved, background.refreshPending = false, false
		v := tea.NewView(m.unsavedOverlay(background.View().Content))
		v.AltScreen = true
		return v
	}
	width, height := max(1, m.width), max(1, m.height)
	if width < 20 || height < 10 {
		if m.fieldVisible() {
			v := tea.NewView(m.compactInputView(width, height))
			v.AltScreen = true
			return v
		}
		lines := m.bodyRows(width)
		bodyHeight := max(0, height-2)
		start := min(m.viewOffset(), max(0, len(lines)-bodyHeight))
		end := min(len(lines), start+bodyHeight)
		content := strings.Join(lines[start:end], "\n")
		if content != "" {
			content = "\n" + content
		}
		content = m.navigationHeader(width) + content
		if height > 1 {
			shortcuts := m.shortcuts()
			if len(m.dialogs) > 0 && len(m.reviewItems()) > 0 {
				shortcuts = quitShortcuts("[y/N] · "+m.pageShortcuts(), width)
			}
			content += "\n" + m.style(padLine(shortcuts, width), "muted")
		}
		v := tea.NewView(content)
		v.AltScreen = true
		return v
	}
	inner := width - 4
	bodyWidth := inner
	bodyHeight := max(1, height-7-m.inputHeight())
	rows := m.bodyRows(bodyWidth)
	start := min(m.scroll, max(0, len(rows)-bodyHeight))
	if !m.manualScroll {
		anchor := 0
		for i, row := range rows {
			if strings.HasPrefix(ansi.Strip(row), "> ") {
				anchor = i
			}
		}
		start = min(max(0, anchor-bodyHeight+2), max(0, len(rows)-bodyHeight))
	}
	if m.workflowVisible() || m.skillsPreviewVisible() || m.reviewVisible() {
		start = 0
	}
	border := m.style("│", "muted")
	rule := func(left, right string) string { return m.style(left+strings.Repeat("─", width-2)+right, "muted") }
	line := func(text string) string { return border + " " + padLine(text, inner) + " " + border }
	top, bottom := rule("├", "┤"), rule("├", "┤")
	out := []string{rule("╭", "╮"), line(m.navigationHeader(inner)), top}
	for i := 0; i < bodyHeight; i++ {
		text := ""
		if start+i < len(rows) {
			text = rows[start+i]
		}
		out = append(out, line(text))
	}

	status := "Saved configuration"
	if m.wizard {
		status = "Setup · Agents → Skills → Review"
	}
	if m.dirty() {
		status = "Installed files unchanged"
	}
	if m.notice != "" {
		status = m.style(terminalText(m.notice), "notice")
	}
	if m.err != "" {
		status = m.style("e: full error · "+terminalText(m.err), "error")
	}
	if m.dirty() {
		status = m.style("Unsaved configuration · ", "accent") + status
	}
	if m.page == skillsPage && !m.help && m.err == "" && len(m.dialogs) == 0 {
		status = m.skillStatus()
	}
	if len(m.dialogs) > 0 && len(m.reviewItems()) == 0 {
		status = "Nothing applied"
	} else if len(m.dialogs) > 0 {
		prompt := strings.TrimSuffix(strings.Split(m.dialogs[0].text, "\n")[0], " [y/N]")
		status = m.style(ansi.Truncate(terminalText(prompt), max(1, inner-7), "…")+" [y/N]", "accent")
		if m.reviewVisible() {
			confirmation := " · Apply? [y/N]"
			status = ansi.Truncate(m.reviewStatus(), max(1, inner-ansi.StringWidth(confirmation)), "…") + m.style(confirmation, "accent")
		}
	}
	if m.busy {
		status = "Working… Please wait for the operation to finish."
	}
	if start > 0 || start+bodyHeight < len(rows) {
		status += fmt.Sprintf(" · %d–%d/%d", start+1, min(start+bodyHeight, len(rows)), len(rows))
	}
	out = append(out, bottom)
	if m.fieldVisible() {
		for _, field := range m.filterRows(inner) {
			out = append(out, line(field))
		}
		out = append(out, rule("├", "┤"))
	}
	shortcuts := m.shortcuts()
	if m.inputActive() {
		shortcuts = m.inputShortcuts(inner)
	}
	out = append(out, line(status), line(m.style(shortcuts, "muted")), rule("╰", "╯"))
	v := tea.NewView(strings.Join(out, "\n"))
	v.AltScreen = true
	return v
}

func (m model) navigationHeader(width int) string {
	// On very narrow terminals, reserve the row for the current page.
	title := ""
	if width >= 32 {
		title = m.style("agent-toolkit: ", "title")
		width -= ansi.StringWidth(title)
	}

	path := m.style(terminalText(m.breadcrumb()), "muted")
	// Keep the current page visible when its ancestors exceed the header width.
	if length := ansi.StringWidth(path); length > width {
		parts := strings.Split(m.breadcrumb(), " › ")
		current := terminalText(parts[len(parts)-1])
		if ansi.StringWidth(current) <= width && ansi.StringWidth(current)+2 > width {
			return title + m.style(current, "muted")
		}
		prefix := ansi.Truncate("… ", width, "")
		return title + ansi.TruncateLeft(path, length-width+ansi.StringWidth(prefix), prefix)
	}
	return title + path
}

func (m model) shortcuts() string {
	width := max(1, m.width-4)
	if m.width < 20 || m.height < 10 {
		width = max(1, m.width)
	}
	return quitShortcuts(m.pageShortcuts(), width)
}

func quitShortcuts(text string, width int) string {
	return footerShortcuts(text, "q Quit", width)
}

func footerShortcuts(text, quit string, width int) string {
	if width < ansi.StringWidth(quit)+3 {
		return ansi.Truncate(quit, width, "")
	}
	text = ansi.Truncate(text, width-ansi.StringWidth(quit)-3, "…")
	if text == "" {
		return quit
	}
	return text + " · " + quit
}

func (m model) pageShortcuts() string {
	if m.busy {
		return "Applying or rolling back · Input paused"
	}
	if !m.loaded {
		return "r retry"
	}
	if m.help {
		return "? / Esc close help"
	}
	if m.conflictReview || m.errorReview {
		return "↑↓ / PgUp/PgDn scroll · Enter/Esc back"
	}
	if len(m.dialogs) > 0 {
		return m.reviewShortcuts()
	}
	if m.page == homePage && !m.help && !m.unsaved {
		return "↑↓ move · Enter open · ? help"
	}
	if m.page == managementPage || m.page == agentPage {
		if m.page == managementPage {
			return "↑↓ move · Enter select · v paths · ? help · Esc back"
		}
		return "↑↓ move · Enter select · ? help · Esc back"
	}

	if m.editingSearch {
		return "Type search · Enter accept · Esc restore"
	}
	if m.editingPath {
		return "Enter accept · Esc restore · Ctrl+u clear"
	}
	if m.page == workflowsPage {
		if m.workflowOpen {
			if len(m.saved.Providers) == 0 {
				if m.width < 64 {
					return "↑↓ step · Esc back"
				}
				return "↑↓ step · ? help · Esc back"
			}
			if m.width < 64 {
				return "↑↓ step · ↵ setup · Esc"
			}
			return "↑↓ step · Enter set up skills · Esc back"
		}
		return "↑↓ move · Enter open · ? help · Esc back"
	}
	if m.workflowSetup && m.page == agentsSetupPage {
		return "↑↓ move · Enter open skills · ? help · Esc back"
	}
	if m.page == skillsPage {
		if m.catalogOnly {
			return "↑↓ move · / search · Esc back"
		}
		return m.skillsHelp()
	}

	if m.page == settingsPage {
		action := "Enter select"
		if m.focusedSetting("path") {
			action = "Enter edit path"
		}
		paths := ""
		if m.wizard || m.settingsGroup != "storage" {
			paths = " · v paths"
		}
		return "↑↓ move · " + action + paths + " · s save · ? help · Esc back"
	}
	if m.page == settingsMenuPage {
		return "↑↓ move · Enter open · ? help · Esc back"
	}
	if m.page == setupReviewPage {
		return "Tab next page · s Save · ? help · Esc back"
	}
	tabs := ""
	if m.wizard {
		tabs = " · Tab next page"
	}
	return "↑↓ move · Enter select" + tabs + " · s Save · ? help · Esc back"
}

func (m model) bodyRows(width int) []string {
	if m.reviewVisible() {
		return m.reviewRows(width)
	}
	if m.skillsPreviewVisible() {
		return m.skillsRows(width)
	}
	return m.pageRows(width)
}

func (m model) pageRows(width int) []string {
	if m.loaded && m.page == homePage && !m.help && !m.unsaved && !m.errorReview && !m.conflictReview && len(m.dialogs) == 0 {
		return m.menuTableRows(m.homeLines(), width, "Action")
	}

	if m.workflowVisible() {
		return m.workflowRows(width)
	}
	if m.loaded && (m.page == managementPage || m.page == agentPage) && !m.help && !m.conflictReview && !m.errorReview && len(m.dialogs) == 0 {
		return m.overviewRows(width)
	}
	lines := m.viewLines()
	if m.loaded && !m.help && len(m.dialogs) == 0 && !m.errorReview && !m.conflictReview &&
		(m.page == settingsMenuPage || m.page == agentsSetupPage && m.workflowSetup) {
		return m.menuTableRows(lines, width, "Action")
	}
	if m.help {
		lines = m.helpLines()
	}

	rows := []string{}
	for index, text := range lines {
		for _, line := range strings.Split(text, "\n") {
			if !m.help && len(m.dialogs) == 0 && !m.errorReview && !m.conflictReview {
				if m.page == settingsPage || m.page == agentsSetupPage {
					if table, ok := m.guidanceTableRows(line, width); ok {
						rows = append(rows, table...)
						continue
					}
				}
				if description, ok := m.descriptionRows(line, width); ok {
					rows = append(rows, description...)
					continue
				}
			}
			line = terminalText(line)
			line = m.contentLine(line, width, index == 0)
			rows = append(rows, strings.Split(ansi.Hardwrap(line, width, true), "\n")...)
		}
	}
	return rows
}

// overviewLine receives escaped text so saved paths cannot inject terminal styles.
func (m model) overviewLine(line string, width int) string {
	switch line {
	case "Overview", "Storage", "Installation", "Source", "Actions", "Codex", "Claude Code":
		return m.sectionHeading(line, width)
	case "Development checkout":
		return m.style(line, "value")
	}
	for _, key := range []string{"Agents", "Skills", "Markdown", "Guidance"} {
		label := fmt.Sprintf("%-16s", key)
		if strings.HasPrefix(line, label) {
			value := strings.TrimPrefix(line, label)
			role := "value"
			if key == "Guidance" && value == "Enabled" {
				role = "notice"
			}
			return m.style(label, "muted") + m.style(value, role)
		}
	}
	if strings.HasPrefix(line, "> ") {
		return m.style(line+strings.Repeat(" ", max(0, min(width, 56)-ansi.StringWidth(line))), "selected")
	}
	if strings.HasPrefix(line, "  ") {
		role := "value"
		if line == "  Uninstall" {
			role = "error"
		}
		return m.style(line, role)
	}
	return m.contentLine(line, width, false)
}

func (m model) sectionHeading(text string, width int) string {
	remaining := min(width, 56) - ansi.StringWidth(text) - 1
	if remaining > 0 {
		text += " " + strings.Repeat("─", remaining)
	}
	return m.style(text, "heading")
}

// contentLine styles escaped layout text before wrapping. Review excerpts keep
// their indentation and diff markers so source content remains distinguishable.
func (m model) contentLine(line string, width int, heading bool) string {
	switch {
	case m.err != "" && strings.Contains(line, terminalText(m.err)):
		return m.style(line, "error")
	case m.notice != "" && strings.Contains(line, terminalText(m.notice)):
		return m.style(line, "notice")
	case strings.Contains(line, "[y/N]"):
		return m.style(line, "accent")
	case !m.help && len(m.dialogs) == 0 && m.page == settingsPage && (line == "  Codex" || line == "  Claude Code"):
		return m.style(line, "heading")
	case !m.help && len(m.dialogs) == 0 && m.page == settingsPage && (strings.HasPrefix(line, "  Installed guidance:") || strings.HasPrefix(line, "Applies ") || strings.HasPrefix(line, "Skills save ") || strings.HasPrefix(line, "Changing location ") || strings.HasPrefix(line, "Turning off ")):
		return m.style(line, "muted")
	case !m.help && len(m.dialogs) == 0 && (line == "Codex" || line == "Claude Code"):
		return m.sectionHeading(line, width)
	case !m.help && len(m.dialogs) == 0 && m.page == settingsPage && (line == "Markdown storage" || line == "Global settings"):
		return m.sectionHeading(line, width)
	case !m.help && m.page == skillsPage && strings.Contains(line, "Skill / category"):
		return m.style(line, "muted")
	case heading:
		return m.sectionHeading(line, width)
	case !m.help && len(m.dialogs) == 0 &&
		(m.page == homePage || m.page == settingsMenuPage) &&
		strings.HasPrefix(line, "    "):
		return m.style(line, "muted")
	case strings.HasPrefix(line, "> "):
		return m.style(line+strings.Repeat(" ", max(0, min(width, 56)-ansi.StringWidth(line))), "selected")
	}
	if !m.help && len(m.dialogs) == 0 && m.page == settingsPage && strings.HasPrefix(line, "    ") && !strings.HasPrefix(strings.TrimSpace(line), "Path: ") && !strings.Contains(line, "[x]") && !strings.Contains(line, "[ ]") {
		return m.style(line, "muted")
	}
	if !m.help && len(m.dialogs) == 0 && strings.HasPrefix(line, "  ") {
		if strings.Contains(line, "▸ ") || strings.Contains(line, "▾ ") {
			return m.style(line, "heading")
		}
		for _, mark := range []string{"[x]", "[ ]", "[-]"} {
			if before, after, ok := strings.Cut(line, mark); ok {
				role := "muted"
				if mark == "[x]" {
					role = "notice"
				}
				name, description, hasDescription := strings.Cut(after, " — ")
				name, suffix, _ := strings.Cut(name, " (")
				text := m.style(before+mark, role) + m.style(name, "value")
				if suffix != "" {
					text += m.style(" ("+suffix, "muted")
				}
				if hasDescription {
					text += m.style(" — "+description, "muted")
				}
				return text
			}
		}
		if !strings.HasPrefix(strings.TrimSpace(line), "Path: ") {
			return m.style(line, "value")
		}
	}
	if key, value, ok := strings.Cut(line, ": "); ok && (m.help || len(m.dialogs) > 0 || strings.HasPrefix(strings.TrimSpace(line), "Path: ") || m.page == setupReviewPage) {
		return m.style(key+": ", "muted") + m.style(value, "value")
	}
	return m.style(line, "muted")
}

func clippedRows(rows []string, height, width int) []string {
	if len(rows) <= height {
		return rows
	}
	rows = append([]string(nil), rows[:height]...)
	rows[height-1] = ansi.Truncate(rows[height-1], max(0, width-1), "") + "…"
	return rows
}

func padLine(line string, width int) string {
	line = ansi.Truncate(line, width, "")
	return line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
}

func (m model) style(text, role string) string {
	theme := defaultTheme
	style := lipgloss.NewStyle()
	switch role {
	case "title":
		style = style.Foreground(lipgloss.Color(theme.accent)).Bold(true)
	case "heading":
		style = style.Foreground(lipgloss.Color(theme.heading)).Bold(true)
	case "panel":
		style = style.Background(lipgloss.Color(theme.selectedBG))
	case "value":
		style = style.Bold(true)
	case "example-prompt":
		style = style.Italic(true).Background(lipgloss.Color(theme.promptBG))
	case "example-prompt-rule":
		style = style.Foreground(lipgloss.Color(theme.muted)).Background(lipgloss.Color(theme.promptBG))
	case "selected":
		style = style.Bold(true).Foreground(lipgloss.Color(theme.selectedFG)).
			Background(lipgloss.Color(theme.selectedBG))
	case "error":
		style = style.Foreground(lipgloss.Color(theme.error)).Bold(true)
	case "notice":
		style = style.Foreground(lipgloss.Color(theme.notice))
	case "accent":
		style = style.Foreground(lipgloss.Color(theme.warning)).Bold(true)
	case "muted":
		style = style.Foreground(lipgloss.Color(theme.muted))
	}
	return style.Render(text)
}

func (m model) skillsHelp() string {
	actions := []string{"/ search", "s save"}
	paneWidth, paneHeight := m.viewportSize()
	_, _, pw, ph := skillsPaneSize(paneWidth, paneHeight)
	if len(m.skillDescriptionRows(pw)) > ph {
		actions = append(actions, "PgUp/PgDn description")
	}
	if len(m.skillAgents()) > 1 {
		actions = append(actions, "p agent")
	}
	if strings.TrimSpace(m.searches[m.provider()]) != "" {
		actions = append([]string{"c clear filter"}, actions...)
	}
	rows := m.skillRows()
	if len(rows) > 0 {
		r := rows[min(m.cursor, len(rows)-1)]
		names := r.members
		if r.name != "" {
			names = []string{r.name}
		}
		editable := len(m.workflowEditableSkills(names)) > 0
		if r.name != "" && (m.selected()[r.name] == "required" || m.selected()[r.name] == "automatic") {
			editable = false
		}
		if r.category != "" {
			actions = append(actions, "Enter expand/collapse")
		}
		if editable && r.name != "" {
			actions = append(actions, "Enter toggle")
		}
	}
	if len(m.workflowEditableSkills(m.matchingMembers(m.scopedSkillNames()))) > 0 {
		label := "a select all"
		if strings.TrimSpace(m.searches[m.provider()]) != "" {
			label = "a select matches"
		}
		all := true
		for _, name := range m.workflowEditableSkills(m.matchingMembers(m.scopedSkillNames())) {
			all = all && m.selected()[name] != ""
		}
		if all {
			label = strings.Replace(label, "select", "deselect", 1)
		}
		actions = append(actions, label)
	}
	if m.wizard || (m.workflowSetup && !m.skipWorkflowAgentPicker()) {
		actions = append(actions, "Tab next")
	}
	actions = append(actions, "? help", "Esc back")
	width := max(1, m.width-4)
	if m.width < 20 || m.height < 10 {
		width = max(1, m.width)
	}
	return ansi.Truncate(strings.Join(actions, " · "), width, "…")
}
