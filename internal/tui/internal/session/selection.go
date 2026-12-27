package session

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
)

func Add(names []string, name string) []string {
	if !slices.Contains(names, name) {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func without(names []string, name string) []string {
	return slices.DeleteFunc(names, func(n string) bool { return n == name })
}

func (m State) Selected() map[string]string {
	id := m.Provider()
	return m.Catalog.Roles(m.Draft.ProviderSettings, m.Removed, m.Status.Observed[id], m.Status.Applied[id])
}

func (m State) SkillRows() []skills.Row {
	id := m.Provider()
	return m.Catalog.Rows(id, m.SkillScope, m.Searches[id], m.Expanded)
}

func (m State) MatchingSkillNames() []string {
	return m.Catalog.Matching(m.SkillScope, m.Searches[m.Provider()]).Names()
}

func (m State) CategoryExpanded(provider, category string) bool {
	return skills.Expanded(m.Expanded, provider, category, m.SkillScope != nil)
}

func (m State) WorkflowEditableSkills(names []string) []string {
	if !m.WorkflowSetup {
		return names
	}
	var editable []string
	for _, name := range names {
		if slices.Contains(m.SkillScope, name) && !slices.Contains(m.Status.Observed[m.Provider()], name) {
			editable = append(editable, name)
		}
	}
	return editable
}

func (m *State) ToggleSkill(name string) {
	if len(m.WorkflowEditableSkills([]string{name})) == 0 {
		return
	}
	roles := m.Selected()
	if roles[name] == "automatic" {
		m.SetNotice("Disable Concise replies in Global settings before removing this skill.", FeedbackAttention)
		return
	}
	if roles[name] == "required" {
		parents := []string{}
		for _, s := range m.Catalog {
			if roles[s.Name] != "" && slices.Contains(s.Helpers, name) {
				parents = append(parents, s.Name)
			}
		}
		m.SetNotice("Required by: "+strings.Join(parents, ", ")+". Remove those skills first.", FeedbackAttention)
		return
	}
	if roles[name] != "" {
		m.Draft.Requested = without(m.Draft.Requested, name)
		m.Draft.Retained = without(m.Draft.Retained, name)
		if !m.WorkflowSetup {
			m.Removed = Add(m.Removed, name)
		}
	} else {
		m.Removed = without(m.Removed, name)
		m.Draft.Requested = Add(m.Draft.Requested, name)
	}
	m.SetNotice("Selection staged; save to apply.", FeedbackSelection)
}

func (m *State) ToggleGroup(names []string) {
	names = m.WorkflowEditableSkills(names)
	if len(names) == 0 {
		return
	}
	roles := m.Selected()
	all := len(names) > 0
	for _, name := range names {
		all = all && roles[name] != ""
	}
	if !all {
		m.SetNotice("Selection staged; save to apply.", FeedbackSelection)
		for _, name := range names {
			m.Removed = without(m.Removed, name)
			m.Draft.Requested = Add(m.Draft.Requested, name)
		}
		return
	}

	// Batch parent removal first, so a required helper cannot become an
	// explicit removal while it is still needed by a selection outside this group.
	for _, name := range names {
		m.Draft.Requested = without(m.Draft.Requested, name)
	}
	remaining := m.Selected()
	helpers := m.Catalog.Helpers()
	for _, name := range names {
		if !m.WorkflowSetup && !helpers[name] && remaining[name] == "" {
			m.Removed = Add(m.Removed, name)
		}
	}
	m.SetNotice("Selection staged; installed helpers are retained.", FeedbackSelection)
}

func (m *State) EditSelection(key string) {
	if m.Page == AgentsSetupPage {
		switch key {
		case "up", "k":
			m.Cursor = max(0, m.Cursor-1)
		case "down", "j":
			m.Cursor = min(1, m.Cursor+1)
		case "enter":
			id := ProviderIDs[m.Cursor]
			m.SetNotice("", FeedbackInfo)
			m.StoreProvider()
			if slices.Contains(m.Draft.Providers, id) {
				m.Draft.Providers = without(m.Draft.Providers, id)
			} else {
				m.Draft.Providers = Add(m.Draft.Providers, id)
			}
			m.LoadProvider()
			m.Err = ""
		}
		return
	}
	if m.Page != SkillsPage {
		return
	}
	if key == "p" {
		m.SwitchSkillAgent()
		return
	}
	if key == " " {
		key = "space"
	}
	rows := m.SkillRows()
	if len(rows) == 0 {
		return
	}
	m.Cursor = min(m.Cursor, len(rows)-1)
	switch key {
	case "up", "k":
		m.Cursor = max(0, m.Cursor-1)
	case "down", "j":
		m.Cursor = min(len(rows)-1, m.Cursor+1)
	case "left", "right":
		if rows[m.Cursor].Category != "" {
			m.Expanded[rows[m.Cursor].Provider+"/"+rows[m.Cursor].Category] = key == "right"
		}
	case "enter", "space":
		r := rows[m.Cursor]
		m.FocusProvider(r.Provider)
		if key == "enter" && r.Category != "" {
			key := r.Provider + "/" + r.Category
			m.Expanded[key] = !m.CategoryExpanded(r.Provider, r.Category)
		} else if r.Name != "" {
			m.ToggleSkill(r.Name)
		} else {
			m.ToggleGroup(r.Members)
		}
	case "a":
		m.ToggleGroup(m.MatchingSkillNames())

	}
	m.DescriptionScroll = 0
	updated := m.SkillRows()
	if len(updated) == 0 {
		m.Cursor = 0
		return
	}
	m.Cursor = min(m.Cursor, len(updated)-1)
	m.FocusProvider(updated[m.Cursor].Provider)
}

func (m State) SkillChanges() (added, removed int) {
	roles := m.Selected()
	for name := range roles {
		if !slices.Contains(m.Status.Observed[m.Provider()], name) {
			added++
		}
	}
	for _, name := range m.Status.Observed[m.Provider()] {
		if roles[name] == "" {
			removed++
		}
	}
	return
}

func (m State) SkillDetails(name string, roles map[string]string) string {
	if m.WorkflowSetup {
		return ""
	}
	return m.Catalog.Details(name, roles, m.Status.Observed[m.Provider()])
}

func (m State) SkillStatus() string {
	added, removed := m.SkillChanges()
	return fmt.Sprintf("%s: %d installed · %d to install · %d to remove", labels.Provider(m.Provider()), len(m.Status.Observed[m.Provider()]), added, removed)
}
