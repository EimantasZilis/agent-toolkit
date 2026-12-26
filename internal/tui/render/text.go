package render

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// TextRows applies explicit layout indentation after escaping source text.
func TextRows(text string, width, indent int, role string) []string {
	indent = min(max(0, indent), max(0, width-1))
	prefix := strings.Repeat(" ", indent)
	available := max(1, width-indent)
	wrapped := ansi.Hardwrap(ansi.Wrap(TerminalText(text), available, ""), available, true)
	rows := strings.Split(wrapped, "\n")
	for i, row := range rows {
		rows[i] = Style(prefix+row, role)
	}
	return rows
}

// TerminalText escapes controls visibly so source bytes cannot issue terminal
// commands, hide review rows, or reorder names through Unicode format controls.
func TerminalText(value string) string {
	var out strings.Builder
	for _, r := range value {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029' {
			quoted := strconv.QuoteRune(r)
			out.WriteString(quoted[1 : len(quoted)-1])
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// MarkedLabel prefixes a label with its focus marker.
func MarkedLabel(focused bool, text string) string {
	if focused {
		return "> " + text
	}
	return "  " + text
}
