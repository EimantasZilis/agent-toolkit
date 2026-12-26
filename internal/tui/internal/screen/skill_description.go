package screen

import (
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/layout"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
)

func (m Screen) SkillsPreviewVisible() bool {
	return m.Loaded && m.Page == session.SkillsPage && m.Overlay == session.NoOverlay
}

func (m Screen) focusedSkillName() string {
	rows := m.SkillRows()
	if m.Cursor < 0 || m.Cursor >= len(rows) {
		return ""
	}
	return rows[m.Cursor].Name
}

func SkillGroupDescription(category string) string {
	switch category {
	case "coding":
		return "Use the same checks when writing and reviewing code in any language. Look for unclear names, duplicated rules, and unhandled failures. Language packs add local idioms."
	case "implementation":
		return "Implement and build features. Carry planned work through to working code in manageable steps, with verification and progress tracking."
	case "other":
		return "Miscellaneous skills that do not fit another group. Covers specialized tasks outside the main development workflows; each skill defines its own purpose and when to use it."
	case "productivity":
		return "Tools for everyday development tasks. Reduce routine effort and improve communication, documentation, and the presentation of work."
	case "review":
		return "Assess the quality and readiness of proposed changes. Examine plans and code for gaps, defects, and maintainability concerns, and provide actionable feedback before work proceeds."
	case "scoping":
		return "Define and plan the scope of work. Clarify goals, requirements, and constraints, then organize the work into practical steps with clear outcomes."
	case "security":
		return "Security assessment and risk reduction. Identify vulnerabilities and unsafe practices, assess their impact, and guide remediation across code and dependencies."
	}
	return "Skills grouped under " + category + "."
}

func (m Screen) focusedSkillDescription() string {
	for _, item := range m.Catalog {
		if item.Name == m.focusedSkillName() && strings.TrimSpace(item.Description) != "" {
			return item.Description
		}
	}
	return "No description available."
}

func (m Screen) skillDescriptionBody() string {
	body := strings.Join(strings.Fields(m.focusedSkillDescription()), " ")
	if reason := m.SkillDetails(m.focusedSkillName(), m.Selected()); reason != "" {
		body += "\n\nNotes: " + reason
	}
	return body
}

func (m Screen) SkillDescriptionRows(width int) []string {
	rows := m.SkillRows()
	title, body := "Description", "No matching skills."
	if m.Cursor >= 0 && m.Cursor < len(rows) {
		r := rows[m.Cursor]
		title, body = r.Name, m.skillDescriptionBody()
		if r.Category != "" {
			title, body = skills.GroupLabel(r.Category), SkillGroupDescription(r.Category)
		} else {
			for _, item := range m.Catalog {
				if item.Name == r.Name && item.Category != "" {
					title = skills.GroupLabel(item.Category) + " › " + r.Name
					break
				}
			}
		}
	}
	result := []string{}
	for _, line := range render.WrapParagraphs("Description", width) {
		result = append(result, render.SectionHeading(line, width))
	}
	_, height := m.ViewportSize()
	_, _, _, ph := skillsPaneSize(m.Layout().BodyWidth, height)
	if ph >= 4 {
		for _, line := range render.WrapParagraphs(title, width) {
			result = append(result, render.Style(line, "value"))
		}
		result = append(result, "")
	}
	for _, line := range render.WrapParagraphs(body, width) {
		result = append(result, render.Style(line, "muted"))
	}
	return result
}

func skillsPaneSize(width, height int) (listWidth, listHeight, previewWidth, previewHeight int) {
	p := layout.Allocate(width, height, layout.Skills)
	return p.ListWidth, p.ListHeight, p.PreviewWidth, p.PreviewHeight
}

func (m Screen) skillsRows(width int) []string {
	_, height := m.ViewportSize()
	lw, lh, pw, ph := skillsPaneSize(width, height)
	rendered := m.PageContent(lw)
	list := layout.Window(rendered.Rows, rendered.SelectionOffset(lh), lh)
	preview := layout.Window(m.SkillDescriptionRows(pw), m.DescriptionScroll, ph)
	if height <= 1 {
		return list
	}
	if width >= 100 {
		result := make([]string, height)
		for i := range result {
			result[i] = render.PadLine(list[i], lw) + render.Style(" │ ", "muted") + preview[i]
		}
		return result
	}
	if layout.Allocate(width, height, layout.Skills).Divider {
		list = append(list, render.Style(strings.Repeat("─", width), "muted"))
	}
	return append(list, preview...)
}

func (m *Screen) ScrollSkillDescription(key string) {
	width, height := m.ViewportSize()
	_, _, pw, ph := skillsPaneSize(width, height)
	if ph == 0 {
		return
	}
	limit := max(0, len(m.SkillDescriptionRows(pw))-ph)
	step := max(1, ph-1)
	if key == "pgup" {
		step = -step
	}
	m.DescriptionScroll = min(limit, max(0, m.DescriptionScroll+step))
}
