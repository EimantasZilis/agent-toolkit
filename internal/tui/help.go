package tui

// Help describes the underlying page using exactly the same availability rules
// as command dispatch. The active Help overlay supplies its own close action.
func (m model) helpLines() []string {
	view := m
	if view.overlay == helpOverlay {
		view.overlay = noOverlay
	}
	lines := []string{"Keyboard help", ""}
	for _, a := range availableActions(view.contextActions(), true) {
		if a.id != actionHelp && a.help != "" {
			lines = append(lines, a.help)
		}
	}
	if m.overlay == helpOverlay {
		lines = append(lines, "? / Esc / Backspace: close help")
	}
	return lines
}
