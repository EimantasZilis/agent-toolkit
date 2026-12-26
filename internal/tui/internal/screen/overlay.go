package screen

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

func (m Screen) UnsavedOverlay(background string) string {
	p := render.Prompt{
		Title:            "Unsaved changes",
		Body:             session.UnsavedPrompt,
		Shortcuts:        "q Quit · s Save · d Discard changes · Esc Cancel",
		CompactShortcuts: "q Quit · s save · d discard · Esc Cancel",
	}
	if m.RefreshPending {
		p = render.Prompt{
			Title:            "Unsaved configuration",
			Body:             "Refresh uses saved settings. Discard your draft to continue.",
			Shortcuts:        "q Quit · d Discard draft and refresh · Esc Cancel",
			CompactShortcuts: "q Quit · d refresh · Esc Cancel",
		}
	}
	return p.Overlay(background, m.Width, m.Height)
}
