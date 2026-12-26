package render

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// exampleQuoteRows renders an explicitly identified prompt independently of menus.
func exampleQuoteRows(content string, indentation, width int) []string {
	left, right := 1, 0
	if width >= 6 {
		left, right = 2, 1
	}
	indent := min(indentation, max(0, width-left-right-2))
	prefix := strings.Repeat(" ", indent) + Style("│"+strings.Repeat(" ", left), "example-prompt-rule")
	// At the smallest widths, put the rule on its own row to retain all text.
	var rows []string
	if width < 3 {
		rows = append(rows, Style("│", "example-prompt-rule"))
		prefix = ""
	}
	available := max(1, width-ansi.StringWidth(prefix)-right)
	wrapped := ansi.Hardwrap(ansi.Wrap(TerminalText(content), available, ""), available, true)
	for _, row := range strings.Split(wrapped, "\n") {
		rows = append(rows, prefix+Style(PadLine(row, available)+strings.Repeat(" ", right), "example-prompt"))
	}
	return rows
}
