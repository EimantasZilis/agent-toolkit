package tui

import "strings"

// helpLines describes the page underneath Help, including its current focus.
func (m model) helpLines() []string {
	lines := []string{"Keyboard help", ""}
	switch m.page {
	case homePage, settingsMenuPage, managementPage, agentPage:
		lines = append(lines, "Up / Down: move between rows", "Enter: open or activate")
		if m.page == managementPage {
			lines = append(lines, "v: show or hide guidance paths")
		}
	case workflowsPage:
		if m.workflowOpen {
			lines = append(lines, "Up / Down: select a guide step")
			if len(m.saved.Providers) > 0 {
				lines = append(lines, "Enter: set up required skills")
			}
		} else {
			lines = append(lines, "Up / Down: select a workflow", "Enter: open the selected workflow")
		}
	case agentsSetupPage:
		lines = append(lines, "Up / Down: move between agents")
		if m.workflowSetup {
			if len(m.installedProviders()) > 0 {
				lines = append(lines, "Enter: open required skills for the selected agent")
			}
		} else {
			lines = append(lines, "Enter / Space: select or deselect the agent", "s: save changes")
		}
	case skillsPage:
		lines = append(lines, m.skillHelpLines()...)
	case settingsPage:
		lines = append(lines, "Up / Down: move between settings")
		if m.focusedSetting("path") {
			lines = append(lines, "Enter: edit the output path")
		} else {
			lines = append(lines, "Enter / Space: select the setting")
		}
		if m.wizard || m.settingsGroup != "storage" {
			lines = append(lines, "v: show or hide guidance paths")
		}
		lines = append(lines, "s: save changes")
	case setupReviewPage:
		lines = append(lines, "s: save changes")
	}
	if m.wizard && (m.page == agentsSetupPage || m.page == skillsPage || m.page == settingsPage || m.page == setupReviewPage) {
		lines = append(lines, "Tab / Shift+Tab: next / previous installation page")
	}
	if m.workflowSetup && m.page == skillsPage && !m.skipWorkflowAgentPicker() {
		lines = append(lines, "Tab / Shift+Tab: return to agent selection")
	}
	if m.err != "" {
		lines = append(lines, "e: view the full error")
	}
	return append(lines, "? / Esc / Backspace: close help", "q: quit · unsaved changes are protected")
}

func (m model) skillHelpLines() []string {
	lines := []string{"Up / Down: move between rows", "/: search skills for the focused agent"}
	if strings.TrimSpace(m.searches[m.focusedSearchProvider()]) != "" {
		lines = append(lines, "c: clear the focused agent’s filter")
	}
	if len(m.skillAgents()) > 1 {
		lines = append(lines, "p: switch agent; each agent keeps its position")
	}
	rows := m.skillRows()
	if len(rows) > 0 {
		r := rows[min(m.cursor, len(rows)-1)]
		if r.category != "" {
			lines = append(lines, "Enter: expand or collapse the category")
		}
		if !m.catalogOnly {
			names := r.members
			if r.name != "" {
				names = []string{r.name}
			}
			if len(m.workflowEditableSkills(names)) > 0 && m.selected()[r.name] != "required" && m.selected()[r.name] != "automatic" {
				if r.category != "" {
					lines = append(lines, "Space: select or deselect matching skills in the category")
				} else {
					lines = append(lines, "Enter / Space: select or deselect the skill")
				}
			}
		}
	}
	if !m.catalogOnly {
		if len(m.workflowEditableSkills(m.matchingMembers(m.scopedSkillNames()))) > 0 {
			label := "a: select or deselect matching skills for this agent"
			if m.workflowSetup {
				label = "a: select or deselect matching missing workflow skills"
			}
			lines = append(lines, label)
		}
		lines = append(lines, "s: save changes")
	}
	paneWidth, paneHeight := m.viewportSize()
	_, _, width, height := skillsPaneSize(paneWidth, paneHeight)
	if len(m.skillDescriptionRows(width)) > height {
		lines = append(lines, "Page Up / Page Down: scroll the skill description")
	}
	return lines
}
