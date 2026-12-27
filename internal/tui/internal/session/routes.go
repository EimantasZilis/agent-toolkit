package session

import (
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
)

type Route int

const (
	AgentsSetupPage = iota
	SkillsPage
	SettingsPage
	SetupReviewPage
	WorkflowsPage
)

const (
	ConfigurePage    = -1
	ManagementPage   = -3
	HomePage         = -4
	SettingsMenuPage = -5
	AgentPage        = -8
)

var PageNames = map[Route]string{AgentsSetupPage: "Agents", SkillsPage: "Skills", SettingsPage: "Global settings", SetupReviewPage: "Review setup", WorkflowsPage: "Workflows"}

type NavigationDestination struct {
	Page       Route
	Back, Quit bool
}

type NavigationFrame struct {
	Page                                             Route
	Label, entryAction                               string
	Cursor, scroll                                   int
	manualScroll                                     bool
	workflowOpen                                     bool
	workflowIndex, workflowStepIndex, workflowScroll int
	settingsGroup, managedAgent                      string
}

type NavigationState struct {
	Page        Route
	Parents     []NavigationFrame
	entryAction string
	Target      NavigationDestination
}

func (m State) RouteLabel() string {
	switch m.Page {
	case HomePage:
		return "Home"
	case SettingsMenuPage:
		return "Settings"
	case ManagementPage:
		return "Agents"
	case AgentPage:
		return labels.Provider(m.ManagedAgent)
	case WorkflowsPage:
		if m.WorkflowOpen {
			return m.Guides[m.WorkflowIndex].Name
		}
		return m.HomeLabel(WorkflowsAction)
	case SettingsPage:
		if m.Wizard || m.WorkflowSetup {
			return "Customize settings"
		}
		if m.SettingsGroup == "storage" {
			return "Markdown storage"
		}
		if m.SettingsGroup == "guidance" {
			return "Global settings"
		}
		return "Settings"
	case SetupReviewPage:
		return "Review installation"
	case SkillsPage:
		if m.CatalogOnly {
			return m.HomeLabel(SkillsAction)
		}
		return "Skills"
	case AgentsSetupPage:
		return "Agents"
	default:
		return "Settings"
	}
}

// defaultParents supports direct entry to a route. Once a page is opened,
// captured frames, rather than a fixed hierarchy, own its return route.
func (m State) defaultParents() []NavigationFrame {
	home := NavigationFrame{Page: HomePage, Label: "Home"}
	settings := NavigationFrame{Page: SettingsMenuPage, Label: "Settings"}
	agents := NavigationFrame{Page: ManagementPage, Label: "Agents"}
	agent := NavigationFrame{Page: AgentPage, Label: labels.Provider(m.ManagedAgent), managedAgent: m.ManagedAgent}
	switch m.Page {
	case HomePage:
		return nil
	case SettingsMenuPage, WorkflowsPage:
		if m.Page == WorkflowsPage && m.WorkflowOpen {
			return []NavigationFrame{home, {Page: WorkflowsPage, Label: m.HomeLabel(WorkflowsAction), workflowIndex: m.WorkflowIndex, Cursor: m.WorkflowIndex}}
		}
		return []NavigationFrame{home}
	case ManagementPage:
		return []NavigationFrame{home, settings}
	case AgentPage:
		return []NavigationFrame{home, settings, agents}
	case SettingsPage:
		if !m.Wizard && !m.WorkflowSetup {
			if m.SettingsGroup == "" {
				return []NavigationFrame{home}
			}
			if m.SettingsGroup == "guidance" {
				return []NavigationFrame{home, settings, agents, agent}
			}
			return []NavigationFrame{home, settings}
		}
	case SkillsPage:
		if m.CatalogOnly {
			return []NavigationFrame{home}
		}
	}
	return []NavigationFrame{home}
}

func (m State) navigationParents() []NavigationFrame {
	if m.Parents != nil {
		return m.Parents
	}
	return m.defaultParents()
}

func (m State) CapturePage() NavigationFrame {
	return NavigationFrame{Page: m.Page, Label: m.RouteLabel(), entryAction: m.effectiveEntryAction(), Cursor: m.Cursor, scroll: m.Scroll, manualScroll: m.ManualScroll, workflowOpen: m.WorkflowOpen, workflowIndex: m.WorkflowIndex, workflowStepIndex: m.WorkflowStepIndex, workflowScroll: m.WorkflowScroll, settingsGroup: m.SettingsGroup, managedAgent: m.ManagedAgent}
}

func (m *State) OpenPage(page Route, action string) {
	parents := append([]NavigationFrame{}, m.navigationParents()...)
	m.Parents = append(parents, m.CapturePage())
	m.entryAction = action
	m.ReplacePage(page, 0)
}

func (m *State) ReplacePage(page Route, cursor int) {
	m.Page, m.Cursor = page, cursor
	m.Scroll, m.ManualScroll = 0, false
}

func (m *State) ResetNavigation(page Route) {
	m.Parents, m.entryAction = nil, ""
	m.ReplacePage(page, 0)
}

func (m *State) ReturnPage() {
	parents := m.navigationParents()
	if len(parents) == 0 {
		m.ResetNavigation(HomePage)
		return
	}
	frame := parents[len(parents)-1]
	m.Parents = append([]NavigationFrame{}, parents[:len(parents)-1]...)
	m.Page, m.entryAction = frame.Page, frame.entryAction
	m.Cursor, m.Scroll, m.ManualScroll = frame.Cursor, frame.scroll, frame.manualScroll
	m.WorkflowOpen, m.WorkflowIndex, m.WorkflowStepIndex, m.WorkflowScroll = frame.workflowOpen, frame.workflowIndex, frame.workflowStepIndex, frame.workflowScroll
	m.SettingsGroup, m.ManagedAgent = frame.settingsGroup, frame.managedAgent
}

func (m *State) GoToPage(page Route) {
	if m.Page == page {
		return
	}
	parents := m.navigationParents()
	for i := len(parents) - 1; i >= 0; i-- {
		if parents[i].Page == page {
			for m.Page != page {
				m.ReturnPage()
			}
			return
		}
	}
	m.OpenPage(page, "")
}

func (m State) PageBreadcrumb() string {
	var labels []string
	for _, frame := range m.navigationParents() {
		if frame.entryAction != "" {
			labels = append(labels, frame.entryAction)
		}
		labels = append(labels, frame.Label)
	}
	if action := m.effectiveEntryAction(); action != "" {
		labels = append(labels, action)
	}
	labels = append(labels, m.RouteLabel())
	return strings.Join(labels, " › ")
}

func (m State) effectiveEntryAction() string {
	if m.entryAction != "" || m.Parents != nil {
		return m.entryAction
	}
	if m.Page == AgentsSetupPage || m.Page == SetupReviewPage || m.Page == SkillsPage && !m.CatalogOnly || m.Page == SettingsPage && (m.Wizard || m.WorkflowSetup) {
		return "Set up"
	}
	return ""
}

func (m *State) OpenSettings(group string) {
	m.OpenPage(SettingsPage, "")
	m.SettingsGroup = group
}

// RowCount returns the number of selectable rows on the current page.
func (m State) RowCount() int {
	switch m.Page {
	case HomePage:
		return len(m.HomeActions())
	case SettingsMenuPage, ConfigurePage:
		return 3
	case ManagementPage, AgentPage:
		return len(m.AgentActions())
	case WorkflowsPage:
		return len(m.Guides)
	case AgentsSetupPage:
		if m.WorkflowSetup {
			return len(m.InstalledProviders())
		}
		return len(ProviderIDs)
	case SettingsPage:
		return len(m.GlobalSettingsRows())
	case SkillsPage:
		return len(m.SkillRows())
	}
	return 0
}

// ClampCursor keeps restored selections within the current page's rows.
func (m *State) ClampCursor() {
	m.Cursor = max(0, min(m.Cursor, m.RowCount()-1))
}
