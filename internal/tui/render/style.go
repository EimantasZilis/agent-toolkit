package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// SectionHeading styles a section title and fills available space with a rule.
func SectionHeading(text string, width int) string {
	remaining := min(width, 56) - ansi.StringWidth(text) - 1
	if remaining > 0 {
		text += " " + strings.Repeat("─", remaining)
	}
	return Style(text, "heading")
}

// ClippedRows marks the last visible row when content exceeds a positive height.
func ClippedRows(rows []string, height, width int) []string {
	if len(rows) <= height {
		return rows
	}
	rows = append([]string(nil), rows[:height]...)
	rows[height-1] = ansi.Truncate(rows[height-1], max(0, width-1), "") + "…"
	return rows
}

// PadLine clips and pads a styled line to its display width.
func PadLine(line string, width int) string {
	line = ansi.Truncate(line, width, "")
	return line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
}

// Style applies the terminal theme role to text.
func Style(text, role string) string {
	theme := defaultTheme
	style := lipgloss.NewStyle()
	switch role {
	case "title":
		style = style.Foreground(lipgloss.Color(theme.accent)).Bold(true)
	case "heading":
		style = style.Foreground(lipgloss.Color(theme.heading)).Bold(true)
	case "panel":
		style = style.Background(lipgloss.Color(theme.selectedBG))
	case "value":
		style = style.Bold(true)
	case "example-prompt":
		style = style.Italic(true).Background(lipgloss.Color(theme.promptBG))
	case "example-prompt-rule":
		style = style.Foreground(lipgloss.Color(theme.muted)).Background(lipgloss.Color(theme.promptBG))
	case "selected":
		style = style.Bold(true).Foreground(lipgloss.Color(theme.selectedFG)).
			Background(lipgloss.Color(theme.selectedBG))
	case "error":
		style = style.Foreground(lipgloss.Color(theme.error)).Bold(true)
	case "notice":
		style = style.Foreground(lipgloss.Color(theme.notice))
	case "accent":
		style = style.Foreground(lipgloss.Color(theme.warning)).Bold(true)
	case "muted":
		style = style.Foreground(lipgloss.Color(theme.muted))
	}
	return style.Render(text)
}

type uiTheme struct {
	accent, heading, selectedFG, selectedBG string
	error, notice, warning, muted, promptBG string
}

var defaultTheme = uiTheme{
	accent: "#89DDFF", heading: "#89DDFF",
	selectedFG: "#F8F8F2", selectedBG: "#34495E", error: "#FF6B6B",
	notice: "#A6E3A1", warning: "#F9C74F", muted: "#7F849C", promptBG: "#3A4050",
}
