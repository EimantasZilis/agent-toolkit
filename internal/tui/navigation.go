package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// openArea starts a focused session from the read-only home menu.
func (m model) openArea(index int) (tea.Model, tea.Cmd) {
	switch m.homeActions()[index] {
	case workflowsAction:
		m.openPage(workflowsPage, "")
		m.cursor = m.workflowIndex
	case skillsAction:
		m.openSkills(homePage)
	case setupAction:
		m.beginInstallation()
	case settingsAction:
		m.resetDraft()
		m.session = editSession{kind: settingsSession}
		m.openPage(settingsMenuPage, "")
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
	action := "Set up"
	if m.page == workflowsPage {
		action = "Set up required skills"
	}
	m.session = editSession{kind: setupSession}
	m.catalogOnly = false
	m.openPage(agentsSetupPage, action)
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
	m.replacePage(agentsSetupPage, 0)
	if len(m.enabledProviders()) == 1 {
		m.replacePage(skillsPage, 0)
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

func (m model) homeBlocks() []contentBlock {
	blocks := []contentBlock{heading("Home"), paragraph("")}
	descriptions := map[areaAction]string{workflowsAction: "Steps and examples for your task.", skillsAction: "Browse skills and review selections and content updates.", settingsAction: "Agent configuration, Markdown storage, and uninstall.", setupAction: "Choose agents and skills."}
	if len(m.saved.Providers) == 0 {
		descriptions[setupAction] = "Install and configure Agent Toolkit."
		descriptions[workflowsAction] = "Explore how skills can be chained into workflows."
		descriptions[skillsAction] = "Browse available skills and their descriptions."
	}
	for i, action := range m.homeActions() {
		blocks = append(blocks, menuItem(fmt.Sprint(action), m.homeLabel(action), descriptions[action], m.cursor == i))
	}
	if len(m.saved.Providers) > 0 {
		blocks = append(blocks, paragraph(""), heading("Configured agents"))
		for _, id := range m.saved.Providers {
			blocks = append(blocks, labelled(providerName(id), fmt.Sprintf("%d skills", len(m.status.Observed[id]))))
		}
	}
	if m.notice != "" {
		blocks = append(blocks, paragraph(""), contentBlock{text: m.notice, role: m.projectStatus().role})
	}
	return blocks
}

func (m model) homeLines() []string { return contentLines(m.homeBlocks()) }

func (m model) breadcrumb() string {
	path := m.contentBreadcrumb()
	if m.loaded && m.overlay == helpOverlay {
		path += " › Keyboard help"
	}
	return path
}

func (m model) contentBreadcrumb() string {
	path := m.pageBreadcrumb()
	if m.reviewAction != "" && (m.working() || m.overlay == reviewOverlay || m.overlay == conflictOverlay || m.overlay == errorOverlay) {
		path += " › " + m.reviewAction
	}
	switch {
	case !m.loaded:
		return "Home › Loading"
	case m.overlay == errorOverlay:
		return path + " › Operation error"
	case m.overlay == conflictOverlay:
		return path + " › Installation blocked"
	case m.overlay == reviewOverlay:
		return path + " › Review changes"
	}
	return path
}

func (m model) settingsMenuBlocks() []contentBlock {
	return []contentBlock{heading("Settings"), paragraph(""),
		menuItem("agents", "Agents", "Configure global settings and skills for each agent.", m.cursor == 0),
		menuItem("storage", "Markdown storage", "Choose where plans and reviews are saved so agents can find them later.", m.cursor == 1),
		menuItem("uninstall", "Uninstall", "Remove managed skills, guidance, and saved settings from all agents.", m.cursor == 2)}
}

func (m model) workflowAgentBlocks() []contentBlock {
	blocks := []contentBlock{heading("Agents"), paragraph(""), paragraph("Choose an installed agent"), paragraph("")}
	ids := m.installedProviders()
	if len(ids) == 0 {
		return append(blocks, paragraph("No agents installed. Open Home › Skills to set up an agent first."))
	}
	for i, id := range ids {
		blocks = append(blocks, menuItem(id, providerName(id), "Review required workflow skills.", i == m.cursor))
	}
	return blocks
}
