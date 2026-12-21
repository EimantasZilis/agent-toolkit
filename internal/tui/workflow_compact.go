package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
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

func (m model) workflowStepRows(width int) ([]string, int) {
	var lines []string
	group := ""
	for i, entry := range m.workflowEntries() {
		if entry.group != group {
			group = entry.group
			lines = append(lines, "", group, "")
		}
		label := fmt.Sprintf("%d. %s", entry.number, entry.step.label())
		lines = append(lines, row(i == m.workflowStepIndex, label)+"\t")
	}
	rows := m.workflowRender([]string{workflows[m.workflowIndex].purpose, ""}, width)
	rows = append(rows, m.menuTableRows(lines, width, "Step")...)
	anchor := 0
	for i, line := range rows {
		if strings.HasPrefix(ansi.Strip(line), "> ") {
			anchor = i
		}
	}
	return rows, anchor
}

func (m model) workflowPreviewSize(width, height int) (int, int) {
	if height < 4 {
		return width, height
	}
	if width >= 90 {
		return width - width/3 - 3, height
	}
	return width, max(1, height-max(1, height/3)-1)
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
	previewWidth, previewHeight := m.workflowPreviewSize(width, height)
	preview := workflowWindow(m.workflowRender(m.workflowGuideLines(), previewWidth), m.workflowScroll, previewHeight)
	if height < 4 {
		return preview
	}
	if width >= 90 {
		listWidth := width / 3
		list, anchor := m.workflowStepRows(listWidth)
		list = workflowWindow(list, max(0, anchor-height+3), height)
		rows := make([]string, height)
		for i := range rows {
			rows[i] = list[i] + strings.Repeat(" ", max(0, listWidth-ansi.StringWidth(list[i]))) +
				m.style(" │ ", "muted") + preview[i]
		}
		return rows
	}
	listHeight := max(1, height/3)
	list, anchor := m.workflowStepRows(width)
	rows := workflowWindow(list, max(0, anchor-listHeight+1), listHeight)
	rows = append(rows, m.style(strings.Repeat("─", width), "muted"))
	return append(rows, preview...)
}
