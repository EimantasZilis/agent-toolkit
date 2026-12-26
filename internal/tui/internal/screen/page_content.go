package screen

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

func (m Screen) ViewLines() []string {
	if m.Overlay == session.ErrorOverlay {
		return []string{"Operation error", "", m.Err, "", m.Notice}
	}
	if m.Overlay == session.ConflictOverlay {
		lines := []string{"Installation blocked. Nothing applied.", ""}
		return append(lines, m.Err)
	}
	if m.Overlay == session.ReviewOverlay {
		return m.ReviewItems().Lines()
	}
	lines := []string{}
	if !m.Loaded {
		lines = append(lines, "Loading backend…", m.Err)
	} else {
		if m.Page == session.SettingsMenuPage {
			return render.Lines(m.settingsMenuBlocks())
		}
		if m.Page == session.HomePage {
			return m.HomeLines()
		}
		if m.Page == session.ManagementPage || m.Page == session.AgentPage {
			return m.overviewLines()
		} else if m.Page == session.ConfigurePage {
			for i, page := range []session.Route{session.AgentsSetupPage, session.SkillsPage, session.SettingsPage} {
				name := session.PageNames[page]
				lines = append(lines, render.MarkedLabel(i == m.Cursor, name))
			}
		} else {
			title := session.PageNames[m.Page]
			if m.Page == session.SettingsPage && !m.Wizard && m.SettingsGroup == "storage" {
				title = "Markdown storage"
			}
			lines = append(lines, title, "")
			lines = append(lines, m.PageLines()...)
		}
		for _, message := range []string{m.Status.Native.Message, m.Err} {
			if message != "" {
				lines = append(lines, "", message)
			}
		}
	}
	return lines
}

func guidanceStatus(enabled bool) string {
	if enabled {
		return "Enabled"
	}
	return "Disabled"
}

func (m Screen) PageLines() []string {
	if m.WorkflowSetup && m.Page == session.AgentsSetupPage {
		return render.Lines(m.workflowAgentBlocks())
	}

	if m.Page == session.WorkflowsPage {
		return m.workflowLines()
	}
	if m.Page == session.AgentsSetupPage || m.Page == session.SkillsPage {
		return m.SelectionLines()
	}
	if m.Page == session.SetupReviewPage {
		return m.ProviderSummary(m.DesiredSettings())

	}
	return m.SettingsLines()
}
