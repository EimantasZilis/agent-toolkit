package tui

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

// reviewItem is a presentation projection. Applying always uses the sealed plan.
type reviewItem struct {
	group, name, provider string
	destination           string
	details               []string
	changes               []install.ContentChange
}

func (m model) reviewVisible() bool {
	return m.loaded && len(m.dialogs) > 0 && !m.help && !m.errorReview && !m.conflictReview
}

func (m model) reviewItems() []reviewItem {
	var items []reviewItem
	before, after := m.saved, m.preview.Desired
	for _, op := range m.preview.Operations {
		if op.Action == "keep" || op.Action == "conflict" || strings.Contains(op.Action, "guidance") {
			continue
		}
		group := "Change"
		switch op.Action {
		case "install":
			group = "Install"
		case "remove":
			group = "Remove"
		}
		item := reviewItem{group: group, name: op.Name, provider: op.Provider, destination: op.Path}
		if op.Action == "convert" {
			item.details = append(item.details, "Convert linked installation to owned copies.")
		}
		for _, selection := range m.preview.Plan.SelectionByProvider[op.Provider] {
			if selection.Name == op.Name && selection.Role != "requested" {
				item.details = append(item.details, "Selection: "+selection.Role)
			}
		}
		item.changes = m.itemChanges(op.Provider, op.Name)
		items = append(items, item)
	}
	providers := slices.Clone(before.Providers)
	for _, id := range after.Providers {
		if !slices.Contains(providers, id) {
			providers = append(providers, id)
		}
	}
	slices.Sort(providers)
	for _, id := range providers {
		oldEnabled, newEnabled := slices.Contains(before.Providers, id), slices.Contains(after.Providers, id)
		if oldEnabled != newEnabled {
			group, description := "Install", "Add agent to saved configuration."
			if !newEnabled {
				group, description = "Remove", "Remove agent from saved configuration and forget its preferences."
			}
			items = append(items, reviewItem{group: group, name: "Agent configuration", provider: id, details: []string{description}})
		}
		a, b := before.ForProvider(id), after.ForProvider(id)
		var details []string
		for _, field := range []struct {
			name      string
			old, next bool
		}{
			{"Coding guidance", oldEnabled && a.FullTemplate, newEnabled && b.FullTemplate},
			{"Documentation guidance", oldEnabled && a.DocumentationEnabled(), newEnabled && b.DocumentationEnabled()},
			{"Concise replies", oldEnabled && a.Concise, newEnabled && b.Concise},
		} {
			if field.old != field.next {
				details = append(details, field.name+": "+enabledLabel(field.old)+" → "+enabledLabel(field.next))
			}
		}
		changes := m.itemChanges(id, "guidance")
		group := "Change"
		var destination string
		for _, op := range m.preview.Operations {
			if op.Provider != id || !strings.Contains(op.Action, "guidance") {
				continue
			}
			destination = op.Path
			switch op.Action {
			case "remove-guidance":
				group = "Remove"
				details = append(details, "Remove managed guidance file.")
			case "strip-guidance":
				group = "Remove"
				details = append(details, "Remove toolkit guidance; preserve surrounding user guidance.")
			case "write-guidance":
				if len(changes) > 0 && changes[0].Before == nil {
					group = "Install"
				}
				details = append(details, "Update toolkit guidance.")
			}
		}
		if len(details) > 0 || len(changes) > 0 {
			items = append(items, reviewItem{group: group, name: "Global settings", provider: id, destination: destination, details: details, changes: changes})
		}
		// Preference-only selection changes still need saving when content is identical.
		if oldEnabled && newEnabled {
			names := append(slices.Clone(a.Requested), a.Retained...)
			names = append(names, b.Requested...)
			names = append(names, b.Retained...)
			slices.Sort(names)
			names = slices.Compact(names)
			for _, name := range names {
				oldRole, nextRole := selectionPreference(a, name), selectionPreference(b, name)
				if oldRole == nextRole {
					continue
				}
				detail := selectionReviewDescription(nextRole)
				found := false
				for i := range items {
					if items[i].provider == id && items[i].name == name {
						found = true
						break
					}
				}
				if !found {
					items = append(items, reviewItem{group: "Change", name: name, provider: id, details: []string{detail}})
				}
			}
		}
	}
	items = append(items, m.storageReviewItems(before, after)...)
	for _, path := range m.outputPathsToCreate {
		items = append(items, reviewItem{group: "Install", name: "Markdown output directory", destination: path})
	}
	// Keep category order explicit and item order deterministic within each group.
	var grouped []reviewItem
	for _, group := range []string{"Install", "Remove", "Change"} {
		for _, item := range items {
			if item.group == group {
				grouped = append(grouped, item)
			}
		}
	}
	return grouped
}

func enabledLabel(value bool) string {
	if value {
		return "On"
	}
	return "Off"
}

func selectionPreference(s settings, name string) string {
	if slices.Contains(s.Requested, name) {
		return "Selected"
	}
	if slices.Contains(s.Retained, name) {
		return "Retained helper"
	}
	return "Not explicitly selected"
}

func selectionReviewDescription(role string) string {
	switch role {
	case "Selected":
		return "Save this skill as an explicit selection. Installed content is unchanged."
	case "Retained helper":
		return "Keep this helper installed after it is no longer required by another skill."
	default:
		return "Remove the saved selection. The skill remains installed while another skill requires it."
	}
}

func (m model) itemChanges(provider, name string) []install.ContentChange {
	var changes []install.ContentChange
	for _, change := range m.preview.Changes {
		if change.Provider == provider && change.Name == name {
			changes = append(changes, change)
		}
	}
	return changes
}

func (m model) storageReviewItems(before, after settings) []reviewItem {
	var details []string
	for _, id := range after.Providers {
		a, b := before.ForProvider(id), after.ForProvider(id)
		if a.Output == b.Output {
			continue
		}
		old := outputDescription(a.Output)
		if !slices.Contains(before.Providers, id) {
			old = "Not configured"
		}
		details = append(details, providerName(id)+": "+old+" → "+outputDescription(b.Output))
	}
	if before.SeparateByProvider != after.SeparateByProvider && len(after.Providers) > 0 {
		details = append(details, "Layout: "+storageLayout(before)+" → "+storageLayout(after))
	}
	if len(details) == 0 {
		return nil
	}
	return []reviewItem{{group: "Change", name: "Markdown storage", details: details}}
}

func (m model) reviewLines() []string {
	items := m.reviewItems()
	if len(items) == 0 {
		return []string{"No changes to apply"}
	}
	lines := []string{"Pending changes"}
	group := ""
	for _, item := range items {
		if group != item.group {
			group = item.group
			lines = append(lines, group)
		}
		lines = append(lines, item.name+" / "+providerName(item.provider))
	}
	return lines
}
