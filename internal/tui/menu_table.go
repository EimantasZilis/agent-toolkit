package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const menuLabelPadding = 3

// tableRecordRows shares labelled record wrapping between menus and change reviews.
func (m model) tableRecordRows(entry menuEntry, width, labelWidth int, stacked bool) []string {
	description := entry.description
	var rows []string
	if stacked {
		rows = append(rows, m.menuLabelRows(entry, width)...)
		if description != "" {
			rows = append(rows, m.textRows(description, width, 4, "muted")...)
		}
		return rows
	}
	labels := m.menuLabelRows(entry, labelWidth)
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

func (m model) menuLabelRows(entry menuEntry, width int) []string {
	prefix := "  "
	if entry.selected {
		prefix = "> "
	}
	text := terminalText(entry.label)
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
		if entry.selected {
			role = "selected"
		}
		wrapped[i] = m.style(padLine(marker+line, width), role)
	}
	return wrapped
}
