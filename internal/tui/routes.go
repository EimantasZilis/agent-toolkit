package tui

import "strings"

type route int

const (
	agentsSetupPage = iota
	skillsPage
	settingsPage
	setupReviewPage
	workflowsPage
)
const (
	configurePage    = -1
	managementPage   = -3
	homePage         = -4
	settingsMenuPage = -5
	agentPage        = -8
)

var pageNames = map[route]string{agentsSetupPage: "Agents", skillsPage: "Skills", settingsPage: "Global settings", setupReviewPage: "Review setup", workflowsPage: "Workflows"}

type navigationDestination struct {
	page       route
	back, quit bool
}

type navigationFrame struct {
	page                                             route
	label, entryAction                               string
	cursor, scroll                                   int
	manualScroll                                     bool
	workflowOpen                                     bool
	workflowIndex, workflowStepIndex, workflowScroll int
	settingsGroup, managedAgent                      string
}

type navigationState struct {
	page        route
	parents     []navigationFrame
	entryAction string
	target      navigationDestination
}

func (m model) routeLabel() string {
	switch m.page {
	case homePage:
		return "Home"
	case settingsMenuPage:
		return "Settings"
	case managementPage:
		return "Agents"
	case agentPage:
		return providerName(m.managedAgent)
	case workflowsPage:
		if m.workflowOpen {
			return workflows[m.workflowIndex].name
		}
		return m.homeLabel(workflowsAction)
	case settingsPage:
		if m.wizard || m.workflowSetup {
			return "Customize settings"
		}
		if m.settingsGroup == "storage" {
			return "Markdown storage"
		}
		if m.settingsGroup == "guidance" {
			return "Global settings"
		}
		return "Settings"
	case setupReviewPage:
		return "Review installation"
	case skillsPage:
		if m.catalogOnly {
			return m.homeLabel(skillsAction)
		}
		return "Skills"
	case agentsSetupPage:
		return "Agents"
	default:
		return "Settings"
	}
}

// defaultParents supports direct entry to a route. Once a page is opened,
// captured frames, rather than a fixed hierarchy, own its return route.
func (m model) defaultParents() []navigationFrame {
	home := navigationFrame{page: homePage, label: "Home"}
	settings := navigationFrame{page: settingsMenuPage, label: "Settings"}
	agents := navigationFrame{page: managementPage, label: "Agents"}
	agent := navigationFrame{page: agentPage, label: providerName(m.managedAgent), managedAgent: m.managedAgent}
	switch m.page {
	case homePage:
		return nil
	case settingsMenuPage, workflowsPage:
		if m.page == workflowsPage && m.workflowOpen {
			return []navigationFrame{home, {page: workflowsPage, label: m.homeLabel(workflowsAction), workflowIndex: m.workflowIndex, cursor: m.workflowIndex}}
		}
		return []navigationFrame{home}
	case managementPage:
		return []navigationFrame{home, settings}
	case agentPage:
		return []navigationFrame{home, settings, agents}
	case settingsPage:
		if !m.wizard && !m.workflowSetup {
			if m.settingsGroup == "" {
				return []navigationFrame{home}
			}
			if m.settingsGroup == "guidance" {
				return []navigationFrame{home, settings, agents, agent}
			}
			return []navigationFrame{home, settings}
		}
	case skillsPage:
		if m.catalogOnly {
			return []navigationFrame{home}
		}
	}
	return []navigationFrame{home}
}

func (m model) navigationParents() []navigationFrame {
	if m.parents != nil {
		return m.parents
	}
	return m.defaultParents()
}
func (m model) capturePage() navigationFrame {
	return navigationFrame{page: m.page, label: m.routeLabel(), entryAction: m.effectiveEntryAction(), cursor: m.cursor, scroll: m.scroll, manualScroll: m.manualScroll, workflowOpen: m.workflowOpen, workflowIndex: m.workflowIndex, workflowStepIndex: m.workflowStepIndex, workflowScroll: m.workflowScroll, settingsGroup: m.settingsGroup, managedAgent: m.managedAgent}
}
func (m *model) openPage(page route, action string) {
	parents := append([]navigationFrame{}, m.navigationParents()...)
	m.parents = append(parents, m.capturePage())
	m.entryAction = action
	m.replacePage(page, 0)
}
func (m *model) replacePage(page route, cursor int) {
	m.page, m.cursor = page, cursor
	m.scroll, m.manualScroll = 0, false
}
func (m *model) resetNavigation(page route) {
	m.parents, m.entryAction = nil, ""
	m.replacePage(page, 0)
}
func (m *model) returnPage() {
	parents := m.navigationParents()
	if len(parents) == 0 {
		m.resetNavigation(homePage)
		return
	}
	frame := parents[len(parents)-1]
	m.parents = append([]navigationFrame{}, parents[:len(parents)-1]...)
	m.page, m.entryAction = frame.page, frame.entryAction
	m.cursor, m.scroll, m.manualScroll = frame.cursor, frame.scroll, frame.manualScroll
	m.workflowOpen, m.workflowIndex, m.workflowStepIndex, m.workflowScroll = frame.workflowOpen, frame.workflowIndex, frame.workflowStepIndex, frame.workflowScroll
	m.settingsGroup, m.managedAgent = frame.settingsGroup, frame.managedAgent
}
func (m *model) goToPage(page route) {
	if m.page == page {
		return
	}
	parents := m.navigationParents()
	for i := len(parents) - 1; i >= 0; i-- {
		if parents[i].page == page {
			for m.page != page {
				m.returnPage()
			}
			return
		}
	}
	m.openPage(page, "")
}
func (m model) pageBreadcrumb() string {
	var labels []string
	for _, frame := range m.navigationParents() {
		if frame.entryAction != "" {
			labels = append(labels, frame.entryAction)
		}
		labels = append(labels, frame.label)
	}
	if action := m.effectiveEntryAction(); action != "" {
		labels = append(labels, action)
	}
	labels = append(labels, m.routeLabel())
	return strings.Join(labels, " › ")
}

func (m model) effectiveEntryAction() string {
	if m.entryAction != "" || m.parents != nil {
		return m.entryAction
	}
	if m.page == agentsSetupPage || m.page == setupReviewPage || m.page == skillsPage && !m.catalogOnly || m.page == settingsPage && (m.wizard || m.workflowSetup) {
		return "Set up"
	}
	return ""
}

func (m *model) openSettings(group string) {
	m.openPage(settingsPage, "")
	m.settingsGroup = group
}

// Restored selections may outlive menu entries after applying configuration.
func (m *model) clampCursor() {
	count := 0
	switch m.page {
	case homePage:
		count = len(m.homeActions())
	case managementPage, agentPage:
		count = len(m.agentActions())
	case settingsMenuPage:
		count = 3
	case agentsSetupPage:
		count = len(providerIDs)
		if m.workflowSetup {
			count = len(m.installedProviders())
		}
	case skillsPage:
		count = len(m.skillRows())
	case settingsPage:
		count = len(m.globalSettingsRows())
	case workflowsPage:
		count = len(workflows)
	default:
		return
	}
	m.cursor = max(0, min(m.cursor, count-1))
}
