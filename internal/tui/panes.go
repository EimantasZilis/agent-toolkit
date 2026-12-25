package tui

import "strings"

// paneFrame separates body columns using the same muted rules as the outer frame.
// Read-only previews do not create a second keyboard focus target.
type paneFrame struct {
	width, divider int
}

func (p paneFrame) edge(m model, bottom bool) string {
	middle := "┬"
	if bottom {
		middle = "┴"
	}
	return m.style("├"+strings.Repeat("─", p.divider-1)+middle+
		strings.Repeat("─", p.width-p.divider-2)+"┤", "muted")
}
