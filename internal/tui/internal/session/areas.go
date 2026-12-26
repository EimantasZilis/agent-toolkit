package session

import (
	"slices"
)

type sessionKind uint8

const (
	noSession sessionKind = iota
	SkillsSession
	setupSession
	AddAgentSession
	SettingsSession
	InstructionsSession
)

type EditSession struct {
	Kind sessionKind
}

type AreaAction uint8

const (
	WorkflowsAction AreaAction = iota
	SkillsAction
	SettingsAction
	SetupAction
)

func (m State) HomeActions() []AreaAction {
	actions := []AreaAction{WorkflowsAction, SkillsAction, SettingsAction}
	if len(m.Saved.Providers) == 0 {
		actions = []AreaAction{SetupAction, SkillsAction, WorkflowsAction}
	}
	return actions
}

func (m *State) OpenSkills(origin Route) {
	m.ResetDraft()
	m.Session = EditSession{Kind: SkillsSession}
	m.Wizard, m.WorkflowSetup = false, false
	m.SkillScope = nil
	if m.Page != origin {
		m.ResetNavigation(origin)
	}
	action := ""
	if origin == AgentPage {
		action = AgentActionLabels[ManageSkillsAction]
	}
	m.OpenPage(SkillsPage, action)
	m.CatalogOnly = len(m.Saved.Providers) == 0
	if m.CatalogOnly {
		// A temporary presentation provider supplies catalog rows, never an apply request.
		m.Draft.Providers = []string{"codex"}
		m.ActiveProvider = "codex"
		m.LoadProvider()
	}
}

type AgentAction uint8

const (
	codexAction AgentAction = iota
	claudeAction
	ManageSkillsAction
	InstructionsAction
	AddAgentAction
	RemoveAgentAction
)

var AgentActionLabels = map[AgentAction]string{
	codexAction: "Codex", claudeAction: "Claude Code",
	InstructionsAction: "Global settings", ManageSkillsAction: "Manage skills", AddAgentAction: "Add agent",
	RemoveAgentAction: "Remove toolkit from this agent",
}

func (m State) AgentActions() []AgentAction {
	if m.Page == AgentPage {
		if slices.Contains(m.Saved.Providers, m.ManagedAgent) {
			return []AgentAction{InstructionsAction, ManageSkillsAction, RemoveAgentAction}
		}
		return []AgentAction{AddAgentAction}
	}

	return []AgentAction{codexAction, claudeAction}
}

func (m State) ManagementActions() []string {
	var labels []string
	for _, action := range m.AgentActions() {
		labels = append(labels, AgentActionLabels[action])
	}
	return labels
}
