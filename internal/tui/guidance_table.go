package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// guidanceTableRows receives a field record; labels never encode focus or columns.
func (m model) guidanceTableRows(entry menuEntry, width int) []string {
	label := row(entry.selected, entry.label)
	role := "value"
	if entry.selected {
		role = "selected"
	}
	return m.fieldRows(label, entry.description, width, role)
}

func (m model) guidanceHeaderRows(label, description string, width int) []string {
	return m.fieldRows("    "+label, description, width, "muted")
}

func (m model) fieldRows(label, description string, width int, role string) []string {
	width = max(1, width)
	if width < 54 {
		rows := strings.Split(ansi.Hardwrap(m.style(terminalText(label), role), width, true), "\n")
		return append(rows, m.textRows(description, width, 6, "muted")...)
	}
	const labelWidth = 30
	labels := wrapContent(label, labelWidth)
	descriptions := wrapContent(description, width-labelWidth-2)
	var rows []string
	for i := 0; i < max(len(labels), len(descriptions)); i++ {
		left, right := "", ""
		if i < len(labels) {
			left = labels[i]
		}
		if i < len(descriptions) {
			right = descriptions[i]
		}
		rows = append(rows, m.style(padLine(left, labelWidth), role)+"  "+m.style(right, "muted"))
	}
	return rows
}
