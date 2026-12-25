package tui

import (
	"strings"
	"unicode"
)

func (m model) skillsPreviewVisible() bool {
	return m.loaded && m.page == skillsPage && m.overlay == noOverlay
}

func (m model) focusedSkillName() string {
	rows := m.skillRows()
	if m.cursor < 0 || m.cursor >= len(rows) {
		return ""
	}
	return rows[m.cursor].name
}

func skillGroupDescription(category string) string {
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

func skillGroupLabel(category string) string {
	label := []rune(category)
	if len(label) > 0 {
		label[0] = unicode.ToUpper(label[0])
	}
	return string(label)
}

func (m model) focusedSkillDescription() string {
	for _, item := range m.catalog.Skills {
		if item.Name == m.focusedSkillName() && strings.TrimSpace(item.Description) != "" {
			return item.Description
		}
	}
	return "No description available."
}

func (m model) skillDescriptionBody() string {
	body := strings.Join(strings.Fields(m.focusedSkillDescription()), " ")
	if reason := m.skillDetails(m.focusedSkillName(), m.selected()); reason != "" {
		body += "\n\nNotes: " + reason
	}
	return body
}

func (m model) skillDescriptionRows(width int) []string {
	rows := m.skillRows()
	title, body := "Description", "No matching skills."
	if m.cursor >= 0 && m.cursor < len(rows) {
		r := rows[m.cursor]
		title, body = r.name, m.skillDescriptionBody()
		if r.category != "" {
			title, body = skillGroupLabel(r.category), skillGroupDescription(r.category)
		} else {
			for _, item := range m.catalog.Skills {
				if item.Name == r.name && item.Category != "" {
					title = skillGroupLabel(item.Category) + " › " + r.name
					break
				}
			}
		}
	}
	result := []string{}
	for _, line := range promptWrap("Description", width) {
		result = append(result, m.sectionHeading(line, width))
	}
	_, height := m.viewportSize()
	_, _, _, ph := skillsPaneSize(m.layout().bodyWidth, height)
	if ph >= 4 {
		for _, line := range promptWrap(title, width) {
			result = append(result, m.style(line, "value"))
		}
		result = append(result, "")
	}
	for _, line := range promptWrap(body, width) {
		result = append(result, m.style(line, "muted"))
	}
	return result
}

func skillsPaneSize(width, height int) (listWidth, listHeight, previewWidth, previewHeight int) {
	p := allocatePanes(width, height, skillsPane)
	return p.listWidth, p.listHeight, p.previewWidth, p.previewHeight
}

func (m model) skillsRows(width int) []string {
	_, height := m.viewportSize()
	lw, lh, pw, ph := skillsPaneSize(width, height)
	rendered := m.pageContent(lw)
	list := workflowWindow(rendered.rows, rendered.selectionOffset(lh), lh)
	preview := workflowWindow(m.skillDescriptionRows(pw), m.descriptionScroll, ph)
	if height <= 1 {
		return list
	}
	if width >= 100 {
		result := make([]string, height)
		for i := range result {
			result[i] = padLine(list[i], lw) + m.style(" │ ", "muted") + preview[i]
		}
		return result
	}
	if allocatePanes(width, height, skillsPane).divider {
		list = append(list, m.style(strings.Repeat("─", width), "muted"))
	}
	return append(list, preview...)
}

func (m *model) scrollSkillDescription(key string) {
	width, height := m.viewportSize()
	_, _, pw, ph := skillsPaneSize(width, height)
	if ph == 0 {
		return
	}
	limit := max(0, len(m.skillDescriptionRows(pw))-ph)
	step := max(1, ph-1)
	if key == "pgup" {
		step = -step
	}
	m.descriptionScroll = min(limit, max(0, m.descriptionScroll+step))
}
