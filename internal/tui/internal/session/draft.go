package session

import (
	"slices"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

// Draft holds the editable provider and shared settings for the current session.
type Draft struct {
	install.Settings
	install.ProviderSettings
}

// NewDraft starts editing with the first enabled provider.
func NewDraft(settings install.Settings) Draft {
	draft := Draft{Settings: CloneSettings(settings)}
	if len(settings.Providers) > 0 {
		draft.ProviderSettings = settings.ForProvider(settings.Providers[0])
	}
	return draft
}

// Clone copies an in-progress draft, including the editable provider.
func (d Draft) Clone() Draft {
	d.Settings = CloneSettings(d.Settings)
	d.Requested = slices.Clone(d.Requested)
	d.Retained = slices.Clone(d.Retained)
	return d
}

// CloneSettings copies the provider list and preferences.
func CloneSettings(settings install.Settings) install.Settings {
	profiles := make(map[string]install.ProviderSettings, len(settings.ByProvider))
	for id := range settings.ByProvider {
		profiles[id] = settings.ForProvider(id)
	}
	settings.ByProvider = profiles
	settings.Providers = slices.Clone(settings.Providers)
	return settings
}

// DesiredSettings captures enabled providers and the current editable preferences.
func (m State) DesiredSettings() install.Settings {
	settings := m.Draft.Settings
	settings.Providers = slices.Clone(settings.Providers)
	settings.ByProvider = make(map[string]install.ProviderSettings, len(settings.Providers))
	active := m.Provider()
	for _, id := range settings.Providers {
		if id == active {
			p := m.Draft.ProviderSettings
			p.Requested, p.Retained = slices.Clone(p.Requested), slices.Clone(p.Retained)
			settings.ByProvider[id] = p
		} else {
			settings.ByProvider[id] = m.Draft.ForProvider(id)
		}
	}
	return settings
}

func (m State) Dirty() bool {
	if m.CatalogOnly {
		return false
	}
	baseline := m.OriginalSettings()
	if !SameNames(baseline.Providers, m.Draft.Providers) || baseline.Output != m.Draft.Output || m.GlobalOutput != (baseline.Output != "") {
		return true
	}
	for _, id := range m.Draft.Providers {
		removed := m.RemovedProviders[id]
		p := m.Draft.ByProvider[id]
		if id == m.Provider() {
			removed, p = m.Removed, m.Draft.ProviderSettings
		}
		for _, name := range removed {
			if slices.Contains(m.Status.Applied[id], name) || slices.Contains(m.Status.Observed[id], name) {
				return true
			}
		}
		saved := baseline.ByProvider[id]
		if !SameNames(saved.Requested, p.Requested) || !SameNames(saved.Retained, p.Retained) ||
			saved.Concise != p.Concise || saved.FullTemplate != p.FullTemplate || saved.Documentation != p.Documentation {
			return true
		}
	}
	return false
}

func (m State) OriginalSettings() install.Settings {
	if m.Wizard && m.Initial != nil {
		return *m.Initial
	}
	return m.Saved
}

func SameNames(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(slices.Compact(a), slices.Compact(b))
}

// includeUnavailableSkills lets setup explicitly forget names removed from source.
// Existing owned directories still require independent ownership verification.
func (m *State) IncludeUnavailableSkills() {
	known := map[string]bool{}
	for _, s := range m.Catalog {
		known[s.Name] = true
	}
	var names []string
	for _, id := range ProviderIDs {
		p := m.Saved.ForProvider(id)
		names = append(names, p.Requested...)
		names = append(names, p.Retained...)
	}
	for _, name := range names {
		if !known[name] {
			m.Catalog = append(m.Catalog, catalog.Skill{Name: name, Category: "unavailable"})
			known[name] = true
		}
	}
}
