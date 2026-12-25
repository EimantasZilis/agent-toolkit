package tui

import (
	"fmt"
	"strings"
)

type workflowEntry struct {
	step   workflowStep
	group  string
	number int
}

func (m model) workflowEntries() []workflowEntry {
	var entries []workflowEntry
	var visit func([]workflowStep, string)
	visit = func(steps []workflowStep, group string) {
		for i, step := range steps {
			if step.skill != "" {
				entries = append(entries, workflowEntry{step, group, i + 1})
			}
			for j, path := range step.alternatives {
				visit(path.steps, fmt.Sprintf("Path %c: %s", 'A'+j, path.name))
			}
		}
	}
	visit(workflows[m.workflowIndex].steps, "")
	return entries
}

func stepSummary(step workflowStep) string {
	switch step.skill {
	case "quick-plan":
		return "Investigate feasibility before deciding to build."
	case "requirements-to-tickets":
		return "Split a feature brief into focused tickets."
	case "plan-review":
		return "Check whether a plan is ready to implement."
	case "pr-comment":
		return "Draft a focused review comment."
	case "to-clipboard":
		return "Copy the preceding response as Markdown."
	case "ticket-context":
		return "Understand the ticket and repository."
	case "ticket-to-plan":
		return "Create an implementation plan."
	case "next-commit":
		return "Implement one unit; commit separately."
	case "commit-message":
		return "Draft a message for staged changes."
	case "next-phase":
		return "Implement and commit an entire phase."
	case "review-branch":
		return "Find issues before merging."
	case "test-cases":
		return "Prepare manual tests to run separately."
	case "pr-description":
		return "Draft the pull request description."
	}
	return step.returns
}

func (m model) workflowStepContent(width int) renderedContent {
	blocks := []contentBlock{paragraph(workflows[m.workflowIndex].purpose), paragraph("")}
	group := ""
	for i, entry := range m.workflowEntries() {
		if entry.group != group {
			group = entry.group
			blocks = append(blocks, paragraph(""), paragraph(group), paragraph(""))
		}
		blocks = append(blocks, menuItem(fmt.Sprint(i), fmt.Sprintf("%d. %s", entry.number, entry.step.label()), stepSummary(entry.step), i == m.workflowStepIndex))
	}
	return m.renderContent(blocks, width, "Step")
}
func (m model) workflowStepRows(width int) ([]string, int) {
	r := m.workflowStepContent(width)
	return r.rows, r.selectedStart
}

func (m model) workflowPreviewSize(width, height int) (int, int) {
	p := allocatePanes(width, height, workflowPane)
	return p.previewWidth, p.previewHeight
}

func workflowWindow(rows []string, offset, height int) []string {
	start := min(max(0, offset), max(0, len(rows)-height))
	result := append([]string{}, rows[start:min(len(rows), start+height)]...)
	for len(result) < height {
		result = append(result, "")
	}
	return result
}

func (m model) workflowCompactRows(width, height int) []string {
	p := allocatePanes(width, height, workflowPane)
	preview := workflowWindow(m.workflowRender(m.workflowGuideBlocks(), p.previewWidth), m.workflowScroll, p.previewHeight)
	rendered := m.workflowStepContent(p.listWidth)
	list := workflowWindow(rendered.rows, rendered.selectionOffset(p.listHeight), p.listHeight)
	if p.split {
		rows := make([]string, height)
		for i := range rows {
			rows[i] = padLine(list[i], p.listWidth) + m.style(" │ ", "muted") + preview[i]
		}
		return rows
	}
	if p.divider {
		list = append(list, m.style(strings.Repeat("─", width), "muted"))
	}
	return append(list, preview...)
}
