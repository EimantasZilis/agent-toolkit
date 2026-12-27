package review

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

func TestReviewProjectsOnlyChangedItems(t *testing.T) {
	var preview install.Preview
	saved := install.Settings{
		Providers: []string{"codex", "claude"},
		Output:    "/existing",
		ByProvider: map[string]install.ProviderSettings{
			"codex":  {FullTemplate: true},
			"claude": {FullTemplate: true},
		},
	}
	preview.Desired = saved
	preview.Operations = []install.Operation{
		{Provider: "codex", Name: "same-name", Action: "install", Path: "/codex/same-name"},
		{Provider: "claude", Name: "same-name", Action: "remove", Path: "/claude/same-name"},
		{Provider: "codex", Name: "updated", Action: "update"},
		{Provider: "claude", Name: "unchanged", Action: "keep"},
	}
	preview.SelectionByProvider = map[string][]install.Selection{"codex": {{Name: "same-name", Role: "required"}}}
	preview.Changes = []install.ContentChange{{Provider: "codex", Name: "updated", Path: "/updated/file", Lines: []string{"- old", "+ new"}}}
	items := Build(saved, preview, nil)
	if len(items) != 3 {
		t.Fatalf("unexpected items: %+v", items)
	}
	for i, group := range []string{"Install", "Remove", "Change"} {
		if items[i].Group != group {
			t.Fatalf("group %d = %s", i, items[i].Group)
		}
	}
	if items[0].provider == items[1].provider || !strings.Contains(strings.Join(items[0].details, "\n"), "required") {
		t.Fatal("agent identity or required helper lost")
	}
	if len(items[2].changes) != 1 {
		t.Fatal("update lost content diff")
	}
	text := strings.Join(Build(saved, preview, nil).Lines(), "\n")
	for _, absent := range []string{"unchanged", "Markdown storage", "Global settings", "/existing", "Skills selected"} {
		if strings.Contains(text, absent) {
			t.Fatalf("unchanged information leaked: %q", absent)
		}
	}
}

func TestReviewShowsPreferenceOnlyChanges(t *testing.T) {
	var preview install.Preview
	saved := install.Settings{
		Providers: []string{"codex"},
		Output:    "/existing",
		ByProvider: map[string]install.ProviderSettings{
			"codex": {FullTemplate: true, Documentation: true},
		},
	}
	preview.Desired = install.Settings{
		Providers: []string{"codex"},
		Output:    "/existing",
		ByProvider: map[string]install.ProviderSettings{
			"codex": {FullTemplate: true, Documentation: true},
		},
	}
	if items := Build(saved, preview, nil); len(items) != 0 {
		t.Fatalf("equivalent settings appeared: %+v", items)
	}
	p := preview.Desired.ByProvider["codex"]
	p.Requested = []string{"commit-message"}
	preview.Desired.ByProvider["codex"] = p
	items := Build(saved, preview, nil)
	if len(items) != 1 || items[0].name != "commit-message" || !strings.Contains(items[0].details[0], "explicit selection") {
		t.Fatalf("preference-only change lost: %+v", items)
	}
	p.Concise = true
	preview.Desired.ByProvider["codex"] = p
	preview.Operations = []install.Operation{{Provider: "codex", Name: "guidance", Action: "write-guidance", Path: "/AGENTS.md"}}
	items = Build(saved, preview, nil)
	guidance := 0
	for _, item := range items {
		if item.name != "Global settings" {
			continue
		}
		guidance++
		details := strings.Join(item.details, "\n")
		if !strings.Contains(details, "Concise replies: Off → On") || strings.Contains(details, "Coding guidance:") {
			t.Fatal(details)
		}
	}
	if guidance != 1 {
		t.Fatal("guidance and settings duplicated")
	}
}

func TestReviewShowsGuidanceRemovalOutsideConfiguredProviders(t *testing.T) {
	for _, action := range []string{"strip-guidance", "remove-guidance"} {
		t.Run(action, func(t *testing.T) {
			const path = "/claude/CLAUDE.md"
			preview := install.Preview{
				Desired:    install.Settings{Providers: []string{"codex"}},
				Operations: []install.Operation{{Provider: "claude", Name: "guidance", Action: action, Path: path}},
				Changes:    []install.ContentChange{{Provider: "claude", Name: "guidance", Path: path}},
			}
			items := Build(install.Settings{}, preview, nil)
			if len(items) != 2 || items[0].name != "Agent configuration" {
				t.Fatalf("expected Codex setup and Claude guidance removal: %+v", items)
			}
			removal := items[1]
			if removal.Group != "Remove" || removal.provider != "claude" || removal.destination != path || len(removal.changes) != 1 {
				t.Fatalf("incomplete guidance removal: %+v", removal)
			}
		})
	}
}
