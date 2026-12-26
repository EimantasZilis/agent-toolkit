package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/screen"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

func (m Model) reviewKey(key string) (Model, tea.Cmd) {
	items := m.ReviewItems()
	switch key {
	case "up", "k":
		m.ReviewIndex = max(0, m.ReviewIndex-1)
		m.ReviewScroll = 0
	case "down", "j":
		m.ReviewIndex = min(max(0, len(items)-1), m.ReviewIndex+1)
		m.ReviewScroll = 0
	case "pgup", "pgdown":
		width, height := m.ViewportSize()
		rows, anchor := m.ReviewTableRows(items, width)
		base := screen.ReviewBase(anchor, height)
		step := max(1, height-1)
		if key == "pgup" {
			step = -step
		}
		m.ReviewScroll = min(max(0, len(rows)-height-base), max(0, m.ReviewScroll+step))
	case "y", "Y":
		if len(items) > 0 {
			m.SetReviewDialogs(nil)
			return m.Apply()
		}
	case "n", "enter", "backspace":
		m.SetReviewDialogs(nil)
		m.Depart = false
		m.SetNotice("Review canceled; draft preserved.", session.FeedbackInfo)
		if len(items) == 0 {
			m.SetNotice("No changes to apply.", session.FeedbackInfo)
		}
	}
	return m, nil
}
