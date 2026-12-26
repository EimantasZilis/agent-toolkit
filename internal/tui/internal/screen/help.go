package screen

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/keymap"
)

// Help describes the underlying page using exactly the same availability rules
// as command dispatch. The active Help overlay supplies its own close action.
func (m Screen) HelpLines() []string {
	view := m
	if view.Overlay == session.HelpOverlay {
		view.Overlay = session.NoOverlay
	}
	lines := []string{"Keyboard help", ""}
	for _, a := range view.ContextActions().Available(true) {
		if a.ID != keymap.Help && a.Help != "" {
			lines = append(lines, a.Help)
		}
	}
	if m.Overlay == session.HelpOverlay {
		lines = append(lines, "? / Esc / Backspace: close help")
	}
	return lines
}
