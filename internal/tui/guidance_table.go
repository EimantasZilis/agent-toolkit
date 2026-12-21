package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// guidanceTableRows keeps descriptions aligned when they wrap, with a stacked
// layout when the terminal cannot fit both columns.
func (m model) guidanceTableRows(line string, width int) ([]string, bool) {
	label, description, ok := strings.Cut(line, "\t")
	if !ok || (!strings.HasPrefix(label, "    [") && !strings.HasPrefix(label, ">   [") && strings.TrimSpace(label) != "Agent" && strings.TrimSpace(strings.TrimPrefix(label, "> ")) != "Path:") {
		return nil, false
	}

	focused := strings.HasPrefix(label, "> ")
	if width < 54 {
		rows := strings.Split(ansi.Hardwrap(m.contentLine(terminalText(label), width, false), width, true), "\n")
		return append(rows, m.indentedRows("      "+description, width, "muted")...), true
	}

	const labelWidth = 30
	descriptionRows := strings.Split(ansi.Wrap(terminalText(description), width-labelWidth-2, ""), "\n")
	rows := make([]string, 0, len(descriptionRows))
	for i, text := range descriptionRows {
		left := strings.Repeat(" ", labelWidth+2)
		if i == 0 {
			left = padLine(terminalText(label), labelWidth) + "  "
		}
		if focused {
			rows = append(rows, m.style(padLine(left+text, width), "selected"))
		} else {
			rows = append(rows, m.contentLine(left, width, false)+m.style(text, "muted"))
		}
	}
	return rows, true
}
