package screen

import (
	"fmt"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/layout"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

func (m Screen) workflowStepContent(width int) render.Content {
	blocks := []render.Block{render.Paragraph(session.Guides[m.WorkflowIndex].Purpose), render.Paragraph("")}
	group := ""
	for i, entry := range session.Guides[m.WorkflowIndex].Entries() {
		if entry.Group != group {
			group = entry.Group
			blocks = append(blocks, render.Paragraph(""), render.Paragraph(group), render.Paragraph(""))
		}
		blocks = append(blocks, render.MenuItem(fmt.Sprint(i), fmt.Sprintf("%d. %s", entry.Number, entry.Step.Label()), "", i == m.WorkflowStepIndex))
	}
	return render.Blocks(blocks, width, "Step")
}

func (m Screen) WorkflowStepRows(width int) ([]string, int) {
	r := m.workflowStepContent(width)
	return r.Rows, r.SelectedStart
}

func (m Screen) WorkflowPreviewSize(width, height int) (int, int) {
	p := layout.Allocate(width, height, layout.Workflow)
	return p.PreviewWidth, p.PreviewHeight
}

func (m Screen) WorkflowCompactRows(width, height int) []string {
	p := layout.Allocate(width, height, layout.Workflow)
	preview := layout.Window(m.WorkflowRender(m.WorkflowGuideBlocks(), p.PreviewWidth), m.WorkflowScroll, p.PreviewHeight)
	rendered := m.workflowStepContent(p.ListWidth)
	list := layout.Window(rendered.Rows, rendered.SelectionOffset(p.ListHeight), p.ListHeight)
	if p.Split {
		rows := make([]string, height)
		for i := range rows {
			rows[i] = render.PadLine(list[i], p.ListWidth) + render.Style(" │ ", "muted") + preview[i]
		}
		return rows
	}
	if p.Divider {
		list = append(list, render.Style(strings.Repeat("─", width), "muted"))
	}
	return append(list, preview...)
}
