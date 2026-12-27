package settings_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestProviderListsAndIndependentEdits(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Draft.Providers = []string{"codex", "claude"}
	m.Draft.ByProvider = map[string]install.ProviderSettings{
		"codex":  {Requested: []string{"ticket-to-plan"}},
		"claude": {Requested: []string{"commit-message"}},
	}
	m.LoadProvider()
	m.Saved = m.DesiredSettings()
	m.Status.Observed = map[string][]string{"codex": {"ticket-to-plan", "plan-review"}, "claude": {"commit-message"}}
	m.Expanded["productivity"] = true
	m.Expanded["scoping"] = true
	lines := strings.Join(m.SelectionLines(), "\n")
	for _, label := range []string{"Codex", "Claude Code", "ticket-to-plan", "commit-message", "Installed"} {
		if !strings.Contains(lines, label) {
			t.Fatalf("provider lists missing %q: %s", label, lines)
		}
	}
	m, _ = testkit.Press(m, "p")
	for i, r := range m.SkillRows() {
		if r.Provider == "claude" && r.Name == "commit-message" {
			m.Cursor = i
			break
		}
	}
	m, _ = testkit.Press(m, "enter")
	if m.ProviderView("claude").Selected()["commit-message"] != "" {
		t.Fatal("Claude row did not change")
	}
	if m.ProviderView("codex").Selected()["plan-review"] != "required" {
		t.Fatal("Claude edit changed Codex helpers")
	}
	m.Page, m.Cursor = 2, len(m.StorageRows())+2
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if !m.ProviderView("claude").GuidanceEnabled() || m.ProviderView("codex").GuidanceEnabled() {
		t.Fatal("guidance crossed providers")
	}
	if !m.Dirty() {
		t.Fatal("provider edits were not tracked")
	}
	m.Target = session.NavigationDestination{Page: session.ConfigurePage}
	m.SetOverlayFlag(session.UnsavedOverlayKind, true)
	m, _ = testkit.Press(m, "d")
	if m.Dirty() || m.ProviderView("claude").GuidanceEnabled() {
		t.Fatal("discard did not restore both lists")
	}
}

func TestInstalledListsStaySeparateFromDraft(t *testing.T) {
	m, _ := testkit.Installation(t)
	m.Draft.Providers = []string{"codex", "claude"}
	m.Draft.ByProvider = map[string]install.ProviderSettings{
		"codex":  {Requested: []string{"ticket-to-plan"}, Concise: true, FullTemplate: true},
		"claude": {Requested: []string{"commit-message"}},
	}
	m.LoadProvider()
	m = testkit.SaveFixture(t, m)
	overview := func() string {
		snapshot := m
		snapshot.Page, snapshot.Cursor = session.ManagementPage, 0
		installation := strings.Join(snapshot.AgentLines(), "\n")
		return strings.SplitN(installation, "\nSource", 2)[0]
	}
	before := overview()
	codex, claude, ok := strings.Cut(before, "Claude Code")
	if !ok {
		t.Fatal("installed Claude summary missing", before)
	}
	for id, summary := range map[string]string{"codex": codex, "claude": claude} {
		if !strings.Contains(summary, fmt.Sprintf("%d installed skills", len(m.Status.Observed[id]))) {
			t.Fatal("installed skill count missing", before)
		}
		for _, name := range m.Status.Observed[id] {
			if strings.Contains(before, "\n  "+name+"\n") {
				t.Fatalf("overview lists installed skill %q: %s", name, before)
			}
		}
	}
	for _, label := range []string{"Guidance", "guidance", "Concise replies", "Markdown output instructions"} {
		if strings.Contains(before, label) {
			t.Fatalf("overview includes guidance section %q: %s", label, before)
		}
	}
	m.SettingsDetails = true
	m.Page = 2
	settings := strings.Join(m.SettingsLines(), "\n")
	for _, guide := range m.Status.Guidance {
		for _, path := range []string{guide.Path, guide.CodingPath, guide.DocumentationPath, guide.ConcisePath} {
			if path == "" {
				continue
			}
			if strings.Contains(before, path) || !strings.Contains(settings, path) {
				t.Fatalf("guidance path should appear only in settings: %s", path)
			}
		}
	}
	if strings.Contains(before, "Target:") || strings.Contains(before, "Follow coding standards") {
		t.Fatal("overview includes guidance details", before)
	}
	m.SettingsDetails = false
	m.Page, m.Cursor = 2, len(m.StorageRows())
	m.Cursor = len(m.StorageRows()) + 3
	m, _ = testkit.Press(m, "enter")
	if overview() != before {
		t.Fatal("draft changed installed state")
	}
	m = testkit.SaveFixture(t, m)
	if !m.Status.Guidance["claude"].FullTemplate || !m.Status.Guidance["codex"].Concise {
		t.Fatal("applied guidance not visible")
	}
}

func TestOverviewShowsOnlyObservedProviders(t *testing.T) {
	for _, tc := range []struct {
		name     string
		skills   []string
		guidance string
		visible  bool
	}{
		{name: "absent"},
		{name: "skills", skills: []string{"commit-message"}, visible: true},
		{name: "guidance", guidance: "Installed", visible: true},
		{name: "guidance conflict", guidance: "Needs save", visible: true},
		{name: "no guidance", guidance: "Not installed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := testkit.Ready(t, true)
			m.Page = session.ManagementPage
			m.Saved.Providers = []string{"codex", "claude"}
			m.Draft.Providers = []string{"codex", "claude"}
			m.Status.Observed = map[string][]string{"codex": {"commit-message"}, "claude": tc.skills}
			m.Status.Guidance = map[string]install.GuidanceStatus{"claude": {State: tc.guidance}}
			lines := strings.Join(m.ViewLines(), "\n")
			if !strings.Contains(lines, "Claude Code") {
				t.Fatal(lines)
			}
			if !strings.Contains(lines, "Configured") {
				t.Fatal("provider summary differs", lines)
			}
			if !strings.Contains(lines, "Codex") {
				t.Fatal("installed Codex hidden", lines)
			}
		})
	}
}
