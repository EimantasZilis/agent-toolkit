// Package review builds and displays pending installation changes.
package review

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
)

// Items is the ordered collection of pending changes.
type Items []item

// item is a presentation projection. Applying always uses the sealed plan.
type item struct {
	Group          string
	name, provider string
	destination    string
	details        []string
	changes        []install.ContentChange
}

// Build groups the proposed changes in display order.
func Build(before install.Settings, preview install.Preview, outputPaths []string) Items {
	items := operationItems(preview)
	after := preview.Desired
	providers := slices.Concat(before.Providers, after.Providers)
	for _, op := range preview.Operations {
		providers = append(providers, op.Provider)
	}
	slices.Sort(providers)
	providers = slices.Compact(providers)
	for _, id := range providers {
		oldEnabled, newEnabled := slices.Contains(before.Providers, id), slices.Contains(after.Providers, id)
		if oldEnabled != newEnabled {
			group, description := "Install", "Add agent to saved configuration."
			if !newEnabled {
				group, description = "Remove", "Remove agent from saved configuration and forget its preferences."
			}
			items = append(items, item{Group: group, name: "Agent configuration", provider: id, details: []string{description}})
		}
		items = appendGuidance(items, before, preview, id)
		// Preference-only selection changes still need saving when content is identical.
		if oldEnabled && newEnabled {
			items = appendPreferences(items, id, before.ForProvider(id), after.ForProvider(id))
		}
	}
	items = append(items, storageReviewItems(before, after)...)
	for _, path := range outputPaths {
		items = append(items, item{Group: "Install", name: "Markdown output directory", destination: path})
	}
	// Keep category order explicit and item order deterministic within each group.
	var grouped []item
	for _, group := range []string{"Install", "Remove", "Change"} {
		for _, item := range items {
			if item.Group == group {
				grouped = append(grouped, item)
			}
		}
	}
	return grouped
}

func operationItems(preview install.Preview) Items {
	var items []item
	for _, op := range preview.Operations {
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
		entry := item{Group: group, name: op.Name, provider: op.Provider, destination: op.Path}
		for _, selection := range preview.SelectionByProvider[op.Provider] {
			if selection.Name == op.Name && selection.Role != "requested" {
				entry.details = append(entry.details, "Selection: "+selection.Role)
			}
		}
		entry.changes = itemChanges(preview.Changes, op.Provider, op.Name)
		items = append(items, entry)
	}
	return items
}

func itemChanges(all []install.ContentChange, provider, name string) []install.ContentChange {
	var changes []install.ContentChange
	for _, change := range all {
		if change.Provider == provider && change.Name == name {
			changes = append(changes, change)
		}
	}
	return changes
}

func storageReviewItems(before, after install.Settings) []item {
	if len(after.Providers) == 0 || before.Output == after.Output {
		return nil
	}
	detail := labels.Output(before.Output) + " → " + labels.Output(after.Output)
	return []item{{Group: "Change", name: "Markdown storage", details: []string{detail}}}
}

// Lines returns a plain-text summary of the grouped changes.
func (items Items) Lines() []string {
	if len(items) == 0 {
		return []string{"No changes to apply"}
	}
	lines := []string{"Pending changes"}
	group := ""
	for _, item := range items {
		if group != item.Group {
			group = item.Group
			lines = append(lines, group)
		}
		lines = append(lines, item.name+" / "+labels.Provider(item.provider))
	}
	return lines
}
