package app

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

func (m Model) agentKey(key string) (Model, tea.Cmd) {
	actions := m.AgentActions()
	switch key {
	case "up", "k":
		m.Cursor = max(0, m.Cursor-1)
	case "down", "j":
		m.Cursor = min(max(0, len(actions)-1), m.Cursor+1)
	case "enter":
		if len(actions) == 0 {
			return m, nil
		}
		if m.Page == session.ManagementPage {
			m.ManagedAgent = session.ProviderIDs[m.Cursor]
			m.OpenPage(session.AgentPage, "")
			return m, nil
		}
		switch actions[m.Cursor] {
		case session.InstructionsAction:
			m.ResetDraft()
			m.FocusProvider(m.ManagedAgent)
			m.Session = session.EditSession{Kind: session.InstructionsSession}
			m.SettingsGroup = "guidance"
			m.Wizard = false
			m.OpenPage(session.SettingsPage, "")
		case session.ManageSkillsAction:
			m.OpenSkills(session.AgentPage)
			m.FocusProvider(m.ManagedAgent)
		case session.AddAgentAction:
			m.ResetDraft()
			m.Session = session.EditSession{Kind: session.AddAgentSession}
			m.OpenPage(session.SkillsPage, session.AgentActionLabels[session.AddAgentAction])
			m.Draft.Providers = append(m.Draft.Providers, m.ManagedAgent)
			m.ActiveProvider = m.ManagedAgent
			m.LoadProvider()
			m.SkillScope = nil
			m.Wizard = true
			m.ReplacePage(session.SkillsPage, 0)
		case session.RemoveAgentAction:
			m.ResetDraft()
			if len(m.Saved.Providers) == 1 {
				return m.StartAction(install.Uninstall)
			}
			m.Draft.Providers = slices.DeleteFunc(m.Draft.Providers, func(id string) bool { return id == m.ManagedAgent })
			delete(m.Draft.ByProvider, m.ManagedAgent)
			m.ActiveProvider = m.Draft.Providers[0]
			m.LoadProvider()
			return m.StartSave()
		}
	}
	return m, nil
}
