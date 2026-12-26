package screen

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
)

func Check(selected bool) string {
	if selected {
		return "[x] "
	}
	return "[ ] "
}

func (m Screen) SelectionBlocks() []render.Block {
	width, _ := m.ViewportSize()
	return m.selectionBlocksWidth(width)
}

func (m Screen) selectionBlocksWidth(width int) []render.Block {
	if m.Page == session.AgentsSetupPage {
		blocks := []render.Block{render.Paragraph("Select which agents the skills should be installed for."), render.Paragraph(""), render.Block{Kind: render.FieldHeaderBlock, Label: "Agent", Text: "Description"}}
		for i, id := range session.ProviderIDs {
			blocks = append(blocks, render.Block{Kind: render.FieldBlock, Entry: render.Entry{ID: id, Label: "  " + Check(slices.Contains(m.Draft.Providers, id)) + labels.Provider(id), Description: providerDescription(id), Selected: i == m.Cursor}})
		}
		return blocks
	}
	blocks := []render.Block{}
	agents := m.SkillAgents()
	if len(agents) == 0 {
		return []render.Block{render.Paragraph("Enable an agent on Agents to configure its skills.")}
	}
	var agentLabels []string
	for _, id := range agents {
		label := labels.Provider(id)
		if id == m.Provider() {
			label = "[" + label + "]"
		}
		agentLabels = append(agentLabels, label)
	}
	if len(agents) > 1 {
		blocks = append(blocks, render.Paragraph(strings.Join(agentLabels, "   ")), render.Paragraph(""))
	}
	if m.CatalogOnly {
		blocks = append(blocks, render.Paragraph("Skill catalog · Set up an agent to install skills."), render.Paragraph(""))
	} else if m.WorkflowSetup {
		blocks = append(blocks, render.Paragraph("Install the skills below to use this workflow."), render.Paragraph("Skills cannot be removed from this view."), render.Paragraph(""))
	} else {
		blocks = append(blocks, render.Paragraph("Checked skills will be included after applying changes."), render.Paragraph(""))
	}
	if strings.TrimSpace(m.Searches[m.Provider()]) != "" {
		blocks = append(blocks, render.Paragraph("Bulk selection affects matches only."), render.Paragraph(""))
	}
	columns := m.Catalog.Columns(width, m.SkillScope, m.CatalogOnly)
	blocks = append(blocks, render.Block{Kind: render.SkillBlock, Text: columns.Header(), Role: "muted"})
	roles := m.Selected()
	rows := m.SkillRows()
	observed := m.Status.Observed[m.Provider()]
	groupsWithMissingSkills := map[string]bool{}
	for _, skill := range m.Catalog.Matching(m.SkillScope, "") {
		if !slices.Contains(observed, skill.Name) {
			groupsWithMissingSkills[skill.Category] = true
		}
	}

	for i, r := range rows {
		toggle, label, installed, reason := "", "", "", ""
		if r.Name != "" {
			toggle = strings.TrimSpace(Check(roles[r.Name] != ""))
			label = "    " + r.Name
			if slices.Contains(observed, r.Name) {
				installed = "✓"
			}
			reason = m.SkillDetails(r.Name, roles)
		} else {
			count := 0
			for _, name := range r.Members {
				if roles[name] != "" {
					count++
				}
			}
			toggle = "[ ]"
			if count == len(r.Members) {
				toggle = "[x]"
			} else if count > 0 {
				toggle = "[-]"
			}
			arrow := "▸ "
			if m.CategoryExpanded(m.Provider(), r.Category) || strings.TrimSpace(m.Searches[m.Provider()]) != "" {
				arrow = "▾ "
			}
			if !groupsWithMissingSkills[r.Category] {
				installed = "✓"
			}
			label = arrow + skills.GroupLabel(r.Category)
		}
		if m.CatalogOnly {
			toggle, installed, reason = "", "", ""
		}
		id := r.Provider + "/skill/" + r.Name
		role := "value"
		if r.Category != "" {
			id = r.Provider + "/category/" + r.Category
			role = "heading"
		}
		blocks = append(blocks, render.Block{Kind: render.SkillBlock, Text: render.MarkedLabel(i == m.Cursor, columns.Row(toggle, label, installed, reason)), Role: role, Entry: render.Entry{ID: id, Selected: i == m.Cursor}})
	}
	if len(rows) == 0 {
		blocks = append(blocks, render.Paragraph("No matching skills for this agent's filter."))
	}

	return blocks
}

func (m Screen) SelectionLines() []string { return render.Lines(m.SelectionBlocks()) }
