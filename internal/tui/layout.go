package tui

// screenLayout allocates fixed regions before the independently scrolling body.
// Compact screens retain actionable status; fields take precedence when there
// is not enough space for every region.
type screenLayout struct {
	width, bodyWidth, bodyHeight int
	framed                       bool
	header, status, help         bool
	fields                       int
}

func (m model) layout() screenLayout {
	w, h := max(1, m.width), max(1, m.height)
	fields := max(0, m.inputHeight()-1)
	g := screenLayout{width: w, bodyWidth: w, fields: fields}
	g.framed = w >= 20 && h >= 10 && h-7-m.inputHeight() >= 3
	if g.framed {
		g.bodyWidth = w - 4
		g.bodyHeight = h - 7 - m.inputHeight()
		g.header, g.status, g.help = true, true, true
		return g
	}
	g.fields = min(fields, h)
	remaining := h - g.fields
	g.header = remaining > 0 && (fields == 0 || remaining >= 2)
	if m.overlay == reviewOverlay && h == 1 {
		g.header = false
	}
	if g.header {
		remaining--
	}
	// A narrow review needs a separate confirmation row to keep Quit visible.
	g.status = m.overlay == reviewOverlay && w < 15 && remaining >= 3 && len(m.reviewItems()) > 0
	if m.overlay != reviewOverlay && remaining >= 3 {
		g.status = m.page == skillsPage || m.dirty() || m.notice != "" || m.err != "" || m.working()
	}
	if g.status {
		remaining--
	}
	// Retain selected content before secondary help on the smallest screens.
	g.help = remaining >= 2 || (remaining > 0 && (fields > 0 || m.overlay == reviewOverlay))
	if g.help {
		remaining--
	}
	g.bodyHeight = remaining
	return g
}

// paneLayout preserves the same boundaries for empty, category and skill rows.
// Two body rows can still hold both panes by omitting their divider.
type paneLayout struct {
	listWidth, listHeight, previewWidth, previewHeight int
	split, divider                                     bool
}

type paneKind uint8

const (
	skillsPane paneKind = iota
	workflowPane
)

func allocatePanes(width, height int, kind paneKind) paneLayout {
	threshold := 100
	if kind == workflowPane {
		threshold = 90
	}
	p := paneLayout{listWidth: width, listHeight: height, previewWidth: width}
	if height <= 1 {
		return p
	}
	if width >= threshold {
		p.split, p.divider = true, true
		p.listWidth = width * 2 / 5
		if kind == workflowPane {
			p.listWidth = width / 3
		}
		p.previewWidth, p.previewHeight = width-p.listWidth-3, height
		return p
	}
	p.divider = height >= 3
	space := height
	if p.divider {
		space--
	}
	if kind == skillsPane { // Skills gives more space to the list when stacked.
		p.previewHeight = max(1, height/3)
		p.listHeight = max(1, space-p.previewHeight)
	} else {
		p.listHeight = max(1, height/3)
		p.previewHeight = space - p.listHeight
	}
	return p
}

// Resize retains selection and clamps each independent scrolling region.
func (m *model) clampLayoutScroll() {
	width, height := m.viewportSize()
	if m.skillsPreviewVisible() {
		_, _, pw, ph := skillsPaneSize(width, height)
		m.descriptionScroll = min(max(0, m.descriptionScroll), max(0, len(m.skillDescriptionRows(pw))-ph))
		return
	}
	if m.workflowVisible() && m.workflowOpen {
		pw, ph := m.workflowPreviewSize(width, m.workflowGuideHeight(width, height))
		m.workflowScroll = min(max(0, m.workflowScroll), max(0, len(m.workflowRender(m.workflowGuideBlocks(), pw))-ph))
		return
	}
	if m.reviewVisible() {
		rows, anchor := m.reviewTableRows(m.reviewItems(), width)
		m.reviewScroll = min(max(0, m.reviewScroll), max(0, len(rows)-height-reviewBase(anchor, height)))
		return
	}
	m.scroll = min(max(0, m.scroll), max(0, len(m.pageContent(width).rows)-height))
}
