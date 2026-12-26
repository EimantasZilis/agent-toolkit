package skills

import (
	"slices"
	"strings"
	"unicode"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/charmbracelet/x/ansi"
)

// Columns reserves installation status before truncating labels.
type Columns struct{ skill, installed, details int }

// LabelWidth uses the whole scoped catalog so filtering and folding do
// not move the status columns.
func (c Catalog) LabelWidth(scope []string) int {
	width := ansi.StringWidth("Skill / category")
	for _, item := range c {
		if scope != nil && !slices.Contains(scope, item.Name) {
			continue
		}
		width = max(width, 4+ansi.StringWidth(render.TerminalText(item.Name)), 2+ansi.StringWidth(render.TerminalText(GroupLabel(item.Category))))
	}
	return width
}

// Columns allocates the table width for the current browsing mode.
func (c Catalog) Columns(width int, scope []string, catalogOnly bool) Columns {
	labelWidth := c.LabelWidth(scope)
	if catalogOnly {
		return Columns{skill: min(labelWidth, max(1, width-7))}
	}
	columns := Columns{installed: 9}
	available := max(1, width-9-columns.installed)
	if width >= 100 {
		columns.details = max(16, available/3)
		available -= columns.details + 2
	}
	columns.skill = min(labelWidth, available)
	if columns.details > 0 {
		columns.details = max(0, width-9-columns.installed-columns.skill-2)
	}
	return columns
}

// Header returns the column headings with selection indentation.
func (c Columns) Header() string {
	return "  " + c.Row("", "Skill / category", "Installed", "Notes")
}

// Row formats a skill or category at the same widths as the header.
func (c Columns) Row(toggle, label, installed, details string) string {
	text := render.PadLine(toggle, 3) + "  " + render.PadLine(ansi.Truncate(render.TerminalText(label), c.skill, "…"), c.skill)
	if c.installed > 0 {
		installed = strings.Repeat(" ", max(0, c.installed-ansi.StringWidth(installed))/2) + installed
		text += "  " + render.PadLine(installed, c.installed)
	}
	if c.details > 0 {
		text += "  " + ansi.Truncate(render.TerminalText(details), c.details, "…")
	}
	return strings.TrimRight(text, " ")
}

// GroupLabel capitalizes a category name for display.
func GroupLabel(category string) string {
	label := []rune(category)
	if len(label) > 0 {
		label[0] = unicode.ToUpper(label[0])
	}
	return string(label)
}
