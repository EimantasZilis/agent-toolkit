package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

func (m model) dispatchAction(id actionID, key string) (tea.Model, tea.Cmd) {
	switch id {
	case actionQuit:
		if m.working() {
			if m.operation == loadingOperation {
				return m, tea.Quit
			}
			m.quitAfter = true
			return m, nil
		}
		m.refreshPending = false
		m.closeOverlay()
		return m.requestQuit()
	case actionBack:
		return m.backAction()
	case actionHelp:
		m.showOverlay(helpOverlay)
	case actionCloseHelp:
		m.closeOverlay()
	case actionError:
		m.showOverlay(errorOverlay)
		m.scroll, m.manualScroll = 0, true
	case actionRetry:
		m.err = ""
		m.operation = loadingOperation
		return m, m.Init()
	case actionMove:
		m.manualScroll = false
		if m.overlay == reviewOverlay {
			return m.reviewKey(key)
		}
		if m.page == workflowsPage {
			m.workflowKey(key)
			return m, nil
		}
		if m.page == skillsPage {
			m.editSelection(key)
			return m, nil
		}
		if m.page == agentsSetupPage || m.page == settingsPage {
			return m.edit(key)
		}
		step := 1
		if key == "up" || key == "k" {
			step = -1
		}
		m.cursor += step
	case actionActivate:
		return m.activateAction()
	case actionExpand, actionToggle, actionExplain:
		m.editSelection("enter")
	case actionGroup:
		m.editSelection("space")
	case actionFold:
		m.editSelection(key)
	case actionBulk:
		m.editSelection("a")
	case actionAgent:
		m.switchSkillAgent()
	case actionSearch:
		m.startSearch()
	case actionClearFilter:
		id := m.focusedSearchProvider()
		m.searches[id] = ""
		m.focusDiscovery(id)
	case actionPaths:
		m.settingsDetails = !m.settingsDetails
	case actionTabs:
		return m.changeSetupPage(key)
	case actionSave:
		if m.overlay == unsavedOverlayKind {
			m.closeOverlay()
			if m.wizard {
				m.replacePage(setupReviewPage, 0)
				m.depart = false
				return m, nil
			}
		} else {
			m.depart = false
		}
		return m.startSave()
	case actionDiscard:
		m.closeOverlay()
		if m.refreshPending {
			m.refreshPending = false
			m.restoreDraft(m.saved)
			return m.startAction(install.Refresh)
		}
		m.restoreDraft(m.originalSettings())
		m.setNotice("Changes discarded. Nothing applied.", feedbackInfo)
		return m.leave()
	case actionCancelDeparture:
		m.refreshPending, m.depart = false, false
		m.closeOverlay()
	case actionScroll:
		if m.overlay == reviewOverlay {
			return m.reviewKey(key)
		}
		if m.workflowVisible() {
			m.workflowKey(key)
			return m, nil
		}
		if m.skillsPreviewVisible() {
			m.scrollSkillDescription(key)
			return m, nil
		}
		_, height := m.viewportSize()
		step := max(1, height-1)
		if key == "pgup" {
			step = -step
		}
		m.scroll = max(0, m.viewOffset()+step)
		m.manualScroll = true
	case actionScrollLines:
		step := 1
		if key == "up" || key == "k" {
			step = -1
		}
		m.scroll = max(0, m.viewOffset()+step)
		m.manualScroll = true
	case actionApply:
		return m.reviewKey("y")
	case actionCancelReview:
		return m.reviewKey("enter")
	case actionAcceptInput, actionRestoreInput, actionClearInput, actionDeleteInput, actionMoveInput:
		if m.editingSearch {
			return m.searchKey(key), nil
		}
		return m.editPath(key)
	}
	return m, nil
}

func (m *model) restoreDraft(baseline settings) {
	m.draft = clone(baseline)
	m.removed, m.removedProviders = nil, nil
	m.outputPaths, m.outputModes = nil, nil
	m.loadProvider()
	m.syncOutput()
}

func (m model) activateAction() (tea.Model, tea.Cmd) {
	switch m.page {
	case homePage:
		return m.openArea(m.cursor)
	case settingsMenuPage:
		switch m.cursor {
		case 0:
			return m.navigate(managementPage)
		case 2:
			return m.startAction(install.Uninstall)
		}
		m.session = editSession{kind: settingsSession}
		m.openSettings("storage")
	case managementPage, agentPage:
		return m.agentKey("enter")
	case workflowsPage:
		m.workflowKey("enter")
	case configurePage:
		pages := []route{agentsSetupPage, skillsPage, settingsPage}
		m.openPage(pages[m.cursor], "")
	default:
		return m.edit("enter")
	}
	return m, nil
}
