package app

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

func (m Model) changeSetupPage(key string) (Model, tea.Cmd) {
	if (m.Page == session.AgentsSetupPage || m.Page == session.SkillsPage || (m.Wizard && (m.Page == session.SettingsPage || m.Page == session.SetupReviewPage))) && (m.Wizard || m.WorkflowSetup) {
		pages := []session.Route{session.AgentsSetupPage, session.SkillsPage}
		if m.Wizard {
			pages = []session.Route{session.AgentsSetupPage, session.SkillsPage, session.SetupReviewPage}
			if m.Session.Kind == session.AddAgentSession {
				pages = []session.Route{session.SkillsPage, session.SetupReviewPage}
			}
		}
		index := slices.Index(pages, m.Page)
		step := 1
		if key == "shift+tab" {
			step = len(pages) - 1
		}
		next := pages[(index+step)%len(pages)]
		if m.Wizard && m.Page == session.SettingsPage {
			if _, err := m.MissingOutputs(); err != nil {
				m.Err = err.Error()
				return m, nil
			}
		}
		if m.WorkflowSetup {
			if m.Page == session.SkillsPage && !m.SkipWorkflowAgentPicker() {
				m.ReplacePage(session.AgentsSetupPage, m.Positions[session.AgentsSetupPage])
				m.Scroll, m.ManualScroll = 0, false
			}
			return m, nil
		}
		if m.Page == session.AgentsSetupPage && len(m.EnabledProviders()) == 0 {
			m.Err = "Choose at least one agent before continuing."
			return m, nil
		}
		m.Positions[m.Page] = m.Cursor
		m.ReplacePage(next, m.Positions[next])
		if next == session.SkillsPage && m.SkillScope != nil {
			m.Cursor = max(0, min(m.Cursor, len(m.SkillRows())-1))
		}
		m.Scroll, m.ManualScroll = 0, false
	}
	return m, nil
}

func (m Model) backAction() (Model, tea.Cmd) {
	if m.Overlay == session.ConflictOverlay || m.Overlay == session.ErrorOverlay {
		m.CloseOverlay()
		m.Err = ""
		m.SetNotice("Nothing applied; draft preserved.", session.FeedbackInfo)
		return m, nil
	}
	if m.Page == session.WorkflowsPage && m.WorkflowOpen {
		m.workflowKey("backspace")
		return m, nil
	}
	if m.Page == session.SkillsPage && m.Wizard && m.Session.Kind != session.AddAgentSession {
		m.ReplacePage(session.AgentsSetupPage, m.Positions[session.AgentsSetupPage])
		return m, nil
	}
	if m.Page == session.SetupReviewPage || (m.Wizard && m.Page == session.SettingsPage) {
		m.ReplacePage(session.SkillsPage, m.Positions[session.SkillsPage])
		return m, nil
	}
	if m.Page == session.SettingsPage && !m.Wizard && (m.Session.Kind == session.SettingsSession || m.Session.Kind == session.SkillsSession || len(m.Parents) > 0 && m.Parents[len(m.Parents)-1].Page == session.SettingsPage) {
		m.ReturnPage()
		return m, nil
	}
	return m.requestBack()
}

func (m Model) navigate(page session.Route) (Model, tea.Cmd) {
	return m.requestDeparture(session.NavigationDestination{Page: page})
}

func (m Model) requestBack() (Model, tea.Cmd) {
	return m.requestDeparture(session.NavigationDestination{Back: true})
}

func (m Model) requestQuit() (Model, tea.Cmd) {
	return m.requestDeparture(session.NavigationDestination{Quit: true})
}

func (m Model) requestDeparture(target session.NavigationDestination) (Model, tea.Cmd) {
	m.Err = ""
	m.Target, m.Depart = target, true
	if m.Dirty() {
		m.ShowOverlay(session.UnsavedOverlayKind)
		return m, nil
	}
	return m.leave()
}

func (m Model) leave() (Model, tea.Cmd) {
	m.Depart = false
	if m.Target.Quit {
		return m, tea.Quit
	}
	if m.Target.Back {
		m.ReturnPage()
	} else {
		m.GoToPage(m.Target.Page)
	}
	m.Wizard = false
	m.Initial = nil
	m.CatalogOnly = false
	m.ResetDraft()
	if m.Page == session.SkillsPage && len(m.Saved.Providers) == 0 {
		m.OpenSkills(session.HomePage)
	}
	if m.WorkflowSetup && m.Page == session.WorkflowsPage {
		m.WorkflowSetup = false
		m.WorkflowOpen = true
	}
	return m, nil
}
