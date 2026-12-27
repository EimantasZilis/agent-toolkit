package lifecycle_test

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestWizardStagesAndAppliesOnce(t *testing.T) {
	m, b := testkit.Ready(t, true)
	m.Draft.Concise = true
	for i := 0; i < 4; i++ {
		var cmd tea.Cmd
		m, cmd = testkit.Press(m, "tab")
		if cmd != nil || m.Overlay == session.UnsavedOverlayKind {
			t.Fatal("wizard navigation performed I/O or prompted")
		}
	}
	m, cmd := testkit.Press(m, "s")
	if !m.Working() || cmd == nil {
		t.Fatal("save did not start async preview")
	}
	if _, duplicate := testkit.Press(m, "s"); duplicate != nil {
		t.Fatal("duplicate save started")
	}
	m, _ = testkit.Complete(m, cmd)
	if len(m.Dialogs) == 0 {
		t.Fatal("missing final review")
	}
	m, cmd = testkit.Press(m, "y")
	if !m.Working() {
		t.Fatal("apply is not asynchronous")
	}
	if _, quit := testkit.Press(m, "ctrl+c"); quit != nil {
		t.Fatal("quit interrupted apply")
	}
	m, _ = testkit.Complete(m, cmd)
	if m.Wizard || m.Page != session.ManagementPage || m.Dirty() {
		t.Fatalf("setup not saved: %+v", m)
	}
	if strings.Join(b.Calls, ",") != "preview,apply" {
		t.Fatal(b.Calls)
	}
}

func TestWizardEnterSelectsAndBackspaceReturns(t *testing.T) {
	for _, page := range []int{0, 1, 2} {
		m, b := testkit.Ready(t, true)
		m.Catalog, m.Page = testkit.SelectionCatalog(), session.Route(page)
		if page == 2 {
			m.Cursor, m.OutputPath = 1, t.TempDir()
		}
		before := m.Draft.Clone()
		key := "enter"
		if page == 1 {
			key = "space"
		}
		m, cmd := testkit.Press(m, key)
		if cmd != nil || m.Page != session.Route(page) || reflect.DeepEqual(m.Draft, before) {
			t.Fatalf("page %d: Enter did not toggle the focused option in place", page)
		}
		selected := m.Draft.Clone()
		if page > 0 {
			m, cmd = testkit.Press(m, "backspace")
			if cmd != nil || m.Page != session.Route(page-1) || !reflect.DeepEqual(m.Draft, selected) {
				t.Fatalf("page %d: Backspace did not return while preserving choices", page)
			}
		}
		if len(b.Calls) != 0 {
			t.Fatal("selection or navigation performed I/O")
		}
	}
}

func TestDirtyDeparture(t *testing.T) {
	for _, key := range []string{"backspace", "esc", "q", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.ResetNavigation(session.ManagementPage)
			m.OpenPage(session.AgentsSetupPage, "Set up")
			m.Draft.Concise = true
			m, cmd := testkit.Press(m, key)
			// Ignore frame characters and wrapping when checking visible wording.
			boxWidth := min(72, m.Width)
			left := (m.Width - boxWidth) / 2
			var dialog strings.Builder
			for _, line := range strings.Split(m.View().Content, "\n") {
				dialog.WriteString(ansi.Cut(ansi.Strip(line), left, left+boxWidth))
			}
			visible := strings.ReplaceAll(dialog.String(), "│", "")
			visible = strings.Join(strings.Fields(visible), "")
			prompt := strings.Join(strings.Fields(session.UnsavedPrompt), "")
			if m.Overlay != session.UnsavedOverlayKind || cmd != nil || !strings.Contains(visible, prompt) {
				t.Fatal("missing exact unsaved prompt")
			}
			canceled, cmd := testkit.Press(m, "esc")
			if canceled.Overlay == session.UnsavedOverlayKind || !canceled.Dirty() || cmd != nil {
				t.Fatal("cancel lost draft")
			}
			m, cmd = testkit.Press(m, "d")
			if m.Dirty() {
				t.Fatal("discard did not restore saved values")
			}
			if (key == "backspace" || key == "esc") && m.Page != session.ManagementPage {
				t.Fatal("did not navigate back")
			}
			if key != "backspace" && key != "esc" && cmd == nil {
				t.Fatal("did not quit")
			}
		})
	}
}

func TestQuitWithoutGenuineChanges(t *testing.T) {
	for _, scenario := range []string{"fresh defaults", "saved settings", "equivalent lists", "restored provider", "restored skill", "navigation only"} {
		t.Run(scenario, func(t *testing.T) {
			b := &testkit.FakeBackend{}
			m := app.New(b, t.TempDir())
			loaded := app.Loaded{Catalog: testkit.SelectionCatalog()}
			if scenario != "fresh defaults" {
				loaded.Status.Installed = true
				loaded.Status.Desired = install.Settings{
					Providers: []string{"claude", "codex"},
					ByProvider: map[string]install.ProviderSettings{
						"claude": {Requested: []string{"commit-message"}},
						"codex":  {Requested: []string{"commit-message"}},
					},
				}
			}
			next, _ := m.Update(loaded)
			m = next.(app.Model)
			switch scenario {
			case "equivalent lists":
				m.Draft.Providers = []string{"codex", "claude"}
				m.Draft.Retained = []string{}
			case "restored provider":
				m.Page, m.Cursor = 0, 0
				m, _ = testkit.Press(m, "enter")
				m, _ = testkit.Press(m, "enter")
			case "restored skill":
				m.ToggleSkill("ticket-to-plan")
				m.ToggleSkill("ticket-to-plan")
			case "navigation only":
				m.Page = 1
				m, _ = testkit.Press(m, "down")
				m, _ = testkit.Press(m, "right")
			}
			m, cmd := testkit.Press(m, "q")
			if m.Overlay == session.UnsavedOverlayKind || m.Dirty() || cmd == nil || len(b.Calls) != 0 {
				t.Fatal("unchanged settings prompted or performed I/O instead of quitting")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("quit command was not returned")
			}
		})
	}
}

func TestFreshSetupPromptsOnlyAfterEditing(t *testing.T) {
	m := app.New(&testkit.FakeBackend{}, t.TempDir())
	next, _ := m.Update(app.Loaded{Catalog: testkit.SelectionCatalog()})
	m = next.(app.Model)
	m.BeginInstallation()
	m, _ = testkit.Press(m, "enter")
	m, cmd := testkit.Press(m, "q")
	if m.Overlay != session.UnsavedOverlayKind || cmd != nil {
		t.Fatal("fresh setup edit did not prompt")
	}
	m, _ = testkit.Press(m, "esc")
	m, _ = testkit.Press(m, "enter")
	m, cmd = testkit.Press(m, "q")
	if m.Overlay == session.UnsavedOverlayKind || cmd == nil {
		t.Fatal("restoring fresh defaults still prompted")
	}
}

func TestSaveBeforeDepartureAndRetry(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Draft.Concise = true
	m, _ = testkit.Press(m, "q")
	m, cmd := testkit.Press(m, "s")
	b.Fail = "preview"
	m, _ = testkit.Complete(m, cmd)
	if !m.Dirty() || !strings.Contains(m.Err, "stale_revision") || m.Working() {
		t.Fatal("preview failure lost draft")
	}
	b.Fail = ""
	m, cmd = testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	m, _ = testkit.Press(m, "enter")
	if !m.Dirty() || len(m.Dialogs) > 0 {
		t.Fatal("default No did not preserve draft")
	}
	m, cmd = testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	m, cmd = testkit.Press(m, "y")
	b.Fail = "apply"
	m, _ = testkit.Complete(m, cmd)
	if !m.Dirty() || !strings.Contains(m.Err, "recovery /tmp/backup") {
		t.Fatal("apply failure not recoverable")
	}
	b.Fail = ""
	m, _ = testkit.Press(m, "q")
	m, cmd = testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	m, cmd = testkit.Press(m, "y")
	m, cmd = testkit.Complete(m, cmd)
	if m.Dirty() || cmd == nil {
		t.Fatal("successful save did not finish pending quit")
	}
}

func TestServiceStatusIsReadOnly(t *testing.T) {
	m, root := testkit.Installation(t)
	if m.Wizard != true {
		t.Fatal("fresh status did not enter setup")
	}
	testkit.AssertFile(t, root+"/toolkit/config", false)
	m, _ = testkit.Complete(m, m.Init())
	testkit.AssertFile(t, root+"/toolkit/config", false)
}

func TestWizardQuitSaveReturnsToReview(t *testing.T) {
	m, b := testkit.Ready(t, true)
	m.Draft.Concise = true
	m, _ = testkit.Press(m, "q")
	m, cmd := testkit.Press(m, "s")
	if cmd != nil || m.Page != 3 || m.Overlay == session.UnsavedOverlayKind || !m.Dirty() || len(b.Calls) != 0 {
		t.Fatal("quitting wizard saved before final review")
	}
}

func TestRemovalConfirmationDeferredAndCanceled(t *testing.T) {
	for _, key := range []string{"enter", "n", "backspace", "esc"} {
		t.Run(key, func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			m.Draft.Concise = true
			if len(m.Dialogs) != 0 {
				t.Fatal("confirmation shown while editing")
			}

			m, cmd := testkit.Press(m, "s")
			msg := cmd().(app.Result)
			msg.Preview.Confirmation = true
			next, _ := m.Update(msg)
			m = next.(app.Model)
			if len(m.Dialogs) != 1 {
				t.Fatal("missing single review confirmation")
			}
			m, cmd = testkit.Press(m, key)
			if cmd != nil || !m.Dirty() || len(m.Dialogs) != 0 || strings.Join(b.Calls, ",") != "preview" {
				t.Fatal("declining removal changed saved state")
			}
		})
	}
}

func TestPreviewConflictPreservesDraft(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Draft.Concise = true
	m, cmd := testkit.Press(m, "s")
	msg := cmd().(app.Result)
	msg.Preview.Conflicts = []install.Operation{{Name: "user-owned"}}
	next, cmd := m.Update(msg)
	m = next.(app.Model)
	if cmd != nil || !m.Dirty() || m.Err == "" || len(m.Dialogs) > 0 || strings.Join(b.Calls, ",") != "preview" {
		t.Fatal("conflicted preview allowed apply or lost draft")
	}
}
