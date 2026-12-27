package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/keymap"
)

func (m Model) dispatchAction(id keymap.ID, key string) (Model, tea.Cmd) {
	switch id {
	case keymap.Quit:
		if m.Working() {
			if m.Operation == session.LoadingOperation {
				return m, tea.Quit
			}
			m.QuitAfter = true
			return m, nil
		}
		m.RefreshPending = false
		m.CloseOverlay()
		return m.requestQuit()
	case keymap.Back:
		return m.backAction()
	case keymap.Help:
		m.ShowOverlay(session.HelpOverlay)
	case keymap.CloseHelp:
		m.CloseOverlay()
	case keymap.Error:
		m.ShowOverlay(session.ErrorOverlay)
		m.Scroll, m.ManualScroll = 0, true
	case keymap.Retry:
		m.Err = ""
		m.Operation = session.LoadingOperation
		return m, m.Init()
	case keymap.Move:
		m.ManualScroll = false
		if m.Overlay == session.ReviewOverlay {
			return m.reviewKey(key)
		}
		if m.Page == session.WorkflowsPage {
			m.workflowKey(key)
			return m, nil
		}
		if m.Page == session.SkillsPage {
			m.EditSelection(key)
			return m, nil
		}
		if m.Page == session.AgentsSetupPage || m.Page == session.SettingsPage {
			return m.edit(key)
		}
		step := 1
		if key == "up" || key == "k" {
			step = -1
		}
		m.Cursor += step
	case keymap.Activate:
		return m.activateAction()
	case keymap.Expand, keymap.Toggle, keymap.Explain:
		m.EditSelection("enter")
	case keymap.Group:
		m.EditSelection("space")
	case keymap.Fold:
		m.EditSelection(key)
	case keymap.Bulk:
		m.EditSelection("a")
	case keymap.Agent:
		m.SwitchSkillAgent()
	case keymap.Search:
		m.StartSearch()
	case keymap.ClearFilter:
		id := m.FocusedSearchProvider()
		m.Searches[id] = ""
		m.FocusDiscovery(id)
	case keymap.Paths:
		m.SettingsDetails = !m.SettingsDetails
	case keymap.Tabs:
		return m.changeSetupPage(key)
	case keymap.Save:
		if m.Overlay == session.UnsavedOverlayKind {
			m.CloseOverlay()
			if m.Wizard {
				m.ReplacePage(session.SetupReviewPage, 0)
				m.Depart = false
				return m, nil
			}
		} else {
			m.Depart = false
		}
		return m.StartSave()
	case keymap.Discard:
		m.CloseOverlay()
		if m.RefreshPending {
			m.RefreshPending = false
			m.restoreDraft(m.Saved)
			return m.StartAction(install.Refresh)
		}
		m.restoreDraft(m.OriginalSettings())
		m.SetNotice("Changes discarded. Nothing applied.", session.FeedbackInfo)
		return m.leave()
	case keymap.CancelDeparture:
		m.RefreshPending, m.Depart = false, false
		m.CloseOverlay()
	case keymap.Scroll:
		if m.Overlay == session.ReviewOverlay {
			return m.reviewKey(key)
		}
		if m.WorkflowVisible() {
			m.workflowKey(key)
			return m, nil
		}
		if m.SkillsPreviewVisible() {
			m.ScrollSkillDescription(key)
			return m, nil
		}
		_, height := m.ViewportSize()
		step := max(1, height-1)
		if key == "pgup" {
			step = -step
		}
		m.Scroll = max(0, m.ViewOffset()+step)
		m.ManualScroll = true
	case keymap.ScrollLines:
		step := 1
		if key == "up" || key == "k" {
			step = -1
		}
		m.Scroll = max(0, m.ViewOffset()+step)
		m.ManualScroll = true
	case keymap.Apply:
		return m.reviewKey("y")
	case keymap.CancelReview:
		return m.reviewKey("enter")
	case keymap.AcceptInput, keymap.RestoreInput, keymap.ClearInput, keymap.DeleteInput, keymap.MoveInput:
		if m.EditingSearch {
			return m.searchKey(key), nil
		}
		return m.editPath(key)
	}
	return m, nil
}

func (m *Model) restoreDraft(baseline install.Settings) {
	m.Draft = session.NewDraft(baseline)
	m.Removed, m.RemovedProviders = nil, nil
	m.LoadProvider()
	m.SyncOutput()
}

func (m Model) activateAction() (Model, tea.Cmd) {
	switch m.Page {
	case session.HomePage:
		return m.OpenArea(m.Cursor)
	case session.SettingsMenuPage:
		switch m.Cursor {
		case 0:
			return m.navigate(session.ManagementPage)
		case 2:
			return m.StartAction(install.Uninstall)
		}
		m.Session = session.EditSession{Kind: session.SettingsSession}
		m.OpenSettings("storage")
	case session.ManagementPage, session.AgentPage:
		return m.agentKey("enter")
	case session.WorkflowsPage:
		m.workflowKey("enter")
	case session.ConfigurePage:
		pages := []session.Route{session.AgentsSetupPage, session.SkillsPage, session.SettingsPage}
		m.OpenPage(pages[m.Cursor], "")
	default:
		return m.edit("enter")
	}
	return m, nil
}
