package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

// OpenArea starts a focused session from the read-only home menu.
func (m Model) OpenArea(index int) (Model, tea.Cmd) {
	switch m.HomeActions()[index] {
	case session.WorkflowsAction:
		m.OpenPage(session.WorkflowsPage, "")
		m.Cursor = m.WorkflowIndex
	case session.SkillsAction:
		m.OpenSkills(session.HomePage)
	case session.SetupAction:
		m.BeginInstallation()
	case session.SettingsAction:
		m.ResetDraft()
		m.Session = session.EditSession{Kind: session.SettingsSession}
		m.OpenPage(session.SettingsMenuPage, "")
	}
	return m, nil
}
