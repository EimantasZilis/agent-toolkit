package render

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// guidanceTableRows receives a field record; labels never encode focus or columns.
func guidanceTableRows(entry Entry, width int) []string {
	label := MarkedLabel(entry.Selected, entry.Label)
	role := "value"
	if entry.Selected {
		role = "selected"
	}
	return fieldRows(label, entry.Description, width, role)
}

func guidanceHeaderRows(label, description string, width int) []string {
	return fieldRows("    "+label, description, width, "muted")
}

func fieldRows(label, description string, width int, role string) []string {
	width = max(1, width)
	if width < 54 {
		rows := strings.Split(ansi.Hardwrap(Style(TerminalText(label), role), width, true), "\n")
		return append(rows, TextRows(description, width, 6, "muted")...)
	}
	const labelWidth = 30
	labels := wrap(label, labelWidth)
	descriptions := wrap(description, width-labelWidth-2)
	var rows []string
	for i := 0; i < max(len(labels), len(descriptions)); i++ {
		left, right := "", ""
		if i < len(labels) {
			left = labels[i]
		}
		if i < len(descriptions) {
			right = descriptions[i]
		}
		rows = append(rows, Style(PadLine(left, labelWidth), role)+"  "+Style(right, "muted"))
	}
	return rows
}
