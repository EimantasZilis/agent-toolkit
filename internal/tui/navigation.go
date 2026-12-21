package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

// openArea starts a focused session from the read-only home menu.
func (m model) openArea(index int) (tea.Model, tea.Cmd) {
	switch m.homeActions()[index] {
	case workflowsAction:
		m.page, m.cursor = workflowsPage, m.workflowIndex
	case skillsAction:
		m.openSkills(homePage)
	case setupAction:
		m.beginInstallation()
	case settingsAction:
		m.resetDraft()
		m.session = editSession{settingsSession, homePage}
		m.page, m.cursor = settingsMenuPage, 0
	}
	return m, nil
}

func (m *model) resetDraft() {
	m.draft = clone(m.saved)
	m.initial = nil
	m.removed, m.removedProviders = nil, nil
	m.outputPaths, m.outputModes = nil, nil
	m.loadProvider()
	m.shareStorage()
	m.syncOutput()
}

func (m *model) beginInstallation() {
	entryBreadcrumb := m.pageBreadcrumb()
	m.session = editSession{setupSession, m.page}
	m.catalogOnly = false
	m.setupOrigin = m.page
	switch m.page {
	case workflowsPage:
		m.setupBreadcrumb = m.pageBreadcrumb() + " › Set up required skills"
	case skillsPage:
		m.setupBreadcrumb = entryBreadcrumb + " › Set up"
	case managementPage:
		m.setupBreadcrumb = m.pageBreadcrumb() + " › " + m.managementActions()[m.cursor]
	default:
		m.setupBreadcrumb = "Home › Set up"
	}
	m.resetDraft()
	m.skillScope = nil
	m.settingsGroup = ""
	m.wizard = len(m.saved.Providers) == 0
	if m.wizard {
		m.globalOutput = true
		m.draft.Output = m.outputPath
		initial := clone(m.draft)
		m.initial = &initial
	}
	m.page, m.cursor = agentsSetupPage, 0
	if len(m.enabledProviders()) == 1 {
		m.page = skillsPage
	}
}

func (m model) homeLabel(action areaAction) string {
	if len(m.saved.Providers) == 0 {
		switch action {
		case workflowsAction:
			return "Explore workflows"
		case skillsAction:
			return "Browse skills"
		}
	}
	return map[areaAction]string{workflowsAction: "Workflows", skillsAction: "Skills", settingsAction: "Settings", setupAction: "Set up"}[action]
}

func (m model) homeLines() []string {
	lines := []string{"Home", ""}
	descriptions := map[areaAction]string{workflowsAction: "Steps and examples for your task.", skillsAction: "Browse skills and review selections and content updates.", settingsAction: "Agent configuration, Markdown storage, and uninstall.", setupAction: "Choose agents and skills."}
	if len(m.saved.Providers) == 0 {
		descriptions[setupAction] = "Install and configure Agent Toolkit."
		descriptions[workflowsAction] = "Explore how skills can be chained into workflows."
		descriptions[skillsAction] = "Browse available skills and their descriptions."
	}
	for i, action := range m.homeActions() {
		lines = append(lines, row(m.cursor == i, m.homeLabel(action))+"\t"+descriptions[action])
	}
	if len(m.saved.Providers) > 0 {
		lines = append(lines, "", "Configured agents")
		for _, id := range m.saved.Providers {
			lines = append(lines, fmt.Sprintf("%s: %d skills", providerName(id), len(m.status.Observed[id])))
		}
	}
	if m.notice != "" {
		lines = append(lines, "", m.notice)
	}
	return lines
}

func (m model) breadcrumb() string {
	path := m.contentBreadcrumb()
	if m.loaded && m.help {
		path += " › Keyboard help"
	}
	return path
}

func (m model) contentBreadcrumb() string {
	path := m.pageBreadcrumb()
	if m.page == settingsMenuPage && m.applyRequest.Intent == install.Uninstall && (m.busy || len(m.dialogs) > 0 || m.conflictReview || m.errorReview) {
		path += " › Uninstall"
	}
	switch {
	case !m.loaded:
		return "Home › Loading"
	case m.errorReview:
		return path + " › Operation error"
	case m.conflictReview:
		return path + " › Installation blocked"
	case len(m.dialogs) > 0:
		return path + " › Review changes"
	}
	return path
}

func (m model) pageBreadcrumb() string {
	installation := "Home › Set up"
	if m.setupBreadcrumb != "" {
		installation = m.setupBreadcrumb
	}
	switch m.page {
	case homePage:
		return "Home"
	case managementPage:
		return "Home › Settings › Agents"
	case agentPage:
		return "Home › Settings › Agents › " + providerName(m.managedAgent)
	case workflowsPage:
		path := "Home › " + strings.TrimSpace(m.homeLabel(workflowsAction))
		if m.workflowOpen {
			path += " › " + workflows[m.workflowIndex].name
		}
		return path
	case 0:
		return installation + " › Agents"
	case 1:
		if m.catalogOnly {
			return "Home › " + m.homeLabel(skillsAction)
		}
		return installation + " › Skills"
	case settingsMenuPage:
		return "Home › Settings"
	case 2:
		if m.wizard || m.workflowSetup {
			return installation + " › Customize settings"
		}
		switch m.settingsGroup {
		case "guidance":
			return "Home › Settings › Agents › " + providerName(m.managedAgent) + " › Global settings"
		case "storage":
			return "Home › Settings › Markdown storage"
		}
		return "Home › Settings"
	case 3:
		return installation + " › Review installation"
	}
	return "Home"
}
