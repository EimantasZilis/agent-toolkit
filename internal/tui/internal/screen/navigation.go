package screen

import (
	"fmt"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

func (m Screen) homeBlocks() []render.Block {
	blocks := []render.Block{render.Heading("Home"), render.Paragraph("")}
	descriptions := map[session.AreaAction]string{session.WorkflowsAction: "Steps and examples for your task.", session.SkillsAction: "Browse skills and review selections and content updates.", session.SettingsAction: "Agent configuration, Markdown storage, and uninstall.", session.SetupAction: "Choose agents and skills."}
	if len(m.Saved.Providers) == 0 {
		descriptions[session.SetupAction] = "Install and configure Agent Toolkit."
		descriptions[session.WorkflowsAction] = "Explore how skills can be chained into workflows."
		descriptions[session.SkillsAction] = "Browse available skills and their descriptions."
	}
	for i, action := range m.HomeActions() {
		blocks = append(blocks, render.MenuItem(fmt.Sprint(action), m.HomeLabel(action), descriptions[action], m.Cursor == i))
	}
	if len(m.Saved.Providers) > 0 {
		blocks = append(blocks, render.Paragraph(""), render.Heading("Configured agents"))
		for _, id := range m.Saved.Providers {
			blocks = append(blocks, render.Labelled(labels.Provider(id), fmt.Sprintf("%d skills", len(m.Status.Observed[id]))))
		}
	}
	if m.Notice != "" {
		blocks = append(blocks, render.Paragraph(""), render.Block{Text: m.Notice, Role: m.ProjectStatus().Role})
	}
	return blocks
}

func (m Screen) HomeLines() []string { return render.Lines(m.homeBlocks()) }

func (m Screen) Breadcrumb() string {
	path := m.contentBreadcrumb()
	if m.Loaded && m.Overlay == session.HelpOverlay {
		path += " › Keyboard help"
	}
	return path
}

func (m Screen) contentBreadcrumb() string {
	path := m.PageBreadcrumb()
	if m.ReviewAction != "" && (m.Working() || m.Overlay == session.ReviewOverlay || m.Overlay == session.ConflictOverlay || m.Overlay == session.ErrorOverlay) {
		path += " › " + m.ReviewAction
	}
	switch {
	case !m.Loaded:
		return "Home › Loading"
	case m.Overlay == session.ErrorOverlay:
		return path + " › Operation error"
	case m.Overlay == session.ConflictOverlay:
		return path + " › Installation blocked"
	case m.Overlay == session.ReviewOverlay:
		return path + " › Review changes"
	}
	return path
}

func (m Screen) settingsMenuBlocks() []render.Block {
	return []render.Block{render.Heading("Settings"), render.Paragraph(""),
		render.MenuItem("agents", "Agents", "Configure global settings and skills for each agent.", m.Cursor == 0),
		render.MenuItem("storage", "Markdown storage", "Choose where plans and reviews are saved so agents can find them later.", m.Cursor == 1),
		render.MenuItem("uninstall", "Uninstall", "Remove managed skills, guidance, and saved settings from all agents.", m.Cursor == 2)}
}

func (m Screen) workflowAgentBlocks() []render.Block {
	blocks := []render.Block{render.Heading("Agents"), render.Paragraph(""), render.Paragraph("Choose an installed agent"), render.Paragraph("")}
	ids := m.InstalledProviders()
	if len(ids) == 0 {
		return append(blocks, render.Paragraph("No agents installed. Open Home › Skills to set up an agent first."))
	}
	for i, id := range ids {
		blocks = append(blocks, render.MenuItem(id, labels.Provider(id), "Review required workflow skills.", i == m.Cursor))
	}
	return blocks
}
