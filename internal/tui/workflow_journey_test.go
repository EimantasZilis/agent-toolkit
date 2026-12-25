package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/charmbracelet/x/ansi"
)

// Count mutations while exercising the real installation service in isolated homes.
type recordedJourneyBackend struct {
	backend
	calls []string
}

func (b *recordedJourneyBackend) Preview(ctx context.Context, r install.Request) (install.Preview, error) {
	b.calls = append(b.calls, "preview")
	return b.backend.Preview(ctx, r)
}

func (b *recordedJourneyBackend) Apply(ctx context.Context, p install.Preview, c install.Confirmations) (install.Status, error) {
	b.calls = append(b.calls, "apply")
	return b.backend.Apply(ctx, p, c)
}

func TestWorkflowJourneyInstalledStatusAndSessionHandoff(t *testing.T) {
	for _, size := range [][2]int{{40, 14}, {80, 24}, {120, 40}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m, _ := backendFixture(t)
			m.draft.Providers = []string{"codex"}
			m.draft.Requested = []string{"commit-message"}
			m = saveFixture(t, m)
			b := &recordedJourneyBackend{backend: m.backend}
			m.backend = b
			m.width, m.height = size[0], size[1]
			m.workflowIndex = 1 // Plan a change.
			m = journeyKeys(m, "enter", "enter", "down", "pgdown")
			step, scroll, route := m.workflowStepIndex, m.workflowScroll, m.pageBreadcrumb()
			if len(b.calls) != 0 || m.dirty() {
				t.Fatal("discovery mutated installation")
			}
			m = journeyKeys(m, "enter")
			if m.dirty() || len(b.calls) != 0 {
				t.Fatal("opening setup staged or applied changes")
			}
			m = journeyKeys(m, "a")
			m = journeySave(t, m)
			if m.err != "" || m.page != workflowsPage || !m.workflowOpen || m.dirty() || m.workflowStepIndex != step || m.workflowScroll != scroll {
				t.Fatalf("handoff lost workflow state: %s", m.err)
			}
			assertBreadcrumb(t, m, route)
			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, "Start a new agent session.") {
				t.Fatalf("session instruction hidden:\n%s", view)
			}
			for _, name := range m.workflowSkills() {
				if !slices.Contains(m.status.Observed["codex"], name) {
					t.Fatalf("installed status missing %s", name)
				}
			}
			if !strings.Contains(view, "All workflow skills installed") || !slices.Equal(b.calls, []string{"preview", "apply"}) {
				t.Fatalf("readiness or backend calls wrong: %v\n%s", b.calls, view)
			}
			// Reopening a complete workflow still requires a review and cannot apply.
			m = journeyKeys(m, "enter", "a")
			if m.dirty() {
				t.Fatal("complete workflow staged a change")
			}
			m, cmd := press(m, "s")
			m, _ = complete(m, cmd)
			view = ansi.Strip(m.View().Content)
			if !strings.Contains(view, "No changes to apply") || strings.Contains(view, "[y/N]") {
				t.Fatalf("no-change review unclear:\n%s", view)
			}
			m, cmd = press(m, "y")
			if cmd != nil || !slices.Equal(b.calls, []string{"preview", "apply", "preview"}) {
				t.Fatal("no-change review applied")
			}
			m = journeyKeys(m, "enter", "esc")
			assertBreadcrumb(t, m, route)
		})
	}
}

func TestJourneySetupSkillsGuidanceAndStorageWithRealBackend(t *testing.T) {
	m, root := backendFixture(t)
	b := &recordedJourneyBackend{backend: m.backend}
	m.backend = b
	m.wizard = false
	m.resetDraft()
	m.resetNavigation(homePage)
	m = journeyKeys(m, "enter", "enter", "tab")
	m = searchStatusSkill(m, "commit-message")
	m = journeyKeys(m, "enter")
	m = journeyKeys(m, "tab")
	if m.page != setupReviewPage || !strings.Contains(ansi.Strip(m.View().Content), "Review setup") {
		t.Fatal("first setup did not expose the installation summary")
	}
	m = journeySave(t, m)
	if m.err != "" || m.page != homePage || !slices.Contains(m.status.Observed["codex"], "commit-message") {
		t.Fatalf("first setup failed: %s", m.err)
	}
	m = journeyKeys(m, "down", "enter")
	m = searchStatusSkill(m, "ticket-to-plan")
	m = journeyKeys(m, "enter")
	m = journeySave(t, m)
	if !slices.Contains(m.status.Observed["codex"], "plan-review") {
		t.Fatal("normal skill save omitted required helper")
	}
	m = journeyKeys(m, "esc", "down", "enter", "enter", "enter", "enter", "enter")
	assertBreadcrumb(t, m, "Home › Settings › Agents › Codex › Global settings")
	m = journeySave(t, m)
	if !m.saved.ForProvider("codex").FullTemplate {
		t.Fatal("agent guidance was not saved")
	}
	m = journeyKeys(m, "esc", "esc", "down", "enter", "down", "enter", "down", "enter", "ctrl+u")
	if !m.editingPath {
		t.Fatal("storage route did not open path editor")
	}
	path := filepath.Join(root, "journey-artifacts")
	next, _ := m.Update(tea.PasteMsg{Content: path})
	m = next.(model)
	for _, size := range [][2]int{{40, 14}, {120, 40}, {80, 24}} {
		next, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(model)
		if !m.editingPath || m.outputPath != path || !strings.Contains(ansi.Strip(m.View().Content), "Path") {
			t.Fatal("resize lost editing field")
		}
	}
	m = journeyKeys(m, "enter")
	m = journeySave(t, m)
	if m.err != "" || m.saved.Output != path || m.dirty() {
		t.Fatalf("storage save failed: %s", m.err)
	}
	assertFile(t, path, true)
	if !slices.Equal(b.calls, []string{"preview", "apply", "preview", "apply", "preview", "apply", "preview", "apply"}) {
		t.Fatalf("unexpected backend calls: %v", b.calls)
	}
}

func TestJourneyFailedApplyPreservesDraftAndRequiresAnotherReview(t *testing.T) {
	m, b := journeyModel(t)
	m = journeyKeys(m, "down", "enter")
	m = searchStatusSkill(m, "commit-message")
	m = journeyKeys(m, "enter")
	route := m.pageBreadcrumb()
	m, cmd := press(m, "s")
	m, _ = complete(m, cmd)
	draft := clone(m.draft)
	b.fail = "apply"
	m, cmd = press(m, "y")
	m, _ = complete(m, cmd)
	if m.err == "" || !m.dirty() || !reflect.DeepEqual(m.draft, draft) || m.overlay != noOverlay {
		t.Fatal("failed apply lost draft or retained confirmation")
	}
	m = journeyKeys(m, "e")
	if !strings.Contains(ansi.Strip(m.View().Content), "stale_revision") {
		t.Fatal("apply diagnostic inaccessible")
	}
	m = journeyKeys(m, "enter")
	assertBreadcrumb(t, m, route)
	m, cmd = press(m, "y")
	if cmd != nil || !slices.Equal(b.calls, []string{"preview", "apply"}) {
		t.Fatal("failed apply reused old confirmation")
	}
	b.fail = ""
	m = journeySave(t, m)
	if m.err != "" || m.dirty() || !slices.Equal(b.calls, []string{"preview", "apply", "preview", "apply"}) {
		t.Fatal("retry did not use a new reviewed plan")
	}
}
