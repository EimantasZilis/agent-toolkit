package tui

import (
	"slices"
	"strings"
	"unicode"
)

func (m model) matchesSkill(provider, name string) bool {
	query := strings.ToLower(strings.TrimSpace(m.searches[provider]))
	for _, item := range m.catalog.Skills {
		if item.Name == name {
			return strings.Contains(strings.ToLower(item.Name+" "+item.Description), query)
		}
	}
	return false
}

func (m *model) focusDiscovery(provider string) {
	if m.noticeKind == feedbackAttention {
		m.setNotice("", feedbackInfo)
	}
	m.descriptionScroll = 0
	for i, r := range m.skillRows() {
		if r.provider == provider {
			m.cursor = i
			break
		}
	}
	m.scroll, m.manualScroll = 0, false
}

func (m *model) startSearch() {
	id := m.provider()
	if m.searches == nil {
		m.searches = map[string]string{}
	}
	m.editingSearch, m.searchProvider, m.originalSearch = true, id, m.searches[id]
	m.focusDiscovery(id)
}

func (m *model) appendSearch(text string) {
	if strings.ContainsFunc(text, unicode.IsControl) {
		return
	}
	m.searches[m.searchProvider] += text
	m.focusDiscovery(m.searchProvider)
}

func (m model) searchKey(key string) model {
	switch key {
	case "enter":
		m.editingSearch = false
	case "esc", "ctrl+c":
		m.searches[m.searchProvider] = m.originalSearch
		m.editingSearch = false
	case "backspace":
		text := []rune(m.searches[m.searchProvider])
		if len(text) > 0 {
			m.searches[m.searchProvider] = string(text[:len(text)-1])
		}
	default:
		if key == "space" {
			key = " "
		}
		if len([]rune(key)) == 1 {
			m.appendSearch(key)
		}
	}
	m.focusDiscovery(m.searchProvider)
	return m
}

func (m model) skillAgents() []string {
	if m.wizard && m.session.kind == addAgentSession {
		return []string{m.managedAgent}
	}
	var ids []string
	for _, id := range m.enabledProviders() {
		if !m.workflowSetup || slices.Contains(m.workflowTargets, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m *model) switchSkillAgent() {
	m.descriptionScroll = 0
	ids := m.skillAgents()
	if len(ids) < 2 {
		return
	}
	if m.skillPositions == nil {
		m.skillPositions = map[string][3]int{}
	}
	m.skillPositions[m.provider()] = [3]int{m.cursor, m.scroll, 0}
	if m.manualScroll {
		pos := m.skillPositions[m.provider()]
		pos[2] = 1
		m.skillPositions[m.provider()] = pos
	}
	m.focusProvider(ids[(slices.Index(ids, m.provider())+1)%len(ids)])
	pos := m.skillPositions[m.provider()]
	m.cursor, m.scroll, m.manualScroll = pos[0], pos[1], pos[2] != 0
}
