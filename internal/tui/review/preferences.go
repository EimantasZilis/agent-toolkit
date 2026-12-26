package review

import (
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

func appendGuidance(items Items, before install.Settings, preview install.Preview, id string) Items {
	a, b := before.ForProvider(id), preview.Desired.ForProvider(id)
	oldEnabled, newEnabled := slices.Contains(before.Providers, id), slices.Contains(preview.Desired.Providers, id)
	var details []string
	for _, field := range []struct {
		name      string
		old, next bool
	}{
		{"Coding guidance", oldEnabled && a.FullTemplate, newEnabled && b.FullTemplate},
		{"Documentation guidance", oldEnabled && a.Documentation, newEnabled && b.Documentation},
		{"Concise replies", oldEnabled && a.Concise, newEnabled && b.Concise},
	} {
		if field.old != field.next {
			details = append(details, field.name+": "+enabledLabel(field.old)+" → "+enabledLabel(field.next))
		}
	}
	changes := itemChanges(preview.Changes, id, "guidance")
	group := "Change"
	var destination string
	for _, op := range preview.Operations {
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
		return append(items, item{Group: group, name: "Global settings", provider: id, destination: destination, details: details, changes: changes})
	}
	return items
}

func appendPreferences(items Items, id string, a, b install.ProviderSettings) Items {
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
			items = append(items, item{Group: "Change", name: name, provider: id, details: []string{detail}})
		}
	}
	return items
}

func enabledLabel(value bool) string {
	if value {
		return "On"
	}
	return "Off"
}

func selectionPreference(s install.ProviderSettings, name string) string {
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
