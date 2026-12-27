package session

import (
	"slices"
	"strings"
	"unicode"
)

func (m *State) FocusDiscovery(provider string) {
	if m.NoticeKind == FeedbackAttention {
		m.SetNotice("", FeedbackInfo)
	}
	m.DescriptionScroll = 0
	for i, r := range m.SkillRows() {
		if r.Provider == provider {
			m.Cursor = i
			break
		}
	}
	m.Scroll, m.ManualScroll = 0, false
}

func (m *State) StartSearch() {
	id := m.Provider()
	if m.Searches == nil {
		m.Searches = map[string]string{}
	}
	m.EditingSearch, m.SearchProvider, m.OriginalSearch = true, id, m.Searches[id]
	m.FocusDiscovery(id)
}

func (m *State) AppendSearch(text string) {
	if strings.ContainsFunc(text, unicode.IsControl) {
		return
	}
	m.Searches[m.SearchProvider] += text
	m.FocusDiscovery(m.SearchProvider)
}

func (m State) SkillAgents() []string {
	if m.Wizard && m.Session.Kind == AddAgentSession {
		return []string{m.ManagedAgent}
	}
	var ids []string
	for _, id := range m.EnabledProviders() {
		if !m.WorkflowSetup || slices.Contains(m.WorkflowTargets, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

type skillPosition struct {
	cursor, scroll int
	manual         bool
}

func (m *State) SwitchSkillAgent() {
	m.DescriptionScroll = 0
	ids := m.SkillAgents()
	if len(ids) < 2 {
		return
	}
	if m.skillPositions == nil {
		m.skillPositions = map[string]skillPosition{}
	}
	m.skillPositions[m.Provider()] = skillPosition{cursor: m.Cursor, scroll: m.Scroll, manual: m.ManualScroll}
	m.FocusProvider(ids[(slices.Index(ids, m.Provider())+1)%len(ids)])
	pos := m.skillPositions[m.Provider()]
	m.Cursor, m.Scroll, m.ManualScroll = pos.cursor, pos.scroll, pos.manual
}
