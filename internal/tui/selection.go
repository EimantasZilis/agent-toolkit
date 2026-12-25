package tui

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

var providerIDs = []string{"codex", "claude"}

func providerName(id string) string {
	if id == "codex" {
		return "Codex"
	}
	if id == "claude" {
		return "Claude Code"
	}
	return id
}

func add(names []string, name string) []string {
	if !slices.Contains(names, name) {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func without(names []string, name string) []string {
	return slices.DeleteFunc(names, func(n string) bool { return n == name })
}

func (m model) helperNames() map[string]bool {
	helpers := map[string]bool{"concise-output": true}
	for _, s := range m.catalog.Skills {
		for _, h := range s.Helpers {
			helpers[h] = true
		}
	}
	return helpers
}

func (m model) selected() map[string]string {
	roles := map[string]string{}
	for _, name := range m.draft.Requested {
		roles[name] = "requested"
	}
	for _, name := range m.draft.Retained {
		if !slices.Contains(m.removed, name) && roles[name] == "" {
			roles[name] = "retained"
		}
	}
	helpers := m.helperNames()
	for _, inventory := range []map[string][]string{m.status.Observed, m.status.Applied} {
		for _, names := range [][]string{inventory[m.provider()]} {
			for _, name := range names {
				if helpers[name] && !slices.Contains(m.removed, name) && roles[name] == "" {
					roles[name] = "retained"
				}
			}
		}
	}
	if m.draft.Concise {
		roles["concise-output"] = "automatic"
	}

	// Resolve transitively, retaining a required role even when a helper was
	// also explicitly requested. A parent must be removed before its helper.
	for changed := true; changed; {
		changed = false
		for _, s := range m.catalog.Skills {
			if roles[s.Name] == "" {
				continue
			}
			for _, h := range s.Helpers {
				if roles[h] == "" {
					changed = true
				}
				if roles[h] != "automatic" {
					roles[h] = "required"
				}
			}
		}
	}
	return roles
}

func (m model) workflowEditableSkills(names []string) []string {
	if !m.workflowSetup {
		return names
	}
	var editable []string
	for _, name := range names {
		if slices.Contains(m.skillScope, name) && !slices.Contains(m.status.Observed[m.provider()], name) {
			editable = append(editable, name)
		}
	}
	return editable
}

func (m *model) toggleSkill(name string) {
	if len(m.workflowEditableSkills([]string{name})) == 0 {
		return
	}
	roles := m.selected()
	if roles[name] == "automatic" {
		m.setNotice("Disable Concise replies in Global settings before removing this skill.", feedbackAttention)
		return
	}
	if roles[name] == "required" {
		parents := []string{}
		for _, s := range m.catalog.Skills {
			if roles[s.Name] != "" && slices.Contains(s.Helpers, name) {
				parents = append(parents, s.Name)
			}
		}
		m.setNotice("Required by: "+strings.Join(parents, ", ")+". Remove those skills first.", feedbackAttention)
		return
	}
	if roles[name] != "" {
		m.draft.Requested = without(m.draft.Requested, name)
		m.draft.Retained = without(m.draft.Retained, name)
		if !m.workflowSetup {
			m.removed = add(m.removed, name)
		}
	} else {
		m.removed = without(m.removed, name)
		m.draft.Requested = add(m.draft.Requested, name)
	}
	m.setNotice("Selection staged; save to apply.", feedbackSelection)
}

func (m *model) toggleGroup(names []string) {
	names = m.workflowEditableSkills(names)
	if len(names) == 0 {
		return
	}
	roles := m.selected()
	all := len(names) > 0
	for _, name := range names {
		all = all && roles[name] != ""
	}
	if !all {
		m.setNotice("Selection staged; save to apply.", feedbackSelection)
		for _, name := range names {
			m.removed = without(m.removed, name)
			m.draft.Requested = add(m.draft.Requested, name)
		}
		return
	}

	// Batch parent removal first, so a required helper cannot become an
	// explicit removal while it is still needed by a selection outside this group.
	for _, name := range names {
		m.draft.Requested = without(m.draft.Requested, name)
	}
	remaining := m.selected()
	helpers := m.helperNames()
	for _, name := range names {
		if !m.workflowSetup && !helpers[name] && remaining[name] == "" {
			m.removed = add(m.removed, name)
		}
	}
	m.setNotice("Selection staged; installed helpers are retained.", feedbackSelection)
}

type skillRow struct {
	category, name string
	provider       string
	members        []string
}

func (m model) skillRows() []skillRow {
	var rows []skillRow
	for _, r := range m.providerSkillRows(m.provider()) {
		r.provider = m.provider()
		rows = append(rows, r)
	}
	return rows
}

func (m model) matchingMembers(names []string) []string {
	var matches []string
	for _, name := range names {
		if m.matchesSkill(m.provider(), name) {
			matches = append(matches, name)
		}
	}
	return matches
}

func (m model) categoryExpanded(provider, category string) bool {
	expanded, ok := m.expanded[provider+"/"+category]
	if ok {
		return expanded
	}
	return m.skillScope != nil || m.expanded[category]
}

func (m model) providerSkillRows(provider string) []skillRow {
	// Scope the catalog before applying search, so hidden
	// matches remain in bulk actions without including unrelated skills.
	var skills []skill
	for _, s := range m.catalog.Skills {
		if m.skillScope == nil || slices.Contains(m.skillScope, s.Name) {
			skills = append(skills, s)
		}
	}
	categories := []string{}
	for _, s := range skills {
		if !slices.Contains(categories, s.Category) {
			categories = append(categories, s.Category)
		}
	}
	sort.Strings(categories)
	rows := []skillRow{}
	for _, category := range categories {
		members := []string{}
		for _, s := range skills {
			if s.Category == category {
				members = append(members, s.Name)
			}
		}
		visible := []string{}
		for _, name := range members {
			if m.matchesSkill(provider, name) {
				visible = append(visible, name)
			}
		}
		if len(visible) == 0 {
			continue
		}
		rows = append(rows, skillRow{category: category, members: visible})
		if m.categoryExpanded(provider, category) || m.searches[provider] != "" {
			for _, name := range visible {
				rows = append(rows, skillRow{name: name})
			}
		}
	}
	return rows
}

func (m *model) editSelection(key string) {
	if m.page == agentsSetupPage {
		switch key {
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(1, m.cursor+1)
		case "enter":
			id := providerIDs[m.cursor]
			m.setNotice("", feedbackInfo)
			m.storeProvider()
			if slices.Contains(m.draft.Providers, id) {
				m.draft.Providers = without(m.draft.Providers, id)
			} else {
				m.draft.Providers = add(m.draft.Providers, id)
			}
			m.loadProvider()
			m.err = ""
		}
		return
	}
	if m.page != skillsPage {
		return
	}
	if key == "p" {
		m.switchSkillAgent()
		return
	}
	if key == " " {
		key = "space"
	}
	rows := m.skillRows()
	if len(rows) == 0 {
		return
	}
	m.cursor = min(m.cursor, len(rows)-1)
	switch key {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(len(rows)-1, m.cursor+1)
	case "left", "right":
		if rows[m.cursor].category != "" {
			m.expanded[rows[m.cursor].provider+"/"+rows[m.cursor].category] = key == "right"
		}
	case "enter", "space":
		r := rows[m.cursor]
		m.focusProvider(r.provider)
		if key == "enter" && r.category != "" {
			key := r.provider + "/" + r.category
			m.expanded[key] = !m.categoryExpanded(r.provider, r.category)
		} else if r.name != "" {
			m.toggleSkill(r.name)
		} else {
			m.toggleGroup(r.members)
		}
	case "a":
		m.toggleGroup(m.matchingMembers(m.scopedSkillNames()))

	}
	m.descriptionScroll = 0
	updated := m.skillRows()
	if len(updated) == 0 {
		m.cursor = 0
		return
	}
	m.cursor = min(m.cursor, len(updated)-1)
	m.focusProvider(updated[m.cursor].provider)
}

func check(selected bool) string {
	if selected {
		return "[x] "
	}
	return "[ ] "
}

func (m model) selectionBlocks() []contentBlock {
	width, _ := m.viewportSize()
	return m.selectionBlocksWidth(width)
}

func (m model) selectionBlocksWidth(width int) []contentBlock {
	if m.page == agentsSetupPage {
		blocks := []contentBlock{paragraph("Select which agents the skills should be installed for."), paragraph(""), contentBlock{kind: fieldHeaderBlock, label: "Agent", text: "Description"}}
		for i, id := range providerIDs {
			blocks = append(blocks, contentBlock{kind: fieldBlock, entry: menuEntry{id: id, label: "  " + check(slices.Contains(m.draft.Providers, id)) + providerName(id), description: providerDescription(id), selected: i == m.cursor}})
		}
		return blocks
	}
	blocks := []contentBlock{}
	agents := m.skillAgents()
	if len(agents) == 0 {
		return []contentBlock{paragraph("Enable an agent on Agents to configure its skills.")}
	}
	var labels []string
	for _, id := range agents {
		label := providerName(id)
		if id == m.provider() {
			label = "[" + label + "]"
		}
		labels = append(labels, label)
	}
	if len(agents) > 1 {
		blocks = append(blocks, paragraph(strings.Join(labels, "   ")), paragraph(""))
	}
	if m.catalogOnly {
		blocks = append(blocks, paragraph("Skill catalog · Set up an agent to install skills."), paragraph(""))
	} else if m.workflowSetup {
		blocks = append(blocks, paragraph("Install the skills below to use this workflow."), paragraph("Skills cannot be removed from this view."), paragraph(""))
	} else {
		blocks = append(blocks, paragraph("Checked skills will be included after applying changes."), paragraph(""))
	}
	if strings.TrimSpace(m.searches[m.provider()]) != "" {
		blocks = append(blocks, paragraph("Bulk selection affects matches only."), paragraph(""))
	}
	columns := newSkillColumns(width, m.skillColumnWidth())
	if m.catalogOnly {
		columns = skillColumns{skill: min(m.skillColumnWidth(), max(1, width-7))}
	}
	blocks = append(blocks, contentBlock{kind: skillBlock, text: columns.header(), role: "muted"})
	roles := m.selected()
	for i, r := range m.skillRows() {
		toggle, label, installed, reason := "", "", "", ""
		if r.name != "" {
			toggle = strings.TrimSpace(check(roles[r.name] != ""))
			label = "    " + r.name
			if slices.Contains(m.status.Observed[m.provider()], r.name) {
				installed = "✓"
			}
			reason = m.skillDetails(r.name, roles)
		} else {
			count := 0
			for _, name := range r.members {
				if roles[name] != "" {
					count++
				}
			}
			toggle = "[ ]"
			if count == len(r.members) {
				toggle = "[x]"
			} else if count > 0 {
				toggle = "[-]"
			}
			arrow := "▸ "
			if m.categoryExpanded(m.provider(), r.category) || strings.TrimSpace(m.searches[m.provider()]) != "" {
				arrow = "▾ "
			}
			label = arrow + skillGroupLabel(r.category)
		}
		if m.catalogOnly {
			toggle, installed, reason = "", "", ""
		}
		id := r.provider + "/skill/" + r.name
		role := "value"
		if r.category != "" {
			id = r.provider + "/category/" + r.category
			role = "heading"
		}
		blocks = append(blocks, contentBlock{kind: skillBlock, text: row(i == m.cursor, columns.render(toggle, "", label, installed, "", reason)), role: role, entry: menuEntry{id: id, selected: i == m.cursor}})
	}
	if len(m.skillRows()) == 0 {
		blocks = append(blocks, paragraph("No matching skills for this agent's filter."))
	}

	return blocks
}

func (m model) selectionLines() []string { return contentLines(m.selectionBlocks()) }

func (m model) scopedSkillNames() []string {
	var names []string
	for _, item := range m.catalog.Skills {
		if m.skillScope == nil || slices.Contains(m.skillScope, item.Name) {
			names = append(names, item.Name)
		}
	}
	return names
}

func (m model) skillChanges() (added, removed int) {
	roles := m.selected()
	for name := range roles {
		if !slices.Contains(m.status.Observed[m.provider()], name) {
			added++
		}
	}
	for _, name := range m.status.Observed[m.provider()] {
		if roles[name] == "" {
			removed++
		}
	}
	return
}

func (m model) skillDetails(name string, roles map[string]string) string {
	if m.workflowSetup {
		return ""
	}
	switch roles[name] {
	case "required":
		var reasons []string
		for _, parent := range m.catalog.Skills {
			if roles[parent.Name] == "" || !slices.Contains(parent.Helpers, name) {
				continue
			}
			state := "selected"
			if slices.Contains(m.status.Observed[m.provider()], parent.Name) {
				state = "installed"
			}
			reasons = append(reasons, "Required by the "+state+" "+parent.Name+" skill")
		}
		return strings.Join(reasons, "; ")
	case "retained":
		return "Previously installed; kept until explicitly removed"
	case "automatic":
		return "Included by Concise replies in Global settings"
	}
	return ""
}

// skillColumns reserves installation status before truncating labels.
type skillColumns struct{ skill, installed, details int }

// skillColumnWidth uses the whole scoped catalog so filtering and folding do
// not move the status columns.
func (m model) skillColumnWidth() int {
	width := ansi.StringWidth("Skill / category")
	for _, item := range m.catalog.Skills {
		if m.skillScope != nil && !slices.Contains(m.skillScope, item.Name) {
			continue
		}
		width = max(width, 4+ansi.StringWidth(terminalText(item.Name)), 2+ansi.StringWidth(terminalText(skillGroupLabel(item.Category))))
	}
	return width
}

func newSkillColumns(width, labelWidth int) skillColumns {
	columns := skillColumns{installed: 9}
	available := max(1, width-9-columns.installed)
	if width >= 100 {
		columns.details = max(16, available/3)
		available -= columns.details + 2
	}
	columns.skill = min(labelWidth, available)
	if columns.details > 0 {
		columns.details = max(0, width-9-columns.installed-columns.skill-2)
	}
	return columns
}

func (c skillColumns) header() string {
	return "  " + c.render("", "", "Skill / category", "Installed", "", "Notes")
}

func (c skillColumns) render(toggle, group, skill, installed, selection, details string) string {
	label := skill
	if group != "" {
		label = group
	}
	text := padLine(toggle, 3) + "  " + padLine(ansi.Truncate(terminalText(label), c.skill, "…"), c.skill)
	if c.installed > 0 {
		installed = strings.Repeat(" ", max(0, c.installed-ansi.StringWidth(installed))/2) + installed
		text += "  " + padLine(installed, c.installed)
	}
	if c.details > 0 {
		text += "  " + ansi.Truncate(terminalText(details), c.details, "…")
	}
	return strings.TrimRight(text, " ")
}

func (m model) skillStatus() string {
	added, removed := m.skillChanges()
	return fmt.Sprintf("%s: %d installed · %d to install · %d to remove", providerName(m.provider()), len(m.status.Observed[m.provider()]), added, removed)
}
