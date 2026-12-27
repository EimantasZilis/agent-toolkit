package screen

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

func (m Screen) settingsBlocks() []render.Block {
	var blocks []render.Block
	if m.Wizard || m.SettingsGroup != "guidance" {
		blocks = append(blocks, render.Heading("Markdown storage"), render.Paragraph("Skills save plans, reviews, and other Markdown files."), render.Paragraph("A shared storage policy helps agents find these files for later steps."), render.Paragraph("Changing location leaves existing artifacts in place."), render.Paragraph(""))
		for i, r := range m.StorageRows() {
			label, description := "", ""
			switch r.Kind {
			case "local":
				label = "  " + Check(!m.GlobalOutput) + "Local repo"
				description = "Keep generated files alongside the code for review and version control."
			case "external":
				label = "  " + Check(m.GlobalOutput) + "External path"
				description = "[Recommended] Keep generated files outside repositories, organized by repository, skill, and branch."
			case "path":
				label = "      Path:"
				description = m.OutputPath
			}
			blocks = append(blocks, render.Block{Kind: render.FieldBlock, Entry: render.Entry{ID: r.Kind, Label: label, Description: description, Selected: i == m.Cursor}})
		}
		blocks = append(blocks, render.Paragraph(""), render.Labelled("Configured storage path", labels.StorageLayout(m.Draft.Output)))
	}
	if m.Wizard || m.SettingsGroup != "storage" {
		if len(blocks) > 0 {
			blocks = append(blocks, render.Paragraph(""))
		}
		blocks = append(blocks, render.Heading("Global settings"), render.Paragraph("Updates global AGENTS.md for Codex and CLAUDE.md for Claude based on selected options."), render.Paragraph("Applies to this agent across all repositories."), render.Paragraph("This adds to context and token usage each session. Enable only the guidance you need."), render.Paragraph(""))
		for _, id := range m.GuidanceProviders() {
			provider := m.ProviderView(id)
			blocks = append(blocks, render.Block{Kind: render.ValueBlock, Text: labels.Provider(id), Indent: 2})
			guide := m.Status.Guidance[id]
			if m.SettingsDetails && guide.Path != "" {
				blocks = append(blocks, render.Block{Kind: render.LabelledBlock, Label: "File", Text: guide.Path, Indent: 2})
			}
			for i, r := range m.GlobalSettingsRows() {
				if r.Provider != id {
					continue
				}
				var label, target, description string
				switch r.Kind {
				case "guidance":
					target = guide.CodingPath
					label = Check(provider.Draft.FullTemplate) + "Coding guidance"
					description = "Follow coding standards and conventions when writing, editing and reviewing code."
				case "documentation":
					target = guide.DocumentationPath
					label = Check(provider.Draft.Documentation) + "Documentation guidance"
					description = "Write clear, structured documentation."
				case "concise":
					target = guide.ConcisePath
					label = Check(provider.Draft.Concise) + "Concise replies"
					description = "Use concise-output for concise responses."
				}
				blocks = append(blocks, render.Block{Kind: render.FieldBlock, Entry: render.Entry{ID: id + "/" + r.Kind, Label: "  " + label, Description: description, Selected: i == m.Cursor}})
				if m.SettingsDetails && target != "" {
					blocks = append(blocks, render.Block{Kind: render.LabelledBlock, Label: "Installed target", Text: target, Indent: 6})
				}
			}
			blocks = append(blocks, render.Paragraph(""))
		}
		if len(m.EnabledProviders()) == 0 {
			blocks = append(blocks, render.Paragraph("Add an agent in Settings to configure global settings."))
		}
	}
	return blocks
}

func (m Screen) SettingsLines() []string { return render.Lines(m.settingsBlocks()) }
