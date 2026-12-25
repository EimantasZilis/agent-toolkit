package tui

import (
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFreshStartupOpensHome(t *testing.T) {
	for _, installed := range []bool{false, true} {
		m := newModel(&fakeBackend{}, t.TempDir())
		next, _ := m.Update(loadedMsg{installed: installed, catalog: selectionCatalog()})
		m = next.(model)
		if m.page != homePage || m.wizard || m.dirty() || m.cursor != 0 {
			t.Fatal("startup did not open clean Home with Set up selected")
		}
		for _, size := range [][2]int{{40, 12}, {80, 24}, {120, 40}} {
			m.width, m.height = size[0], size[1]
			for cursor := range 3 {
				m.cursor = cursor
				content := m.View().Content
				if len(strings.Split(content, "\n")) > m.height {
					t.Fatal("height exceeded")
				}
				for _, line := range strings.Split(content, "\n") {
					if ansi.StringWidth(line) > m.width {
						t.Fatal("width exceeded")
					}
				}
			}
		}
	}
}

func TestSettingsSessionMustBeResolvedBeforeLeaving(t *testing.T) {
	m, b := readyModel(t, false)
	m.resetNavigation(homePage)
	next, _ := m.openArea(2)
	m = next.(model)
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.page != 2 || m.settingsGroup != "storage" {
		t.Fatal("storage page not opened")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	m, _ = press(m, "esc")
	if m.page != settingsMenuPage || !m.dirty() {
		t.Fatal("settings page lost draft")
	}
	m, _ = press(m, "esc")
	if m.overlay != unsavedOverlayKind {
		t.Fatal("leaving settings skipped draft resolution")
	}
	m, _ = press(m, "enter")
	if m.overlay != unsavedOverlayKind || !m.dirty() || m.page != settingsMenuPage {
		t.Fatal("Enter must leave the prompt open")
	}
	m, _ = press(m, "esc")
	if m.overlay == unsavedOverlayKind || !m.dirty() || m.page != settingsMenuPage {
		t.Fatal("Esc must go back while preserving the draft")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "d")
	if m.page != homePage || m.dirty() || len(b.calls) != 0 {
		t.Fatal("discard crossed session boundary")
	}
}

func TestAgentsLiveUnderSettings(t *testing.T) {
	m, _ := readyModel(t, false)
	if !slices.Equal(m.homeActions(), []areaAction{workflowsAction, skillsAction, settingsAction}) {
		t.Fatal("configured Home must offer Workflows, Skills, and Settings")
	}
	m.page, m.cursor = homePage, 2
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
			m, _ = press(m, key)
		}
		assertBreadcrumb(t, m, step.want)
	}
}

func TestOpeningAgentsResolvesPendingSettings(t *testing.T) {
	m, b := readyModel(t, false)
	next, _ := m.openArea(2)
	m = next.(model)
	for _, key := range []string{"down", "enter", "down", "enter", "esc", "up", "enter"} {
		m, _ = press(m, key)
	}
	if m.overlay != unsavedOverlayKind || !m.dirty() || m.page != settingsMenuPage {
		t.Fatal("opening Agents must resolve pending guidance changes")
	}
	m, _ = press(m, "d")
	if m.page != managementPage || m.dirty() || len(b.calls) != 0 {
		t.Fatal("discard must open Agents without applying settings")
	}
}

func TestInstallationDoesNotEditSavedGuidance(t *testing.T) {
	m, _ := readyModel(t, false)
	m.saved.Concise, m.saved.FullTemplate = true, true
	m.saved.Output, m.saved.SharedStorage = "/saved/output", true
	m.beginInstallation()
	m.draft.Requested = append(m.draft.Requested, "commit-message")
	if !m.draft.Concise || !m.draft.FullTemplate || m.draft.Output != "/saved/output" {
		t.Fatal("installation reset saved settings")
	}
}

func TestWorkflowHandoffDiscardReturnsToWorkflow(t *testing.T) {
	m, _ := workflowModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	m, _ = press(m, "space")
	m, _ = press(m, "esc")
	if m.overlay != unsavedOverlayKind {
		t.Fatal("workflow handoff discarded changes without a choice")
	}
	m, _ = press(m, "d")
	if m.page != workflowsPage || !m.workflowOpen || m.workflowSetup || m.dirty() {
		t.Fatal("discard did not restore workflow and saved state")
	}
}

func TestWorkflowTargetsPreserveOtherAgents(t *testing.T) {
	m, _ := workflowModel(t)
	m.saved.Providers = []string{"codex", "claude"}
	m.saved.ByProvider = map[string]install.ProviderSettings{
		"codex":  {Requested: []string{"commit-message"}},
		"claude": {Requested: []string{"concise-output"}, FullTemplate: true},
	}
	m.draft = clone(m.saved)
	m.loadProvider()
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	m, _ = press(m, "enter") // Open Codex without changing Claude.
	if !slices.Equal(m.draft.Providers, []string{"codex", "claude"}) ||
		!slices.Equal(m.draft.ForProvider("claude").Requested, []string{"concise-output"}) ||
		!m.draft.ForProvider("claude").FullTemplate {
		t.Fatal("workflow target selection modified the other agent")
	}
}

func TestMenuDescriptionsRemainMutedWhenWrapped(t *testing.T) {
	for _, page := range []int{homePage, settingsMenuPage, managementPage, agentPage} {
		for _, width := range []int{20, 40, 80, 120} {
			m, _ := readyModel(t, false)
			m.page, m.cursor, m.managedAgent = route(page), 0, "codex"
			rendered := strings.Join(m.bodyRows(width), "\n")
			for _, block := range m.pageBlocks() {
				description := block.entry.description
				if block.kind != menuBlock {
					continue
				}
				// At narrow widths descriptions remain separate from label focus.
				if width < 54 {
					for _, expected := range m.textRows(description, width, 4, "muted") {
						if !strings.Contains(rendered, expected) {
							t.Fatalf("page %d width %d: description lost muted style: %q", page, width, expected)
						}
					}
				}
				if block.entry.selected && !strings.Contains(ansi.Strip(rendered), "> ") {
					t.Fatalf("page %d width %d lost selected label", page, width)
				}
			}
		}
	}
}
