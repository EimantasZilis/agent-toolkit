package tui

import (
	"context"
	"errors"
	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type fakeBackend struct {
	calls []string
	fail  string
}

func (b *fakeBackend) record(action string) error {
	b.calls = append(b.calls, action)
	if b.fail == action {
		return errors.New("stale_revision: preview again; recovery /tmp/backup")
	}
	return nil
}
func (b *fakeBackend) Catalog() (*catalog.Catalog, error) {
	if err := b.record("catalog"); err != nil {
		return nil, err
	}
	return &catalog.Catalog{}, nil
}
func (b *fakeBackend) Status(context.Context) (install.Status, error) {
	return install.Status{}, b.record("status")
}
func (b *fakeBackend) Preview(_ context.Context, r install.Request) (install.Preview, error) {
	return install.Preview{Request: r, Desired: r.Desired, Revision: "revision", Operations: []operation{{Provider: "codex", Action: "update", Name: "fixture"}}}, b.record("preview")
}
func (b *fakeBackend) Apply(context.Context, install.Preview, install.Confirmations) (install.Status, error) {
	return install.Status{Installed: true, Desired: settings{Providers: []string{"codex"}, Concise: true}}, b.record("apply")
}

func readyModel(t *testing.T, wizard bool) (model, *fakeBackend) {
	t.Helper()
	b := &fakeBackend{}
	m := newModel(b, t.TempDir())
	m.loaded, m.wizard, m.page = true, wizard, 0
	m.operation = idleOperation
	m.saved = settings{Providers: []string{"codex"}}
	m.draft = clone(m.saved)
	return m, b
}

func press(m model, key string) (model, tea.Cmd) {
	next, cmd := m.key(key)
	return next.(model), cmd
}

func complete(m model, cmd tea.Cmd) (model, tea.Cmd) {
	next, nextCmd := m.Update(cmd())
	return next.(model), nextCmd
}

func TestWizardStagesAndAppliesOnce(t *testing.T) {
	m, b := readyModel(t, true)
	m.draft.Concise = true
	for i := 0; i < 4; i++ {
		var cmd tea.Cmd
		m, cmd = press(m, "tab")
		if cmd != nil || m.overlay == unsavedOverlayKind {
			t.Fatal("wizard navigation performed I/O or prompted")
		}
	}
	m, cmd := press(m, "s")
	if !m.working() || cmd == nil {
		t.Fatal("save did not start async preview")
	}
	if _, duplicate := press(m, "s"); duplicate != nil {
		t.Fatal("duplicate save started")
	}
	m, _ = complete(m, cmd)
	if len(m.dialogs) == 0 {
		t.Fatal("missing final review")
	}
	m, cmd = press(m, "y")
	if !m.working() {
		t.Fatal("apply is not asynchronous")
	}
	if _, quit := press(m, "ctrl+c"); quit != nil {
		t.Fatal("quit interrupted apply")
	}
	m, _ = complete(m, cmd)
	if m.wizard || m.page != managementPage || m.dirty() {
		t.Fatalf("setup not saved: %+v", m)
	}
	if strings.Join(b.calls, ",") != "preview,apply" {
		t.Fatal(b.calls)
	}
}

func TestWizardEnterSelectsAndBackspaceReturns(t *testing.T) {
	for _, page := range []int{0, 1, 2} {
		m, b := readyModel(t, true)
		m.catalog, m.page = selectionCatalog(), route(page)
		if page == 2 {
			m.cursor, m.outputPath = 1, t.TempDir()
		}
		before := clone(m.draft)
		key := "enter"
		if page == 1 {
			key = "space"
		}
		m, cmd := press(m, key)
		if cmd != nil || m.page != route(page) || reflect.DeepEqual(m.draft, before) {
			t.Fatalf("page %d: Enter did not toggle the focused option in place", page)
		}
		selected := clone(m.draft)
		if page > 0 {
			m, cmd = press(m, "backspace")
			if cmd != nil || m.page != route(page-1) || !reflect.DeepEqual(m.draft, selected) {
				t.Fatalf("page %d: Backspace did not return while preserving choices", page)
			}
		}
		if len(b.calls) != 0 {
			t.Fatal("selection or navigation performed I/O")
		}
	}
}

func TestDirtyDeparture(t *testing.T) {
	for _, key := range []string{"backspace", "esc", "q", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.resetNavigation(managementPage)
			m.openPage(agentsSetupPage, "Set up")
			m.draft.Concise = true
			m, cmd := press(m, key)
			// Ignore frame characters and wrapping when checking visible wording.
			boxWidth := min(72, m.width)
			left := (m.width - boxWidth) / 2
			var dialog strings.Builder
			for _, line := range strings.Split(m.View().Content, "\n") {
				dialog.WriteString(ansi.Cut(ansi.Strip(line), left, left+boxWidth))
			}
			visible := strings.ReplaceAll(dialog.String(), "│", "")
			visible = strings.Join(strings.Fields(visible), "")
			prompt := strings.Join(strings.Fields(unsavedPrompt), "")
			if m.overlay != unsavedOverlayKind || cmd != nil || !strings.Contains(visible, prompt) {
				t.Fatal("missing exact unsaved prompt")
			}
			canceled, cmd := press(m, "esc")
			if canceled.overlay == unsavedOverlayKind || !canceled.dirty() || cmd != nil {
				t.Fatal("cancel lost draft")
			}
			m, cmd = press(m, "d")
			if m.dirty() {
				t.Fatal("discard did not restore saved values")
			}
			if (key == "backspace" || key == "esc") && m.page != managementPage {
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
			b := &fakeBackend{}
			m := newModel(b, t.TempDir())
			loaded := loadedMsg{catalog: selectionCatalog()}
			if scenario != "fresh defaults" {
				loaded.installed = true
				loaded.status.Desired = settings{Providers: []string{"claude", "codex"}, Requested: []string{"commit-message"}}
			}
			next, _ := m.Update(loaded)
			m = next.(model)
			switch scenario {
			case "equivalent lists":
				m.draft.Providers = []string{"codex", "claude"}
				m.draft.Retained = []string{}
			case "restored provider":
				m.page, m.cursor = 0, 0
				m, _ = press(m, "enter")
				m, _ = press(m, "enter")
			case "restored skill":
				m.toggleSkill("ticket-to-plan")
				m.toggleSkill("ticket-to-plan")
			case "navigation only":
				m.page = 1
				m, _ = press(m, "down")
				m, _ = press(m, "right")
			}
			m, cmd := press(m, "q")
			if m.overlay == unsavedOverlayKind || m.dirty() || cmd == nil || len(b.calls) != 0 {
				t.Fatal("unchanged settings prompted or performed I/O instead of quitting")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("quit command was not returned")
			}
		})
	}
}

func TestFreshSetupPromptsOnlyAfterEditing(t *testing.T) {
	m := newModel(&fakeBackend{}, t.TempDir())
	next, _ := m.Update(loadedMsg{catalog: selectionCatalog()})
	m = next.(model)
	m.beginInstallation()
	m, _ = press(m, "enter")
	m, cmd := press(m, "q")
	if m.overlay != unsavedOverlayKind || cmd != nil {
		t.Fatal("fresh setup edit did not prompt")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "enter")
	m, cmd = press(m, "q")
	if m.overlay == unsavedOverlayKind || cmd == nil {
		t.Fatal("restoring fresh defaults still prompted")
	}
}

func TestSaveBeforeDepartureAndRetry(t *testing.T) {
	m, b := readyModel(t, false)
	m.draft.Concise = true
	m, _ = press(m, "q")
	m, cmd := press(m, "s")
	b.fail = "preview"
	m, _ = complete(m, cmd)
	if !m.dirty() || !strings.Contains(m.err, "stale_revision") || m.working() {
		t.Fatal("preview failure lost draft")
	}
	b.fail = ""
	m, cmd = press(m, "s")
	m, _ = complete(m, cmd)
	m, _ = press(m, "enter")
	if !m.dirty() || len(m.dialogs) > 0 {
		t.Fatal("default No did not preserve draft")
	}
	m, cmd = press(m, "s")
	m, _ = complete(m, cmd)
	m, cmd = press(m, "y")
	b.fail = "apply"
	m, _ = complete(m, cmd)
	if !m.dirty() || !strings.Contains(m.err, "recovery /tmp/backup") {
		t.Fatal("apply failure not recoverable")
	}
	b.fail = ""
	m, _ = press(m, "q")
	m, cmd = press(m, "s")
	m, _ = complete(m, cmd)
	m, cmd = press(m, "y")
	m, cmd = complete(m, cmd)
	if m.dirty() || cmd == nil {
		t.Fatal("successful save did not finish pending quit")
	}
}

func TestServiceStatusIsReadOnly(t *testing.T) {
	m, root := backendFixture(t)
	if m.wizard != true {
		t.Fatal("fresh status did not enter setup")
	}
	assertFile(t, root+"/toolkit/config", false)
	m, _ = complete(m, m.Init())
	assertFile(t, root+"/toolkit/config", false)
}

func TestWizardQuitSaveReturnsToReview(t *testing.T) {
	m, b := readyModel(t, true)
	m.draft.Concise = true
	m, _ = press(m, "q")
	m, cmd := press(m, "s")
	if cmd != nil || m.page != 3 || m.overlay == unsavedOverlayKind || !m.dirty() || len(b.calls) != 0 {
		t.Fatal("quitting wizard saved before final review")
	}
}

func TestRemovalConfirmationDeferredAndCanceled(t *testing.T) {
	for _, key := range []string{"enter", "n", "backspace", "esc"} {
		t.Run(key, func(t *testing.T) {
			m, b := readyModel(t, false)
			m.draft.Concise = true
			if len(m.dialogs) != 0 {
				t.Fatal("confirmation shown while editing")
			}

			m, cmd := press(m, "s")
			msg := cmd().(resultMsg)
			msg.response.Confirmation = true
			next, _ := m.Update(msg)
			m = next.(model)
			if len(m.dialogs) != 1 {
				t.Fatal("missing single review confirmation")
			}
			m, cmd = press(m, key)
			if cmd != nil || !m.dirty() || len(m.dialogs) != 0 || strings.Join(b.calls, ",") != "preview" {
				t.Fatal("declining removal changed saved state")
			}
		})
	}
}

func TestPreviewConflictPreservesDraft(t *testing.T) {
	m, b := readyModel(t, false)
	m.draft.Concise = true
	m, cmd := press(m, "s")
	msg := cmd().(resultMsg)
	msg.response.Conflicts = []operation{{Name: "user-owned"}}
	next, cmd := m.Update(msg)
	m = next.(model)
	if cmd != nil || !m.dirty() || m.err == "" || len(m.dialogs) > 0 || strings.Join(b.calls, ",") != "preview" {
		t.Fatal("conflicted preview allowed apply or lost draft")
	}
}
