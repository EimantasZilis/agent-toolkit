package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const menuLabelPadding = 3

// menuTableRows renders action/description records separated by a tab. Narrow
// layouts stack each record while keeping its description attached and indented.
// Column widths depend on the whole menu, never on the focused row.
func (m model) menuTableRows(lines []string, width int, heading string) []string {
	width = max(1, width)
	labelWidth := ansi.StringWidth(heading) + 2
	hasDescriptions := false
	for _, line := range lines {
		if label, description, ok := menuRecord(line); ok {
			hasDescriptions = hasDescriptions || description != ""
			labelWidth = max(labelWidth, ansi.StringWidth(terminalText(label)))
		}
	}
	labelWidth = min(labelWidth+menuLabelPadding, width/2)
	stacked := width < 54
	var rows []string
	headerShown := false
	for i, line := range lines {
		label, description, ok := menuRecord(line)
		if !ok {
			if description, ok := m.descriptionRows(line, width); ok {
				rows = append(rows, description...)
			} else {
				text := m.contentLine(terminalText(line), width, i == 0)
				if m.page == managementPage || m.page == agentPage {
					text = m.overviewLine(terminalText(line), width)
				}
				rows = append(rows, strings.Split(ansi.Hardwrap(ansi.Wrap(text, width, ""), width, true), "\n")...)
			}
			continue
		}
		if !headerShown {
			header := "  " + heading
			if hasDescriptions && stacked {
				header += " / Description"
			}
			if hasDescriptions && !stacked {
				header = padLine("  "+heading, labelWidth) + "  Description"
			}
			rows = append(rows, m.style(ansi.Truncate(header, width, ""), "muted"), m.style(strings.Repeat("─", width), "muted"))
			headerShown = true
		}
		rows = append(rows, m.tableRecordRows(label, description, width, labelWidth, stacked || !hasDescriptions)...)
	}
	return rows
}

// tableRecordRows shares labelled record wrapping between menus and change reviews.
func (m model) tableRecordRows(label, description string, width, labelWidth int, stacked bool) []string {
	var rows []string
	if stacked {
		rows = append(rows, m.menuLabelRows(label, width)...)
		if description != "" {
			rows = append(rows, m.indentedRows("    "+description, width, "muted")...)
		}
		return rows
	}
	labels := m.menuLabelRows(label, labelWidth)
	detailWidth := max(1, width-labelWidth-2)
	descriptions := strings.Split(ansi.Hardwrap(ansi.Wrap(terminalText(description), detailWidth, ""), detailWidth, true), "\n")
	for j := 0; j < max(len(labels), len(descriptions)); j++ {
		left, right := "", ""
		if j < len(labels) {
			left = labels[j]
		}
		if j < len(descriptions) {
			right = m.style(descriptions[j], "muted")
		}
		rows = append(rows, padLine(left, labelWidth)+"  "+right)
	}
	return rows
}

func (m model) menuLabelRows(label string, width int) []string {
	prefix := label[:2] // Records use row's trusted two-character focus marker.
	text := terminalText(label[2:])
	indent := min(2, max(0, width-1))
	padding := min(menuLabelPadding, max(0, width-indent-1))
	available := max(1, width-indent-padding)
	wrapped := strings.Split(ansi.Hardwrap(ansi.Wrap(text, available, ""), available, true), "\n")
	for i, line := range wrapped {
		marker := strings.Repeat(" ", indent)
		if i == 0 {
			marker = prefix[:indent]
		}
		role := "value"
		if prefix == "> " {
			role = "selected"
		}
		wrapped[i] = m.style(padLine(marker+line, width), role)
	}
	return wrapped
}

// Only row-marked records carry layout tabs; paths and status text are prose.
func menuRecord(line string) (string, string, bool) {
	if !strings.HasPrefix(line, "> ") && (!strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "   ")) {
		return "", "", false
	}
	return strings.Cut(line, "\t")
}
