package navigation_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestFreshStartupOpensHome(t *testing.T) {
	for _, installed := range []bool{false, true} {
		m := app.New(&testkit.FakeBackend{}, t.TempDir())
		next, _ := m.Update(app.Loaded{Status: install.Status{Installed: installed}, Catalog: testkit.SelectionCatalog()})
		m = next.(app.Model)
		if m.Page != session.HomePage || m.Wizard || m.Dirty() || m.Cursor != 0 {
			t.Fatal("startup did not open clean Home with Set up selected")
		}
		for _, size := range [][2]int{{40, 12}, {80, 24}, {120, 40}} {
			m.Width, m.Height = size[0], size[1]
			for cursor := range 3 {
				m.Cursor = cursor
				content := m.View().Content
				if len(strings.Split(content, "\n")) > m.Height {
					t.Fatal("height exceeded")
				}
				for _, line := range strings.Split(content, "\n") {
					if ansi.StringWidth(line) > m.Width {
						t.Fatal("width exceeded")
					}
				}
			}
		}
	}
}

func TestSettingsSessionMustBeResolvedBeforeLeaving(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.ResetNavigation(session.HomePage)
	m, _ = m.OpenArea(2)
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if m.Page != 2 || m.SettingsGroup != "storage" {
		t.Fatal("storage page not opened")
	}
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "esc")
	if m.Page != session.SettingsMenuPage || !m.Dirty() {
		t.Fatal("settings page lost draft")
	}
	m, _ = testkit.Press(m, "esc")
	if m.Overlay != session.UnsavedOverlayKind {
		t.Fatal("leaving settings skipped draft resolution")
	}
	m, _ = testkit.Press(m, "enter")
	if m.Overlay != session.UnsavedOverlayKind || !m.Dirty() || m.Page != session.SettingsMenuPage {
		t.Fatal("Enter must leave the prompt open")
	}
	m, _ = testkit.Press(m, "esc")
	if m.Overlay == session.UnsavedOverlayKind || !m.Dirty() || m.Page != session.SettingsMenuPage {
		t.Fatal("Esc must go back while preserving the draft")
	}
	m, _ = testkit.Press(m, "esc")
	m, _ = testkit.Press(m, "d")
	if m.Page != session.HomePage || m.Dirty() || len(b.Calls) != 0 {
		t.Fatal("discard crossed session boundary")
	}
}

func TestAgentsLiveUnderSettings(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	if !slices.Equal(m.HomeActions(), []session.AreaAction{session.WorkflowsAction, session.SkillsAction, session.SettingsAction}) {
		t.Fatal("configured Home must offer Workflows, Skills, and Settings")
	}
	m.Page, m.Cursor = session.HomePage, 2
	for _, step := range []struct {
		keys []string
		want string
	}{
		{[]string{"enter"}, "Home › Settings"},
		{[]string{"enter"}, "Home › Settings › Agents"},
		{[]string{"enter"}, "Home › Settings › Agents › Codex"},
		{[]string{"esc"}, "Home › Settings › Agents"},
		{[]string{"esc"}, "Home › Settings"},
		{[]string{"esc"}, "Home"},
	} {
		for _, key := range step.keys {
			m, _ = testkit.Press(m, key)
		}
		testkit.AssertBreadcrumb(t, m, step.want)
	}
}

func TestOpeningAgentsResolvesPendingSettings(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m, _ = m.OpenArea(2)
	for _, key := range []string{"down", "enter", "down", "enter", "esc", "up", "enter"} {
		m, _ = testkit.Press(m, key)
	}
	if m.Overlay != session.UnsavedOverlayKind || !m.Dirty() || m.Page != session.SettingsMenuPage {
		t.Fatal("opening Agents must resolve pending guidance changes")
	}
	m, _ = testkit.Press(m, "d")
	if m.Page != session.ManagementPage || m.Dirty() || len(b.Calls) != 0 {
		t.Fatal("discard must open Agents without applying settings")
	}
}

func TestInstallationDoesNotEditSavedGuidance(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Saved.ByProvider["codex"] = install.ProviderSettings{Concise: true, FullTemplate: true}
	m.Saved.Output = "/saved/output"
	m.BeginInstallation()
	m.Draft.Requested = append(m.Draft.Requested, "commit-message")
	if !m.Draft.Concise || !m.Draft.FullTemplate || m.Draft.Output != "/saved/output" {
		t.Fatal("installation reset saved settings")
	}
}

func TestWorkflowHandoffDiscardReturnsToWorkflow(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "space")
	m, _ = testkit.Press(m, "esc")
	if m.Overlay != session.UnsavedOverlayKind {
		t.Fatal("workflow handoff discarded changes without a choice")
	}
	m, _ = testkit.Press(m, "d")
	if m.Page != session.WorkflowsPage || !m.WorkflowOpen || m.WorkflowSetup || m.Dirty() {
		t.Fatal("discard did not restore workflow and saved state")
	}
}

func TestWorkflowTargetsPreserveOtherAgents(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.Saved.Providers = []string{"codex", "claude"}
	m.Saved.ByProvider = map[string]install.ProviderSettings{
		"codex":  {Requested: []string{"commit-message"}},
		"claude": {Requested: []string{"concise-output"}, FullTemplate: true},
	}
	m.Draft = session.NewDraft(m.Saved)
	m.LoadProvider()
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter") // Open Codex without changing Claude.
	if !slices.Equal(m.Draft.Providers, []string{"codex", "claude"}) ||
		!slices.Equal(m.Draft.ForProvider("claude").Requested, []string{"concise-output"}) ||
		!m.Draft.ForProvider("claude").FullTemplate {
		t.Fatal("workflow target selection modified the other agent")
	}
}

func TestMenuDescriptionsRemainMutedWhenWrapped(t *testing.T) {
	for _, page := range []int{session.HomePage, session.SettingsMenuPage, session.ManagementPage, session.AgentPage} {
		for _, width := range []int{20, 40, 80, 120} {
			m, _ := testkit.Ready(t, false)
			m.Page, m.Cursor, m.ManagedAgent = session.Route(page), 0, "codex"
			rendered := strings.Join(m.BodyRows(width), "\n")
			for _, block := range m.PageBlocks() {
				description := block.Entry.Description
				if block.Kind != render.MenuBlock {
					continue
				}
				// At narrow widths descriptions remain separate from label focus.
				if width < 54 {
					for _, expected := range render.TextRows(description, width, 4, "muted") {
						if !strings.Contains(rendered, expected) {
							t.Fatalf("page %d width %d: description lost muted style: %q", page, width, expected)
						}
					}
				}
				if block.Entry.Selected && !strings.Contains(ansi.Strip(rendered), "> ") {
					t.Fatalf("page %d width %d lost selected label", page, width)
				}
			}
		}
	}
}
