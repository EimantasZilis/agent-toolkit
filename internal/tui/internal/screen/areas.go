package screen

import (
	"fmt"
	"slices"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

func (m Screen) agentBlocks() []render.Block {
	title := "Agents"
	if m.Page == session.AgentPage {
		title = labels.Provider(m.ManagedAgent)
	}
	blocks := []render.Block{render.Heading(title), render.Paragraph("")}
	for i, action := range m.AgentActions() {
		label := session.AgentActionLabels[action]
		description := installationDescription(action)
		if m.Page == session.ManagementPage {
			id := session.ProviderIDs[i]
			description = "Not configured"
			if slices.Contains(m.Saved.Providers, id) {
				description = fmt.Sprintf("Configured · %d installed skills", len(m.Status.Observed[id]))
			}
		}
		blocks = append(blocks, render.MenuItem(fmt.Sprint(action), label, description, i == m.Cursor))
	}
	return blocks
}

func (m Screen) AgentLines() []string { return render.Lines(m.agentBlocks()) }

func (m Screen) overviewBlocks() []render.Block {
	blocks := m.agentBlocks()
	if m.SettingsDetails {
		blocks = append(blocks, render.Paragraph(""), render.Heading("Storage"))
		blocks = append(blocks, render.Labelled("Shared Markdown output", labels.Output(m.Saved.Output)), render.Labelled("Layout", labels.StorageLayout(m.Saved.Output)))
		blocks = append(blocks, render.Paragraph(""), render.Heading("Source"), render.Block{Kind: render.ValueBlock, Text: "Development checkout"}, render.Paragraph(m.Root), render.Paragraph(""), render.Paragraph("Refresh reads the current Development working tree, including uncommitted edits."))
	}
	for _, b := range []render.Block{render.Paragraph(m.Status.Native.Message), {Text: m.Notice, Role: m.ProjectStatus().Role}, {Text: m.Err, Role: "error"}} {
		if b.Text != "" {
			blocks = append(blocks, render.Paragraph(""), b)
		}
	}
	return blocks
}

func (m Screen) overviewLines() []string { return render.Lines(m.overviewBlocks()) }

func providerDescription(id string) string {
	if id == "codex" {
		return "Install skills and AGENTS.md guidance for Codex."
	}
	return "Install skills and CLAUDE.md guidance for Claude Code."
}

func installationDescription(action session.AgentAction) string {
	switch action {
	case session.AddAgentAction:
		return "Choose skills, then review before applying."
	case session.InstructionsAction:
		return "Configure coding guidance, documentation guidance, and concise replies across repositories."
	case session.ManageSkillsAction:
		return "Add or remove skills for this agent."
	case session.RemoveAgentAction:
		return "Remove toolkit-managed skills and guidance; keep the agent application."
	}
	return ""
}
