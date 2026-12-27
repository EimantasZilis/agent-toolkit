package screen

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

// screenLayout allocates fixed regions before the independently scrolling body.
// Compact screens retain actionable status; fields take precedence when there
// is not enough space for every region.
type screenLayout struct {
	width, BodyWidth, bodyHeight int
	framed                       bool
	header, Status, help         bool
	fields                       int
}

func (m Screen) Layout() screenLayout {
	w, h := max(1, m.Width), max(1, m.Height)
	fields := max(0, m.inputHeight()-1)
	g := screenLayout{width: w, BodyWidth: w, fields: fields}
	g.framed = w >= 20 && h >= 10 && h-7-m.inputHeight() >= 3
	if g.framed {
		g.BodyWidth = w - 4
		g.bodyHeight = h - 7 - m.inputHeight()
		g.header, g.Status, g.help = true, true, true
		return g
	}
	g.fields = min(fields, h)
	remaining := h - g.fields
	g.header = remaining > 0 && (fields == 0 || remaining >= 2)
	if m.Overlay == session.ReviewOverlay && h == 1 {
		g.header = false
	}
	if g.header {
		remaining--
	}
	// A narrow review needs a separate confirmation row to keep Quit visible.
	g.Status = m.Overlay == session.ReviewOverlay && w < 15 && remaining >= 3 && len(m.ReviewItems()) > 0
	if m.Overlay != session.ReviewOverlay && remaining >= 3 {
		g.Status = m.Page == session.SkillsPage || m.Dirty() || m.Notice != "" || m.Err != "" || m.Working()
	}
	if g.Status {
		remaining--
	}
	// Retain selected content before secondary help on the smallest screens.
	g.help = remaining >= 2 || (remaining > 0 && (fields > 0 || m.Overlay == session.ReviewOverlay))
	if g.help {
		remaining--
	}
	g.bodyHeight = remaining
	return g
}

// Resize retains selection and clamps each independent scrolling region.
func (m *Screen) ClampLayoutScroll() {
	width, height := m.ViewportSize()
	if m.SkillsPreviewVisible() {
		_, _, pw, ph := skillsPaneSize(width, height)
		m.DescriptionScroll = min(max(0, m.DescriptionScroll), max(0, len(m.SkillDescriptionRows(pw))-ph))
		return
	}
	if m.WorkflowVisible() && m.WorkflowOpen {
		pw, ph := m.WorkflowPreviewSize(width, m.WorkflowGuideHeight(width, height))
		m.WorkflowScroll = min(max(0, m.WorkflowScroll), max(0, len(m.WorkflowRender(m.WorkflowGuideBlocks(), pw))-ph))
		return
	}
	if m.ReviewVisible() {
		rows, anchor := m.ReviewTableRows(m.ReviewItems(), width)
		m.ReviewScroll = min(max(0, m.ReviewScroll), max(0, len(rows)-height-ReviewBase(anchor, height)))
		return
	}
	m.Scroll = min(max(0, m.Scroll), max(0, len(m.PageContent(width).Rows)-height))
}
