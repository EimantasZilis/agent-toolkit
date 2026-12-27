package testkit

import (
	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
)

func SearchStatusSkill(m app.Model, name string) app.Model {
	m, _ = Press(m, "/")
	for m.Searches[m.SearchProvider] != "" {
		m, _ = Press(m, "backspace")
	}
	next, _ := m.Update(tea.PasteMsg{Content: name})
	m = next.(app.Model)
	m, _ = Press(m, "enter")
	m, _ = Press(m, "down")
	return m
}
