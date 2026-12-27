// Package screen renders the current session and its contextual controls.
package screen

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/charmbracelet/x/ansi"
)

// Screen renders a terminal session and computes the controls available in each view.
type Screen struct{ session.State }

func (m Screen) ViewportSize() (width, height int) {
	g := m.Layout()
	return g.BodyWidth, g.bodyHeight
}

func (m Screen) contentOffset(content render.Content, height int) int {
	height = max(0, height)
	limit := max(0, len(content.Rows)-height)
	if m.ManualScroll {
		return min(m.Scroll, limit)
	}
	return min(limit, content.SelectionOffset(height))
}

func (m Screen) ViewOffset() int {
	width, height := m.ViewportSize()
	if m.WorkflowVisible() || m.SkillsPreviewVisible() || m.ReviewVisible() {
		return 0
	}
	return m.contentOffset(m.PageContent(width), height)
}

// View keeps navigation and actions outside the independently scrolling body.
func (m Screen) View() tea.View {
	if m.Overlay == session.UnsavedOverlayKind {
		background := m
		background.RefreshPending = false
		background.SetOverlayFlag(session.UnsavedOverlayKind, false)
		v := tea.NewView(m.UnsavedOverlay(background.View().Content))
		v.AltScreen = true
		return v
	}
	g := m.Layout()
	if !g.framed {
		v := tea.NewView(m.compactView(g))
		v.AltScreen = true
		return v
	}
	width, inner, bodyWidth, bodyHeight := g.width, g.BodyWidth, g.BodyWidth, g.bodyHeight

	rendered := m.bodyContent(bodyWidth)
	rows := rendered.Rows
	start := m.contentOffset(rendered, bodyHeight)
	if m.WorkflowVisible() || m.SkillsPreviewVisible() || m.ReviewVisible() {
		start = 0
	}
	border := render.Style("│", "muted")
	rule := func(left, right string) string {
		return render.Style(left+strings.Repeat("─", width-2)+right, "muted")
	}
	line := func(text string) string { return border + " " + render.PadLine(text, inner) + " " + border }
	top, bottom := rule("├", "┤"), rule("├", "┤")
	out := []string{rule("╭", "╮"), line(m.NavigationHeader(inner)), top}
	for i := 0; i < bodyHeight; i++ {
		text := ""
		if start+i < len(rows) {
			text = rows[start+i]
		}
		out = append(out, line(text))
	}

	status := m.StatusLine(inner)
	if start > 0 || start+bodyHeight < len(rows) {
		status += fmt.Sprintf(" · %d–%d/%d", start+1, min(start+bodyHeight, len(rows)), len(rows))
	}
	out = append(out, bottom)
	if m.FieldVisible() {
		for _, field := range m.FilterRows(inner) {
			out = append(out, line(field))
		}
		out = append(out, rule("├", "┤"))
	}
	shortcuts := m.Shortcuts()
	if m.InputActive() {
		shortcuts = m.InputShortcuts(inner)
	}
	out = append(out, line(status), line(render.Style(shortcuts, "muted")), rule("╰", "╯"))
	v := tea.NewView(strings.Join(out, "\n"))
	v.AltScreen = true
	return v
}

const headerPrefix = "agent-toolkit: "

func (m Screen) NavigationHeader(width int) string {
	// On very narrow terminals, reserve the row for the current page.
	parts := strings.Split(m.Breadcrumb(), " › ")
	current := render.TerminalText(parts[len(parts)-1])
	title := ""
	if width >= 32 && ansi.StringWidth(headerPrefix)+ansi.StringWidth(current) <= width {
		title = render.Style(headerPrefix, "title")
		width -= ansi.StringWidth(title)
	}

	path := render.Style(render.TerminalText(m.Breadcrumb()), "muted")
	// Keep the current page visible when its ancestors exceed the header width.
	if length := ansi.StringWidth(path); length > width {
		if ansi.StringWidth(current) <= width && ansi.StringWidth(current)+2 > width {
			return title + render.Style(current, "muted")
		}
		prefix := ansi.Truncate("… ", width, "")
		return title + ansi.TruncateLeft(path, length-width+ansi.StringWidth(prefix), prefix)
	}
	return title + path
}

func (m Screen) shortcutWidth() int {
	return m.Layout().BodyWidth
}

func (m Screen) Shortcuts() string { return m.ContextActions().Footer(m.shortcutWidth(), true) }

func (m Screen) PageShortcuts() string { return m.ContextActions().Footer(m.shortcutWidth(), false) }

func (m Screen) bodyContent(width int) render.Content {
	if m.ReviewVisible() {
		return render.Content{Rows: m.ReviewRows(width)}
	}
	if m.SkillsPreviewVisible() {
		return render.Content{Rows: m.skillsRows(width)}
	}
	if m.WorkflowVisible() {
		return render.Content{Rows: m.workflowRows(width)}
	}
	return m.PageContent(width)
}

func (m Screen) BodyRows(width int) []string { return m.bodyContent(width).Rows }

func (m Screen) PageContent(width int) render.Content {
	if m.SkillsPreviewVisible() {
		blocks := append([]render.Block{render.Heading("Skills"), render.Paragraph("")}, m.selectionBlocksWidth(width)...)
		return render.Blocks(blocks, width, "Action")
	}
	return render.Blocks(m.PageBlocks(), width, "Action")
}

func (m Screen) PageBlocks() []render.Block {
	if m.Loaded && m.Overlay == session.NoOverlay {
		switch m.Page {
		case session.HomePage:
			return m.homeBlocks()
		case session.ManagementPage, session.AgentPage:
			return m.overviewBlocks()
		case session.SettingsMenuPage:
			return m.settingsMenuBlocks()
		case session.SettingsPage:
			return m.settingsBlocks()
		case session.SkillsPage:
			return append([]render.Block{render.Heading("Skills"), render.Paragraph("")}, m.SelectionBlocks()...)
		case session.AgentsSetupPage:
			if m.WorkflowSetup {
				return m.workflowAgentBlocks()
			}
			return append([]render.Block{render.Heading("Agents"), render.Paragraph("")}, m.SelectionBlocks()...)
		case session.WorkflowsPage:
			if m.WorkflowOpen {
				return m.WorkflowGuideBlocks()
			}
			return m.WorkflowNavigationBlocks()
		}
	}
	lines := m.ViewLines()
	if m.Overlay == session.HelpOverlay {
		lines = m.HelpLines()
	}
	var blocks []render.Block
	for i, text := range lines {
		for _, line := range strings.Split(text, "\n") {
			b := render.Paragraph(line)
			if i == 0 {
				b = render.Heading(line)
			}
			if m.Overlay == session.ErrorOverlay || m.Overlay == session.ConflictOverlay {
				b.Role = "error"
			}
			blocks = append(blocks, b)
		}
	}
	return blocks
}
