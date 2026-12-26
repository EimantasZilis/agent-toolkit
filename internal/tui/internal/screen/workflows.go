package screen

import (
	"fmt"
	"slices"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/charmbracelet/x/ansi"
)

func (m Screen) WorkflowNavigationBlocks() []render.Block {
	blocks := []render.Block{render.Heading("Choose a workflow"), render.Paragraph("")}
	for i, w := range session.Guides {
		blocks = append(blocks, render.MenuItem(fmt.Sprint(i), w.Name, w.Purpose, i == m.Cursor))
	}
	return blocks
}

func (m Screen) workflowNavigationLines() []string { return render.Lines(m.WorkflowNavigationBlocks()) }

func (m Screen) WorkflowGuideBlocks() []render.Block {
	step := session.Guides[m.WorkflowIndex].Entries()[m.WorkflowStepIndex].Step
	blocks := []render.Block{render.Heading(step.Label()), render.Paragraph(""), render.Labelled("Description", step.Summary()), render.Labelled("When", step.When), render.Labelled("Requires", step.Requires), render.Paragraph("")}
	if m.WorkflowStepIndex == 0 {
		blocks = append(blocks, render.Paragraph("Replace <placeholders> with your task's paths, links, or details."), render.Paragraph(""))
	}
	blocks = append(blocks, render.Block{Kind: render.PromptBlock, Text: step.Prompt}, render.Paragraph(""), render.Labelled("Returns", step.Returns))
	if step.Next != "" {
		blocks = append(blocks, render.Labelled("Next", step.Next))
	}
	return blocks
}

func (m Screen) WorkflowGuideLines() []string { return render.Lines(m.WorkflowGuideBlocks()) }

func (m Screen) workflowLines() []string {
	if !m.WorkflowOpen {
		return m.workflowNavigationLines()
	}
	return m.WorkflowGuideLines()
}

func (m Screen) WorkflowRender(blocks []render.Block, width int) []string {
	return render.Blocks(blocks, width, "Workflow").Rows
}

func (m Screen) WorkflowGuideHeight(width, height int) int {
	height -= len(m.workflowStatusRows(width, height))
	if height >= 4 {
		height-- // Separate status only when both guide panes still fit.
	}
	return height
}

// workflowStatusRows reserves two rows for the guide's list and preview. When
// per-agent status would displace either pane, show one installation summary.
func (m Screen) workflowStatusRows(width, height int) []string {
	if height < 3 {
		return nil
	}
	rows := m.WorkflowActionRows(width)
	if len(rows) <= height-2 {
		return rows
	}
	ids := m.InstalledProviders()
	text := "Set up an agent first."
	if len(ids) > 0 {
		missing := 0
		for _, id := range ids {
			for _, name := range m.WorkflowSkills() {
				if !slices.Contains(m.Status.Observed[id], name) {
					missing++
				}
			}
		}
		text = "All skills installed"
		if missing > 0 {
			text = fmt.Sprintf("%d skills missing", missing)
			if missing == 1 {
				text = "1 skill missing"
			}
		}
		if len(ids) > 1 && missing > 0 {
			text = fmt.Sprintf("%d missing · %d agents", missing, len(ids))
		}
	}
	return []string{render.Style(ansi.Truncate(text, width, "…"), "muted")}
}

func (m Screen) WorkflowActionRows(width int) []string {
	var lines []string
	for _, id := range m.InstalledProviders() {
		missing := 0
		for _, name := range m.WorkflowSkills() {
			if !slices.Contains(m.Status.Observed[id], name) {
				missing++
			}
		}
		status := "All workflow skills installed"
		if missing > 0 {
			status = fmt.Sprintf("%d workflow skills missing", missing)
			if missing == 1 {
				status = "1 workflow skill missing"
			}
		}
		lines = append(lines, labels.Provider(id)+": "+status)
	}
	if len(m.Saved.Providers) == 0 {
		return m.WorkflowRender([]render.Block{render.Paragraph("Set up an agent from Home › Set up to install workflow skills.")}, width)
	}
	if len(m.InstalledProviders()) == 0 {
		lines = append([]string{"No agents installed. Open Home › Skills to set up an agent first.", ""}, lines...)
	}
	blocks := make([]render.Block, 0, len(lines))
	for _, line := range lines {
		blocks = append(blocks, render.Paragraph(line))
	}
	return m.WorkflowRender(blocks, width)
}

func (m Screen) workflowRows(width int) []string {
	_, height := m.ViewportSize()
	if !m.WorkflowOpen {
		rendered := render.Blocks(m.WorkflowNavigationBlocks(), width, "Workflow")
		rows := rendered.Rows
		start := min(max(0, len(rows)-height), rendered.SelectionOffset(height))
		return rows[start:min(len(rows), start+height)]
	}

	bodyHeight := m.WorkflowGuideHeight(width, height)
	body := m.WorkflowCompactRows(width, bodyHeight)
	status := m.workflowStatusRows(width, height)
	if bodyHeight+len(status) < height {
		body = append(body, "")
	}
	return append(body, status...)
}

func (m Screen) WorkflowVisible() bool {
	return m.Loaded && m.Page == session.WorkflowsPage && m.Overlay == session.NoOverlay
}

// workflowPreviewOverflows uses the same allocation as rendering and scrolling.
func (m Screen) WorkflowPreviewOverflows() bool {
	if !m.WorkflowOpen {
		return false
	}
	width, height := m.ViewportSize()
	width, height = m.WorkflowPreviewSize(width, m.WorkflowGuideHeight(width, height))
	return height > 0 && len(m.WorkflowRender(m.WorkflowGuideBlocks(), width)) > height
}
