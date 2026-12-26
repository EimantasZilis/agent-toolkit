package navigation_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestNavigationHomeSkillsHelpRestoresViewportAndParentSelection(t *testing.T) {
	m, b := testkit.Journey(t)
	m = testkit.PressKeys(m, "down", "enter")
	testkit.AssertBreadcrumb(t, m, "Home › Skills")
	m = testkit.SearchStatusSkill(m, "commit-message")
	before := m.CapturePage()
	m.Scroll, m.ManualScroll = 3, true
	m = testkit.PressKeys(m, "?", "pgdown", "esc")
	if m.Overlay != session.NoOverlay || m.Cursor != before.Cursor || m.Scroll != 3 || !m.ManualScroll {
		t.Fatal("help lost underlying viewport")
	}
	m = testkit.PressKeys(m, "esc")
	if m.Page != session.HomePage || m.Cursor != 1 || len(b.Calls) != 0 {
		t.Fatal("Back lost Home selection or performed I/O")
	}
}

func TestNavigationAgentSkillsReviewCancelAndGuidanceSave(t *testing.T) {
	m, b := testkit.Journey(t)
	m = testkit.PressKeys(m, "down", "down", "enter", "enter", "enter", "down", "enter")
	path := "Home › Settings › Agents › Codex › Manage skills › Skills"
	testkit.AssertBreadcrumb(t, m, path)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m = testkit.PressKeys(m, "enter")
	roles := m.Selected()
	cursor := m.Cursor
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	testkit.AssertBreadcrumb(t, m, path+" › Review changes")
	m = testkit.PressKeys(m, "esc")
	if m.Overlay != session.NoOverlay || m.Cursor != cursor || !reflect.DeepEqual(m.Selected(), roles) || !slices.Equal(b.Calls, []string{"preview"}) {
		t.Fatal("review cancel lost selection or draft")
	}
	m = testkit.PressKeys(m, "esc", "esc") // cancel departure
	if m.Page != session.SkillsPage || !m.Dirty() {
		t.Fatal("departure cancel lost draft")
	}
	m = testkit.PressKeys(m, "esc", "d")
	if m.Page != session.AgentPage || m.Cursor != 1 || m.Dirty() {
		t.Fatal("discard lost agent return selection")
	}
	m = testkit.PressKeys(m, "up", "enter", "enter")
	testkit.AssertBreadcrumb(t, m, "Home › Settings › Agents › Codex › Global settings")
	m = testkit.JourneySave(t, m)
	if m.Page != session.AgentPage || m.Cursor != 0 || m.Dirty() || !m.Saved.ForProvider("codex").FullTemplate {
		t.Fatal("guidance save lost agent context")
	}
}

func TestNavigationWorkflowReturnAcrossCancelDiscardAndApply(t *testing.T) {
	for _, outcome := range []string{"cancel", "discard", "apply"} {
		t.Run(outcome, func(t *testing.T) {
			m, _ := testkit.Workflow(t)
			b := &testkit.JourneyBackend{}
			m.Backend = b

			m.ResetDraft()
			// Enter through Home, rather than reconstructing a guide hierarchy.
			m.ResetNavigation(session.HomePage)
			m = testkit.PressKeys(m, "enter")
			for m.Cursor < m.WorkflowIndex {
				m = testkit.PressKeys(m, "down")
			}
			m = testkit.PressKeys(m, "enter", "down", "pgdown")
			index, step, scroll := m.WorkflowIndex, m.WorkflowStepIndex, m.WorkflowScroll
			path := m.PageBreadcrumb()
			depth := len(m.Parents)
			m = testkit.PressKeys(m, "enter")
			if m.Page != session.SkillsPage {
				t.Fatal("workflow setup did not open Skills")
			}
			if len(m.Parents) != depth+1 {
				t.Fatal("setup did not capture one return frame")
			}
			m = testkit.PressKeys(m, "tab", "shift+tab")
			if len(m.Parents) != depth+1 {
				t.Fatal("setup tabs grew history")
			}
			m = testkit.SearchStatusSkill(m, "ticket-to-plan")
			m = testkit.PressKeys(m, "enter")
			if outcome == "apply" {
				m = testkit.JourneySave(t, m)
			} else {
				var cmd tea.Cmd
				m, cmd = testkit.Press(m, "s")
				m, _ = testkit.Complete(m, cmd)
				m = testkit.PressKeys(m, "esc")
				if !m.Dirty() {
					t.Fatal("review cancel lost workflow draft")
				}
				if outcome == "cancel" {
					m = testkit.PressKeys(m, "esc", "esc")
					if !m.Dirty() || m.Page != session.SkillsPage {
						t.Fatal("departure cancellation lost workflow draft")
					}
				}
				m = testkit.PressKeys(m, "esc", "d")
			}
			if m.Page != session.WorkflowsPage || !m.WorkflowOpen || m.WorkflowIndex != index || m.WorkflowStepIndex != step || m.WorkflowScroll != scroll || m.Dirty() {
				t.Fatal("workflow return context lost")
			}
			testkit.AssertBreadcrumb(t, m, path)
			if outcome != "apply" && !strings.Contains(m.View().Content, "Changes discarded. Nothing applied.") {
				t.Fatal("discard retained stale draft-preserved feedback")
			}
			m = testkit.PressKeys(m, "esc")
			if m.WorkflowOpen || m.Cursor != index {
				t.Fatal("guide did not return to selected workflow")
			}
		})
	}
}

func TestNavigationSetupTabsAndAddingAgent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m, b := freshModel(t)
	m.Backend = &testkit.JourneyBackend{}
	m = testkit.PressKeys(m, "enter")
	depth := len(m.Parents)
	m = testkit.PressKeys(m, "enter", "tab", "tab", "tab")
	if len(m.Parents) != depth {
		t.Fatal("wizard tabs accumulated ancestors")
	}
	m = testkit.PressKeys(m, "tab")
	m = testkit.SearchStatusSkill(m, "commit-message")
	m = testkit.PressKeys(m, "enter")
	m = testkit.JourneySave(t, m)
	if m.Page != session.HomePage || m.Wizard || m.Dirty() {
		t.Fatal("first installation did not return Home")
	}
	if len(b.Calls) != 0 {
		t.Fatal("replaced startup backend unexpectedly called")
	}
	m = testkit.PressKeys(m, "down", "down", "enter", "enter", "down", "enter", "enter")
	testkit.AssertBreadcrumb(t, m, "Home › Settings › Agents › Claude Code › Add agent › Skills")
	m = testkit.SearchStatusSkill(m, "commit-message")
	m = testkit.PressKeys(m, "enter", "tab", "shift+tab")
	m = testkit.JourneySave(t, m)
	if m.Page != session.AgentPage || m.ManagedAgent != "claude" || !slices.Equal(m.Saved.Providers, []string{"codex", "claude"}) {
		t.Fatal("add-agent save lost origin or existing provider")
	}
}

func TestNavigationErrorsAndConflictsRestoreOrigin(t *testing.T) {
	for _, origin := range []string{"skills", "guidance"} {
		for _, conflict := range []bool{false, true} {
			t.Run(origin+"/"+map[bool]string{true: "conflict", false: "error"}[conflict], func(t *testing.T) {
				m, b := testkit.Journey(t)
				if origin == "skills" {
					m = testkit.PressKeys(m, "down", "enter")
					m = testkit.SearchStatusSkill(m, "commit-message")
					m = testkit.PressKeys(m, "enter")
				} else {
					m = testkit.PressKeys(m, "down", "down", "enter", "enter", "enter", "enter", "enter")
				}
				path, cursor := m.PageBreadcrumb(), m.Cursor
				m.Scroll, m.ManualScroll = 2, true
				if conflict {
					b.Conflict = true
				} else {
					b.Fail = "preview"
				}
				m, cmd := testkit.Press(m, "s")
				if cmd == nil {
					t.Fatal("no preview")
				}
				m, _ = testkit.Complete(m, cmd)
				if !conflict {
					m = testkit.PressKeys(m, "e")
				}
				want := session.ErrorOverlay
				if conflict {
					want = session.ConflictOverlay
				}
				if m.Overlay != want || len(m.Dialogs) != 0 {
					t.Fatal("contradictory overlay")
				}
				m = testkit.PressKeys(m, "pgdown", "enter")
				if m.Overlay != session.NoOverlay || m.Cursor != cursor || m.Scroll != 2 || !m.ManualScroll || !m.Dirty() {
					t.Fatal("diagnostic dismissal lost viewport or draft")
				}
				testkit.AssertBreadcrumb(t, m, path)
				if !slices.Equal(b.Calls, []string{"preview"}) {
					t.Fatal("diagnostics performed mutation")
				}
			})
		}
	}
}

func TestNavigationQuitWaitsForPreviewAndApply(t *testing.T) {
	for _, operation := range []session.OperationKind{session.PreviewingOperation, session.ApplyingOperation} {
		m, _ := testkit.Journey(t)
		m.Operation = operation
		m, cmd := testkit.Press(m, "q")
		if cmd != nil || !m.QuitAfter || m.Operation != operation {
			t.Fatal("quit interrupted operation")
		}
		m, cmd = testkit.Complete(m, func() tea.Msg { return app.Result{Action: "apply"} })
		if cmd == nil {
			t.Fatal("completed operation did not quit")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("not a quit command")
		}
	}
}

func TestNavigationOverlayReplacementKeepsSingleUnderlyingViewport(t *testing.T) {
	m, _ := testkit.Journey(t)
	m = testkit.PressKeys(m, "down", "enter")
	path := m.PageBreadcrumb()
	m.Cursor, m.Scroll, m.ManualScroll = 1, 4, true
	m.ShowOverlay(session.HelpOverlay)
	m.Scroll = 9
	m.ShowOverlay(session.ErrorOverlay)
	if m.Overlay != session.ErrorOverlay || strings.Contains(m.Breadcrumb(), "Keyboard help") {
		t.Fatal("overlays stacked")
	}
	m.CloseOverlay()
	if m.Cursor != 1 || m.Scroll != 4 || !m.ManualScroll || m.PageBreadcrumb() != path {
		t.Fatal("replacement lost base viewport")
	}
}

func TestNavigationStorageRedirectPreservesGuidanceParent(t *testing.T) {
	m, _ := testkit.Journey(t)
	m = testkit.PressKeys(m, "down", "down", "enter", "enter", "enter", "enter", "enter")
	path := m.PageBreadcrumb()
	if !strings.HasSuffix(path, "Global settings") {
		t.Fatal("fixture did not open guidance")
	}
	// A shared settings view must capture the old subgroup before replacing it.
	m.OpenSettings("storage")
	testkit.AssertBreadcrumb(t, m, path+" › Markdown storage")
	m = testkit.PressKeys(m, "esc")
	if m.SettingsGroup != "guidance" || !m.Dirty() || m.Overlay != session.NoOverlay {
		t.Fatal("storage return lost guidance session")
	}
	testkit.AssertBreadcrumb(t, m, path)
}

func TestNavigationRemovedAgentCannotRetainUnavailableAction(t *testing.T) {
	m, _ := testkit.Journey(t)
	m.Saved.Providers = []string{"codex", "claude"}
	m.ResetDraft()
	m = testkit.PressKeys(m, "down", "down", "enter", "enter", "enter", "down", "down")
	m, cmd := testkit.Press(m, "enter")
	if cmd == nil {
		t.Fatal("removal preview missing")
	}
	m, _ = testkit.Complete(m, cmd)
	if !strings.Contains(m.Breadcrumb(), "Remove toolkit from this agent") {
		t.Fatal("removal action lost from review route")
	}
	m, cmd = testkit.Press(m, "y")
	m, _ = testkit.Complete(m, cmd)
	if m.Page != session.AgentPage || m.Cursor != 0 || len(m.AgentActions()) != 1 {
		t.Fatal("removal retained unavailable action")
	}
	m = testkit.PressKeys(m, "enter")
	if !m.Wizard || m.Page != session.SkillsPage {
		t.Fatal("remaining Add agent action was not usable")
	}
}
