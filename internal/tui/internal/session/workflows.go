package session

import (
	"slices"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
)

var Guides = workflow.Guides()

func (m State) WorkflowSkills() []string {
	names := workflow.Skills(Guides[m.WorkflowIndex].Steps)
	for changed := true; changed; {
		changed = false
		for _, item := range m.Catalog {
			if !slices.Contains(names, item.Name) {
				continue
			}
			for _, helper := range item.Helpers {
				if !slices.Contains(names, helper) {
					names = Add(names, helper)
					changed = true
				}
			}
		}
	}
	return names
}

func (m State) SkipWorkflowAgentPicker() bool {
	ids := m.InstalledProviders()
	return len(m.Saved.Providers) == 1 && len(ids) == 1 && ids[0] == m.Saved.Providers[0]
}

func (m *State) OpenWorkflowSkills(id string) {
	for _, name := range m.WorkflowSkills() {
		if !slices.ContainsFunc(m.Catalog, func(s catalog.Skill) bool { return s.Name == name }) {
			m.Err = "Workflow skill unavailable in this checkout: " + name
			return
		}
	}
	m.WorkflowTargets = []string{id}
	m.FocusProvider(id)
	m.Positions[AgentsSetupPage] = m.Cursor
	m.ReplacePage(SkillsPage, 0)
	m.Scroll, m.ManualScroll = 0, false
	m.SetNotice("Review required skills for "+labels.Provider(id)+".", FeedbackInfo)
}

// Only providers needing a selection change offer an install action.
func (m State) workflowActionProviders() []string {
	var ids []string
	for _, id := range m.EnabledProviders() {
		if _, complete := m.workflowAction(id); !complete {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m State) workflowAction(id string) (string, bool) {
	view := m.ProviderView(id)
	roles := view.Selected()
	installed, selected := true, true
	for _, name := range m.WorkflowSkills() {
		installed = installed && slices.Contains(m.Status.Observed[id], name)
		selected = selected && roles[name] != ""
	}
	if installed && selected {
		return "Skills already installed in " + labels.Provider(id), true
	}
	if selected {
		return "Skills already staged for " + labels.Provider(id), true
	}
	if installed {
		return "Restore for " + labels.Provider(id), false
	}
	return "Install skills in " + labels.Provider(id) + " (stage for review)", false
}
