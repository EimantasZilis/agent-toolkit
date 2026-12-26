package session

import (
	"fmt"
	"slices"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
)

var ProviderIDs = []string{"codex", "claude"}

func (m State) Provider() string {
	if slices.Contains(m.Draft.Providers, m.ActiveProvider) {
		return m.ActiveProvider
	}
	if len(m.Draft.Providers) > 0 {
		return m.Draft.Providers[0]
	}
	return "codex"
}

// StoreProvider saves the current provider before focus moves to another.
func (m *State) StoreProvider() {
	id := m.Provider()
	if m.Draft.ByProvider == nil {
		m.Draft.ByProvider = map[string]install.ProviderSettings{}
	}
	p := m.Draft.ProviderSettings
	p.Requested, p.Retained = slices.Clone(p.Requested), slices.Clone(p.Retained)
	m.Draft.ByProvider[id] = p
	if m.RemovedProviders == nil {
		m.RemovedProviders = map[string][]string{}
	}
	m.RemovedProviders[id] = slices.Clone(m.Removed)
}

func (m *State) LoadProvider() {
	m.ActiveProvider = m.Provider()
	m.Draft.ProviderSettings = m.Draft.ForProvider(m.ActiveProvider)
	m.Removed = slices.Clone(m.RemovedProviders[m.Provider()])
}

// focusProvider follows the provider of the visible row being edited.
func (m *State) FocusProvider(id string) {
	if id == m.Provider() {
		return
	}
	m.StoreProvider()
	m.ActiveProvider = id
	m.LoadProvider()
}

// providerView projects a provider's draft without changing the current edit.
func (m State) ProviderView(id string) State {
	if id == m.Provider() {
		return m
	}
	m.ActiveProvider = id
	m.Draft.ProviderSettings = m.Draft.ForProvider(id)
	m.Removed = m.RemovedProviders[id]
	return m
}

func (m State) EnabledProviders() []string {
	var ids []string
	for _, id := range ProviderIDs {
		if slices.Contains(m.Draft.Providers, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m State) ProviderSummary(s install.Settings) []string {
	lines := []string{"Markdown output: " + labels.Output(s.Output), "Layout: " + labels.StorageLayout(s.Output)}
	for _, id := range s.Providers {
		p := s.ForProvider(id)
		lines = append(lines, fmt.Sprintf("%s: %d requested skills · coding guidance %t · documentation %t · concise replies %t", labels.Provider(id), len(p.Requested), p.FullTemplate, p.Documentation, p.Concise))
	}
	return lines
}

// installedProviders uses observed content rather than saved or draft selections.
func (m State) InstalledProviders() []string {
	var ids []string
	for _, id := range ProviderIDs {
		state := m.Status.Guidance[id].State
		if len(m.Status.Observed[id]) > 0 || state == "Installed" || state == "Needs save" {
			ids = append(ids, id)
		}
	}
	return ids
}
