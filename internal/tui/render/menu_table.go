package render

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const menuLabelPadding = 3

// RecordRows shares labelled record wrapping between menus and change reviews.
func RecordRows(entry Entry, width, labelWidth int, stacked bool) []string {
	description := entry.Description
	var rows []string
	if stacked {
		rows = append(rows, menuLabelRows(entry, width)...)
		if description != "" {
			rows = append(rows, TextRows(description, width, 4, "muted")...)
		}
		return rows
	}
	labels := menuLabelRows(entry, labelWidth)
	detailWidth := max(1, width-labelWidth-2)
	descriptions := strings.Split(ansi.Hardwrap(ansi.Wrap(TerminalText(description), detailWidth, ""), detailWidth, true), "\n")
	for j := 0; j < max(len(labels), len(descriptions)); j++ {
		left, right := "", ""
		if j < len(labels) {
			left = labels[j]
		}
		if j < len(descriptions) {
			right = Style(descriptions[j], "muted")
		}
		rows = append(rows, PadLine(left, labelWidth)+"  "+right)
	}
	return rows
}

func menuLabelRows(entry Entry, width int) []string {
	prefix := "  "
	if entry.Selected {
		prefix = "> "
	}
	text := TerminalText(entry.Label)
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
		if entry.Selected {
			role = "selected"
		}
		wrapped[i] = Style(PadLine(marker+line, width), role)
	}
	return wrapped
}
