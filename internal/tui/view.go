package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m model) viewportSize() (width, height int) {
	g := m.layout()
	return g.bodyWidth, g.bodyHeight
}

func (m model) contentOffset(content renderedContent, height int) int {
	height = max(0, height)
	limit := max(0, len(content.rows)-height)
	if m.manualScroll {
		return min(m.scroll, limit)
	}
	return min(limit, content.selectionOffset(height))
}

func (m model) viewOffset() int {
	width, height := m.viewportSize()
	if m.workflowVisible() || m.skillsPreviewVisible() || m.reviewVisible() {
		return 0
	}
	return m.contentOffset(m.pageContent(width), height)
}

// View keeps navigation and actions outside the independently scrolling body.
func (m model) View() tea.View {
	if m.overlay == unsavedOverlayKind {
		background := m
		background.refreshPending = false
		background.setOverlayFlag(unsavedOverlayKind, false)
		v := tea.NewView(m.unsavedOverlay(background.View().Content))
		v.AltScreen = true
		return v
	}
	g := m.layout()
	if !g.framed {
		v := tea.NewView(m.compactView(g))
		v.AltScreen = true
		return v
	}
	width, inner, bodyWidth, bodyHeight := g.width, g.bodyWidth, g.bodyWidth, g.bodyHeight

	rendered := m.bodyContent(bodyWidth)
	rows := rendered.rows
	start := m.contentOffset(rendered, bodyHeight)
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

	status := m.statusLine(inner)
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
	parts := strings.Split(m.breadcrumb(), " › ")
	current := terminalText(parts[len(parts)-1])
	title := ""
	if width >= 32 && ansi.StringWidth("agent-toolkit: ")+ansi.StringWidth(current) <= width {
		title = m.style("agent-toolkit: ", "title")
		width -= ansi.StringWidth(title)
	}

	path := m.style(terminalText(m.breadcrumb()), "muted")
	// Keep the current page visible when its ancestors exceed the header width.
	if length := ansi.StringWidth(path); length > width {
		if ansi.StringWidth(current) <= width && ansi.StringWidth(current)+2 > width {
			return title + m.style(current, "muted")
		}
		prefix := ansi.Truncate("… ", width, "")
		return title + ansi.TruncateLeft(path, length-width+ansi.StringWidth(prefix), prefix)
	}
	return title + path
}

func (m model) shortcutWidth() int {
	return m.layout().bodyWidth
}
func (m model) shortcuts() string { return m.actionFooter(m.shortcutWidth(), true) }

func quitShortcuts(text string, width int) string {
	return footerShortcuts(text, "q Quit", width)
}

func footerShortcuts(text, quit string, width int) string {
	if width < ansi.StringWidth(quit)+3 {
		return ansi.Truncate(quit, width, "")
	}
	text = fitActions(strings.Split(text, " · "), width-ansi.StringWidth(quit)-3)
	if text == "" {
		return quit
	}
	return text + " · " + quit
}

func (m model) pageShortcuts() string { return m.actionFooter(m.shortcutWidth(), false) }

func (m model) bodyContent(width int) renderedContent {
	if m.reviewVisible() {
		return renderedContent{rows: m.reviewRows(width)}
	}
	if m.skillsPreviewVisible() {
		return renderedContent{rows: m.skillsRows(width)}
	}
	if m.workflowVisible() {
		return renderedContent{rows: m.workflowRows(width)}
	}
	return m.pageContent(width)
}

func (m model) bodyRows(width int) []string { return m.bodyContent(width).rows }

func (m model) pageContent(width int) renderedContent {
	if m.skillsPreviewVisible() {
		blocks := append([]contentBlock{heading("Skills"), paragraph("")}, m.selectionBlocksWidth(width)...)
		return m.renderContent(blocks, width, "Action")
	}
	return m.renderContent(m.pageBlocks(), width, "Action")
}

func (m model) pageBlocks() []contentBlock {
	if m.loaded && m.overlay == noOverlay {
		switch m.page {
		case homePage:
			return m.homeBlocks()
		case managementPage, agentPage:
			return m.overviewBlocks()
		case settingsMenuPage:
			return m.settingsMenuBlocks()
		case settingsPage:
			return m.settingsBlocks()
		case skillsPage:
			return append([]contentBlock{heading("Skills"), paragraph("")}, m.selectionBlocks()...)
		case agentsSetupPage:
			if m.workflowSetup {
				return m.workflowAgentBlocks()
			}
			return append([]contentBlock{heading("Agents"), paragraph("")}, m.selectionBlocks()...)
		case workflowsPage:
			if m.workflowOpen {
				return m.workflowGuideBlocks()
			}
			return m.workflowNavigationBlocks()
		}
	}
	lines := m.viewLines()
	if m.overlay == helpOverlay {
		lines = m.helpLines()
	}
	var blocks []contentBlock
	for i, text := range lines {
		for _, line := range strings.Split(text, "\n") {
			b := paragraph(line)
			if i == 0 {
				b = heading(line)
			}
			if m.overlay == errorOverlay || m.overlay == conflictOverlay {
				b.role = "error"
			}
			blocks = append(blocks, b)
		}
	}
	return blocks
}

func (m model) sectionHeading(text string, width int) string {
	remaining := min(width, 56) - ansi.StringWidth(text) - 1
	if remaining > 0 {
		text += " " + strings.Repeat("─", remaining)
	}
	return m.style(text, "heading")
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
