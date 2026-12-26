package app

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

// workflowKey handles step selection, preview scrolling, and setup.
func (m *Model) workflowKey(key string) {
	if key == "esc" || key == "backspace" {
		if m.WorkflowOpen {
			m.ReturnPage()
		}
		return
	}
	switch key {
	case "up", "k", "down", "j", "pgup", "pgdown", "ctrl+u", "ctrl+d":
		step := 1
		page := key == "pgup" || key == "pgdown" || key == "ctrl+u" || key == "ctrl+d"
		if key == "up" || key == "k" || key == "pgup" || key == "ctrl+u" {
			step = -step
		}
		if !m.WorkflowOpen {
			if page {
				_, height := m.ViewportSize()
				step *= max(1, height-1)
			}
			m.Cursor = min(len(session.Guides)-1, max(0, m.Cursor+step))
			return
		}
		width, height := m.ViewportSize()
		if !page {
			count := len(session.Guides[m.WorkflowIndex].Entries())
			index := min(count-1, max(0, m.WorkflowStepIndex+step))
			if index != m.WorkflowStepIndex {
				m.WorkflowStepIndex, m.WorkflowScroll = index, 0
			}
			return
		}
		width, height = m.WorkflowPreviewSize(width, m.WorkflowGuideHeight(width, height))
		step *= max(1, height-1)
		limit := max(0, len(m.WorkflowRender(m.WorkflowGuideBlocks(), width))-height)
		m.WorkflowScroll = min(limit, max(0, m.WorkflowScroll+step))
		return
	case "enter", "space", " ":
		if !m.WorkflowOpen {
			m.OpenPage(session.WorkflowsPage, "")
			m.WorkflowIndex = m.Parents[len(m.Parents)-1].Cursor
			m.WorkflowOpen = true
			m.WorkflowScroll = 0
			m.WorkflowStepIndex = 0
			return
		}
		if len(m.Saved.Providers) == 0 {
			return
		}
		m.BeginInstallation()
		m.WorkflowSetup = true
		m.SkillScope = m.WorkflowSkills()
		m.Wizard = false
		m.Initial = nil
		m.WorkflowTargets = nil
		m.ReplacePage(session.AgentsSetupPage, 0)
		m.SetNotice("Choose an installed agent to review required skills.", session.FeedbackInfo)
		if m.SkipWorkflowAgentPicker() {
			m.OpenWorkflowSkills(m.Saved.Providers[0])
		}
	}
}
