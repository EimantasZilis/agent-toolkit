package tui

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

type journeyBackend struct {
	fakeBackend
	conflict bool
}

func (b *journeyBackend) Preview(ctx context.Context, r install.Request) (install.Preview, error) {
	p, err := b.fakeBackend.Preview(ctx, r)
	if b.conflict {
		p.Conflicts = []install.Operation{{Provider: "codex", Name: "fixture", Path: "/tmp/fixture", Reason: "Ownership conflict", Recovery: "Restore the owned file"}}
	}
	return p, err
}
func (b *journeyBackend) Apply(_ context.Context, p install.Preview, _ install.Confirmations) (install.Status, error) {
	return install.Status{Installed: true, Desired: clone(p.Desired)}, b.record("apply")
}
func journeyModel(t *testing.T) (model, *journeyBackend) {
	t.Helper()
	m, _ := readyModel(t, false)
	b := &journeyBackend{}
	m.backend = b
	m.catalog = selectionCatalog()
	m.saved.SharedStorage = true
	m.resetDraft()
	m.resetNavigation(homePage)
	return m, b
}
func journeyKeys(m model, keys ...string) model {
	for _, key := range keys {
		m, _ = press(m, key)
	}
	return m
}
func journeySave(t *testing.T, m model) model {
	t.Helper()
	m, cmd := press(m, "s")
	if cmd == nil || m.operation != previewingOperation {
		t.Fatalf("preview not started: page=%d error=%q operation=%d providers=%v", m.page, m.err, m.operation, m.draft.Providers)
	}
	m, _ = complete(m, cmd)
	if m.overlay != reviewOverlay || m.operation != idleOperation {
		t.Fatal("preview did not open exclusive review")
	}
	m, cmd = press(m, "y")
	if cmd == nil || m.operation != applyingOperation || m.overlay != noOverlay {
		t.Fatal("apply did not replace review")
	}
	m, _ = complete(m, cmd)
	return m
}

func TestNavigationHomeSkillsHelpRestoresViewportAndParentSelection(t *testing.T) {
	m, b := journeyModel(t)
	m = journeyKeys(m, "down", "enter")
	assertBreadcrumb(t, m, "Home › Skills")
	m = searchStatusSkill(m, "commit-message")
	before := m.capturePage()
	m.scroll, m.manualScroll = 3, true
	m = journeyKeys(m, "?", "pgdown", "esc")
	if m.overlay != noOverlay || m.cursor != before.cursor || m.scroll != 3 || !m.manualScroll {
		t.Fatal("help lost underlying viewport")
	}
	m = journeyKeys(m, "esc")
	if m.page != homePage || m.cursor != 1 || len(b.calls) != 0 {
		t.Fatal("Back lost Home selection or performed I/O")
	}
}

func TestNavigationAgentSkillsReviewCancelAndGuidanceSave(t *testing.T) {
	m, b := journeyModel(t)
	m = journeyKeys(m, "down", "down", "enter", "enter", "enter", "down", "enter")
	path := "Home › Settings › Agents › Codex › Manage skills › Skills"
	assertBreadcrumb(t, m, path)
	m = searchStatusSkill(m, "commit-message")
	m = journeyKeys(m, "enter")
	roles := m.selected()
	cursor := m.cursor
	m, cmd := press(m, "s")
	m, _ = complete(m, cmd)
	assertBreadcrumb(t, m, path+" › Review changes")
	m = journeyKeys(m, "esc")
	if m.overlay != noOverlay || m.cursor != cursor || !reflect.DeepEqual(m.selected(), roles) || !slices.Equal(b.calls, []string{"preview"}) {
		t.Fatal("review cancel lost selection or draft")
	}
	m = journeyKeys(m, "esc", "esc") // cancel departure
	if m.page != skillsPage || !m.dirty() {
		t.Fatal("departure cancel lost draft")
	}
	m = journeyKeys(m, "esc", "d")
	if m.page != agentPage || m.cursor != 1 || m.dirty() {
		t.Fatal("discard lost agent return selection")
	}
	m = journeyKeys(m, "up", "enter", "enter")
	assertBreadcrumb(t, m, "Home › Settings › Agents › Codex › Global settings")
	m = journeySave(t, m)
	if m.page != agentPage || m.cursor != 0 || m.dirty() || !m.saved.ForProvider("codex").FullTemplate {
		t.Fatal("guidance save lost agent context")
	}
}

func TestNavigationWorkflowReturnAcrossCancelDiscardAndApply(t *testing.T) {
	for _, outcome := range []string{"cancel", "discard", "apply"} {
		t.Run(outcome, func(t *testing.T) {
			m, _ := workflowModel(t)
			b := &journeyBackend{}
			m.backend = b
			m.saved.SharedStorage = true
			m.resetDraft()
			// Enter through Home, rather than reconstructing a guide hierarchy.
			m.resetNavigation(homePage)
			m = journeyKeys(m, "enter")
			for m.cursor < m.workflowIndex {
				m = journeyKeys(m, "down")
			}
			m = journeyKeys(m, "enter", "down", "pgdown")
			index, step, scroll := m.workflowIndex, m.workflowStepIndex, m.workflowScroll
			path := m.pageBreadcrumb()
			depth := len(m.parents)
			m = journeyKeys(m, "enter")
			if m.page != skillsPage {
				t.Fatal("workflow setup did not open Skills")
			}
			if len(m.parents) != depth+1 {
				t.Fatal("setup did not capture one return frame")
			}
			m = journeyKeys(m, "tab", "shift+tab")
			if len(m.parents) != depth+1 {
				t.Fatal("setup tabs grew history")
			}
			m = searchStatusSkill(m, "ticket-to-plan")
			m = journeyKeys(m, "enter")
			if outcome == "apply" {
				m = journeySave(t, m)
			} else {
				var cmd tea.Cmd
				m, cmd = press(m, "s")
				m, _ = complete(m, cmd)
				m = journeyKeys(m, "esc")
				if !m.dirty() {
					t.Fatal("review cancel lost workflow draft")
				}
				if outcome == "cancel" {
					m = journeyKeys(m, "esc", "esc")
					if !m.dirty() || m.page != skillsPage {
						t.Fatal("departure cancellation lost workflow draft")
					}
				}
				m = journeyKeys(m, "esc", "d")
			}
			if m.page != workflowsPage || !m.workflowOpen || m.workflowIndex != index || m.workflowStepIndex != step || m.workflowScroll != scroll || m.dirty() {
				t.Fatal("workflow return context lost")
			}
			assertBreadcrumb(t, m, path)
			if outcome != "apply" && !strings.Contains(m.View().Content, "Changes discarded. Nothing applied.") {
				t.Fatal("discard retained stale draft-preserved feedback")
			}
			m = journeyKeys(m, "esc")
			if m.workflowOpen || m.cursor != index {
				t.Fatal("guide did not return to selected workflow")
			}
		})
	}
}

func TestNavigationSetupTabsAndAddingAgent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m, b := freshModel(t)
	m.backend = &journeyBackend{}
	m = journeyKeys(m, "enter")
	depth := len(m.parents)
	m = journeyKeys(m, "enter", "tab", "tab", "tab")
	if len(m.parents) != depth {
		t.Fatal("wizard tabs accumulated ancestors")
	}
	m = journeyKeys(m, "tab")
	m = searchStatusSkill(m, "commit-message")
	m = journeyKeys(m, "enter")
	m = journeySave(t, m)
	if m.page != homePage || m.wizard || m.dirty() {
		t.Fatal("first installation did not return Home")
	}
	if len(b.calls) != 0 {
		t.Fatal("replaced startup backend unexpectedly called")
	}
	m = journeyKeys(m, "down", "down", "enter", "enter", "down", "enter", "enter")
	assertBreadcrumb(t, m, "Home › Settings › Agents › Claude Code › Add agent › Skills")
	m = searchStatusSkill(m, "commit-message")
	m = journeyKeys(m, "enter", "tab", "shift+tab")
	m = journeySave(t, m)
	if m.page != agentPage || m.managedAgent != "claude" || !slices.Equal(m.saved.Providers, []string{"codex", "claude"}) {
		t.Fatal("add-agent save lost origin or existing provider")
	}
}

func TestNavigationErrorsAndConflictsRestoreOrigin(t *testing.T) {
	for _, origin := range []string{"skills", "guidance"} {
		for _, conflict := range []bool{false, true} {
			t.Run(origin+"/"+map[bool]string{true: "conflict", false: "error"}[conflict], func(t *testing.T) {
				m, b := journeyModel(t)
				if origin == "skills" {
					m = journeyKeys(m, "down", "enter")
					m = searchStatusSkill(m, "commit-message")
					m = journeyKeys(m, "enter")
				} else {
					m = journeyKeys(m, "down", "down", "enter", "enter", "enter", "enter", "enter")
				}
				path, cursor := m.pageBreadcrumb(), m.cursor
				m.scroll, m.manualScroll = 2, true
				if conflict {
					b.conflict = true
				} else {
					b.fail = "preview"
				}
				m, cmd := press(m, "s")
				if cmd == nil {
					t.Fatal("no preview")
				}
				m, _ = complete(m, cmd)
				if !conflict {
					m = journeyKeys(m, "e")
				}
				want := errorOverlay
				if conflict {
					want = conflictOverlay
				}
				if m.overlay != want || len(m.dialogs) != 0 {
					t.Fatal("contradictory overlay")
				}
				m = journeyKeys(m, "pgdown", "enter")
				if m.overlay != noOverlay || m.cursor != cursor || m.scroll != 2 || !m.manualScroll || !m.dirty() {
					t.Fatal("diagnostic dismissal lost viewport or draft")
				}
				assertBreadcrumb(t, m, path)
				if !slices.Equal(b.calls, []string{"preview"}) {
					t.Fatal("diagnostics performed mutation")
				}
			})
		}
	}
}

func TestNavigationQuitWaitsForPreviewAndApply(t *testing.T) {
	for _, operation := range []operationKind{previewingOperation, applyingOperation} {
		m, _ := journeyModel(t)
		m.operation = operation
		m, cmd := press(m, "q")
		if cmd != nil || !m.quitAfter || m.operation != operation {
			t.Fatal("quit interrupted operation")
		}
		m, cmd = complete(m, func() tea.Msg { return resultMsg{action: "apply"} })
		if cmd == nil {
			t.Fatal("completed operation did not quit")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("not a quit command")
		}
	}
}

func TestNavigationOverlayReplacementKeepsSingleUnderlyingViewport(t *testing.T) {
	m, _ := journeyModel(t)
	m = journeyKeys(m, "down", "enter")
	path := m.pageBreadcrumb()
	m.cursor, m.scroll, m.manualScroll = 1, 4, true
	m.showOverlay(helpOverlay)
	m.scroll = 9
	m.showOverlay(errorOverlay)
	if m.overlay != errorOverlay || strings.Contains(m.breadcrumb(), "Keyboard help") {
		t.Fatal("overlays stacked")
	}
	m.closeOverlay()
	if m.cursor != 1 || m.scroll != 4 || !m.manualScroll || m.pageBreadcrumb() != path {
		t.Fatal("replacement lost base viewport")
	}
}

func TestNavigationStorageRedirectPreservesGuidanceParent(t *testing.T) {
	m, _ := journeyModel(t)
	m = journeyKeys(m, "down", "down", "enter", "enter", "enter", "enter", "enter")
	path := m.pageBreadcrumb()
	if !strings.HasSuffix(path, "Global settings") {
		t.Fatal("fixture did not open guidance")
	}
	// A shared settings view must capture the old subgroup before replacing it.
	m.openSettings("storage")
	assertBreadcrumb(t, m, path+" › Markdown storage")
	m = journeyKeys(m, "esc")
	if m.settingsGroup != "guidance" || !m.dirty() || m.overlay != noOverlay {
		t.Fatal("storage return lost guidance session")
	}
	assertBreadcrumb(t, m, path)
}

func TestNavigationRemovedAgentCannotRetainUnavailableAction(t *testing.T) {
	m, _ := journeyModel(t)
	m.saved.Providers = []string{"codex", "claude"}
	m.resetDraft()
	m = journeyKeys(m, "down", "down", "enter", "enter", "enter", "down", "down")
	m, cmd := press(m, "enter")
	if cmd == nil {
		t.Fatal("removal preview missing")
	}
	m, _ = complete(m, cmd)
	if !strings.Contains(m.breadcrumb(), "Remove toolkit from this agent") {
		t.Fatal("removal action lost from review route")
	}
	m, cmd = press(m, "y")
	m, _ = complete(m, cmd)
	if m.page != agentPage || m.cursor != 0 || len(m.agentActions()) != 1 {
		t.Fatal("removal retained unavailable action")
	}
	m = journeyKeys(m, "enter")
	if !m.wizard || m.page != skillsPage {
		t.Fatal("remaining Add agent action was not usable")
	}
}
