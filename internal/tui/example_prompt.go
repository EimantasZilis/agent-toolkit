package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// examplePromptRows distinguishes read-only examples from descriptions and inputs.
func (m model) examplePromptRows(line string, width int) ([]string, bool) {
	text := strings.TrimLeft(line, " ")
	if text == "Example prompt" {
		return m.indentedRows(line, width, "muted"), true
	}
	content, ok := strings.CutPrefix(text, "> ")
	if !ok || text == line {
		return nil, false
	}

	return m.exampleQuoteRows(content, len(line)-len(text), width), true
}

// exampleQuoteRows renders an explicitly identified prompt independently of menus.
func (m model) exampleQuoteRows(content string, indentation, width int) []string {
	left, right := 1, 0
	if width >= 6 {
		left, right = 2, 1
	}
	indent := min(indentation, max(0, width-left-right-2))
	prefix := strings.Repeat(" ", indent) + m.style("│"+strings.Repeat(" ", left), "example-prompt-rule")
	// At the smallest widths, put the rule on its own row to retain all text.
	var rows []string
	if width < 3 {
		rows = append(rows, m.style("│", "example-prompt-rule"))
		prefix = ""
	}
	available := max(1, width-ansi.StringWidth(prefix)-right)
	wrapped := ansi.Hardwrap(ansi.Wrap(terminalText(content), available, ""), available, true)
	for _, row := range strings.Split(wrapped, "\n") {
		rows = append(rows, prefix+m.style(padLine(row, available)+strings.Repeat(" ", right), "example-prompt"))
	}
	return rows
}
