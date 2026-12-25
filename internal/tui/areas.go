package tui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

type sessionKind uint8

const (
	noSession sessionKind = iota
	skillsSession
	setupSession
	addAgentSession
	settingsSession
	instructionsSession
)

type editSession struct {
	kind sessionKind
}

type areaAction uint8

const (
	workflowsAction areaAction = iota
	skillsAction
	settingsAction
	setupAction
)

func (m model) homeActions() []areaAction {
	actions := []areaAction{workflowsAction, skillsAction, settingsAction}
	if len(m.saved.Providers) == 0 {
		actions = []areaAction{setupAction, skillsAction, workflowsAction}
	}
	return actions
}

func (m *model) openSkills(origin route) {
	m.resetDraft()
	m.session = editSession{kind: skillsSession}
	m.wizard, m.workflowSetup = false, false
	m.skillScope = nil
	if m.page != origin {
		m.resetNavigation(origin)
	}
	action := ""
	if origin == agentPage {
		action = agentActionLabels[manageSkillsAction]
	}
	m.openPage(skillsPage, action)
	m.catalogOnly = len(m.saved.Providers) == 0
	if m.catalogOnly {
		// A temporary presentation provider supplies catalog rows, never an apply request.
		m.draft.Providers = []string{"codex"}
		m.activeProvider = "codex"
		m.loadProvider()
	}
}

type agentAction uint8

const (
	codexAction agentAction = iota
	claudeAction
	manageSkillsAction
	instructionsAction
	addAgentAction
	removeAgentAction
	migrateAction
)

var agentActionLabels = map[agentAction]string{
	codexAction: "Codex", claudeAction: "Claude Code",
	instructionsAction: "Global settings", manageSkillsAction: "Manage skills", addAgentAction: "Add agent",
	removeAgentAction: "Remove toolkit from this agent",
	migrateAction:     "Migrate linked installation",
}

func (m model) agentActions() []agentAction {
	if m.page == agentPage {
		if slices.Contains(m.saved.Providers, m.managedAgent) {
			return []agentAction{instructionsAction, manageSkillsAction, removeAgentAction}
		}
		return []agentAction{addAgentAction}
	}
	actions := []agentAction{codexAction, claudeAction}
	if m.status.Linked {
		actions = append(actions, migrateAction)
	}
	return actions
}

func (m model) managementActions() []string {
	var labels []string
	for _, action := range m.agentActions() {
		labels = append(labels, agentActionLabels[action])
	}
	return labels
}

func (m model) agentKey(key string) (tea.Model, tea.Cmd) {
	actions := m.agentActions()
	switch key {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(max(0, len(actions)-1), m.cursor+1)
	case "enter":
		if len(actions) == 0 {
			return m, nil
		}
		if m.page == managementPage && m.cursor < len(providerIDs) {
			m.managedAgent = providerIDs[m.cursor]
			m.openPage(agentPage, "")
			return m, nil
		}
		switch actions[m.cursor] {
		case instructionsAction:
			m.resetDraft()
			m.focusProvider(m.managedAgent)
			m.session = editSession{kind: instructionsSession}
			m.settingsGroup = "guidance"
			m.wizard = false
			m.openPage(settingsPage, "")
		case manageSkillsAction:
			m.openSkills(agentPage)
			m.focusProvider(m.managedAgent)
		case addAgentAction:
			m.resetDraft()
			m.session = editSession{kind: addAgentSession}
			m.openPage(skillsPage, agentActionLabels[addAgentAction])
			m.draft.Providers = append(m.draft.Providers, m.managedAgent)
			if m.draft.ByProvider == nil {
				m.draft.ByProvider = map[string]install.ProviderSettings{}
				for _, id := range m.saved.Providers {
					m.draft.ByProvider[id] = m.saved.ProviderPreferences(id)
				}
			}
			m.draft.ByProvider[m.managedAgent] = install.ProviderSettings{Concise: m.saved.Concise, FullTemplate: m.saved.FullTemplate, Documentation: m.saved.Documentation}
			m.activeProvider = m.managedAgent
			m.loadProvider()
			m.skillScope = nil
			m.wizard = true
			m.replacePage(skillsPage, 0)
		case removeAgentAction:
			m.resetDraft()
			if len(m.saved.Providers) == 1 {
				return m.startAction(install.Uninstall)
			}
			m.draft.Providers = slices.DeleteFunc(m.draft.Providers, func(id string) bool { return id == m.managedAgent })
			delete(m.draft.ByProvider, m.managedAgent)
			m.activeProvider = m.draft.Providers[0]
			m.loadProvider()
			return m.startSave()
		case migrateAction:
			return m.startAction(install.Migrate)
		}
	}
	return m, nil
}

func (m model) agentBlocks() []contentBlock {
	title := "Agents"
	if m.page == agentPage {
		title = providerName(m.managedAgent)
	}
	blocks := []contentBlock{heading(title), paragraph("")}
	for i, action := range m.agentActions() {
		label := agentActionLabels[action]
		description := installationDescription(action)
		if m.page == managementPage && i < 2 {
			id := providerIDs[i]
			description = "Not configured"
			if slices.Contains(m.saved.Providers, id) {
				description = fmt.Sprintf("Configured · %d installed skills", len(m.status.Observed[id]))
			}
		}
		blocks = append(blocks, menuItem(fmt.Sprint(action), label, description, i == m.cursor))
	}
	return blocks
}

func (m model) agentLines() []string { return contentLines(m.agentBlocks()) }
