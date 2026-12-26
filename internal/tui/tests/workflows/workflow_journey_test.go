package workflows_test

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
	"github.com/EimantasZilis/agent-toolkit/internal/tui/backend"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

// Count mutations while exercising the real installation service in isolated homes.
type recordedJourneyBackend struct {
	backend.Service
	calls []string
}

func (b *recordedJourneyBackend) Preview(ctx context.Context, r install.Request) (install.Preview, error) {
	b.calls = append(b.calls, "preview")
	return b.Service.Preview(ctx, r)
}

func (b *recordedJourneyBackend) Apply(ctx context.Context, p install.Preview, c install.Confirmations) (install.Status, error) {
	b.calls = append(b.calls, "apply")
	return b.Service.Apply(ctx, p, c)
}

func TestWorkflowJourneyInstalledStatusAndSessionHandoff(t *testing.T) {
	for _, size := range [][2]int{{40, 14}, {80, 24}, {120, 40}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m, _ := testkit.Installation(t)
			m.Draft.Providers = []string{"codex"}
			m.Draft.Requested = []string{"commit-message"}
			m = testkit.SaveFixture(t, m)
			b := &recordedJourneyBackend{Service: m.Backend}
			m.Backend = b
			m.Width, m.Height = size[0], size[1]
			m.WorkflowIndex = 1 // Plan a change.
			m = testkit.PressKeys(m, "enter", "enter", "down", "pgdown")
			step, scroll, route := m.WorkflowStepIndex, m.WorkflowScroll, m.PageBreadcrumb()
			if len(b.calls) != 0 || m.Dirty() {
				t.Fatal("discovery mutated installation")
			}
			m = testkit.PressKeys(m, "enter")
			if m.Dirty() || len(b.calls) != 0 {
				t.Fatal("opening setup staged or applied changes")
			}
			m = testkit.PressKeys(m, "a")
			m = testkit.JourneySave(t, m)
			if m.Err != "" || m.Page != session.WorkflowsPage || !m.WorkflowOpen || m.Dirty() || m.WorkflowStepIndex != step || m.WorkflowScroll != scroll {
				t.Fatalf("handoff lost workflow state: %s", m.Err)
			}
			testkit.AssertBreadcrumb(t, m, route)
			view := ansi.Strip(m.View().Content)
			if !strings.Contains(view, "Start a new agent session.") {
				t.Fatalf("session instruction hidden:\n%s", view)
			}
			for _, name := range m.WorkflowSkills() {
				if !slices.Contains(m.Status.Observed["codex"], name) {
					t.Fatalf("installed status missing %s", name)
				}
			}
			if !strings.Contains(view, "All workflow skills installed") || !slices.Equal(b.calls, []string{"preview", "apply"}) {
				t.Fatalf("readiness or backend calls wrong: %v\n%s", b.calls, view)
			}
			// Reopening a complete workflow still requires a review and cannot apply.
			m = testkit.PressKeys(m, "enter", "a")
			if m.Dirty() {
				t.Fatal("complete workflow staged a change")
			}
			m, cmd := testkit.Press(m, "s")
			m, _ = testkit.Complete(m, cmd)
			view = ansi.Strip(m.View().Content)
			if !strings.Contains(view, "No changes to apply") || strings.Contains(view, "[y/N]") {
				t.Fatalf("no-change review unclear:\n%s", view)
			}
			m, cmd = testkit.Press(m, "y")
			if cmd != nil || !slices.Equal(b.calls, []string{"preview", "apply", "preview"}) {
				t.Fatal("no-change review applied")
			}
			m = testkit.PressKeys(m, "enter", "esc")
			testkit.AssertBreadcrumb(t, m, route)
		})
	}
}

func TestJourneySetupSkillsGuidanceAndStorageWithRealBackend(t *testing.T) {
	m, root := testkit.Installation(t)
	b := &recordedJourneyBackend{Service: m.Backend}
	m.Backend = b
	m.Wizard = false
	m.ResetDraft()
	m.ResetNavigation(session.HomePage)
	m = testkit.PressKeys(m, "enter", "enter", "tab")
	m = testkit.SearchStatusSkill(m, "commit-message")
	m = testkit.PressKeys(m, "enter")
	m = testkit.PressKeys(m, "tab")
	if m.Page != session.SetupReviewPage || !strings.Contains(ansi.Strip(m.View().Content), "Review setup") {
		t.Fatal("first setup did not expose the installation summary")
	}
	m = testkit.JourneySave(t, m)
	if m.Err != "" || m.Page != session.HomePage || !slices.Contains(m.Status.Observed["codex"], "commit-message") {
		t.Fatalf("first setup failed: %s", m.Err)
	}
	m = testkit.PressKeys(m, "down", "enter")
	m = testkit.SearchStatusSkill(m, "ticket-to-plan")
	m = testkit.PressKeys(m, "enter")
	m = testkit.JourneySave(t, m)
	if !slices.Contains(m.Status.Observed["codex"], "plan-review") {
		t.Fatal("normal skill save omitted required helper")
	}
	m = testkit.PressKeys(m, "esc", "down", "enter", "enter", "enter", "enter", "enter")
	testkit.AssertBreadcrumb(t, m, "Home › Settings › Agents › Codex › Global settings")
	m = testkit.JourneySave(t, m)
	if !m.Saved.ForProvider("codex").FullTemplate {
		t.Fatal("agent guidance was not saved")
	}
	m = testkit.PressKeys(m, "esc", "esc", "down", "enter", "down", "enter", "down", "enter", "ctrl+u")
	if !m.EditingPath {
		t.Fatal("storage route did not open path editor")
	}
	path := filepath.Join(root, "journey-artifacts")
	next, _ := m.Update(tea.PasteMsg{Content: path})
	m = next.(app.Model)
	for _, size := range [][2]int{{40, 14}, {120, 40}, {80, 24}} {
		next, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(app.Model)
		if !m.EditingPath || m.OutputPath != path || !strings.Contains(ansi.Strip(m.View().Content), "Path") {
			t.Fatal("resize lost editing field")
		}
	}
	m = testkit.PressKeys(m, "enter")
	m = testkit.JourneySave(t, m)
	if m.Err != "" || m.Saved.Output != path || m.Dirty() {
		t.Fatalf("storage save failed: %s", m.Err)
	}
	testkit.AssertFile(t, path, true)
	if !slices.Equal(b.calls, []string{"preview", "apply", "preview", "apply", "preview", "apply", "preview", "apply"}) {
		t.Fatalf("unexpected backend calls: %v", b.calls)
	}
}

func TestJourneyFailedApplyPreservesDraftAndRequiresAnotherReview(t *testing.T) {
	m, b := testkit.Journey(t)
	m = testkit.PressKeys(m, "down", "enter")
	m = testkit.SearchStatusSkill(m, "commit-message")
	m = testkit.PressKeys(m, "enter")
	route := m.PageBreadcrumb()
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	draft := m.Draft.Clone()
	b.Fail = "apply"
	m, cmd = testkit.Press(m, "y")
	m, _ = testkit.Complete(m, cmd)
	if m.Err == "" || !m.Dirty() || !reflect.DeepEqual(m.Draft, draft) || m.Overlay != session.NoOverlay {
		t.Fatal("failed apply lost draft or retained confirmation")
	}
	m = testkit.PressKeys(m, "e")
	if !strings.Contains(ansi.Strip(m.View().Content), "stale_revision") {
		t.Fatal("apply diagnostic inaccessible")
	}
	m = testkit.PressKeys(m, "enter")
	testkit.AssertBreadcrumb(t, m, route)
	m, cmd = testkit.Press(m, "y")
	if cmd != nil || !slices.Equal(b.Calls, []string{"preview", "apply"}) {
		t.Fatal("failed apply reused old confirmation")
	}
	b.Fail = ""
	m = testkit.JourneySave(t, m)
	if m.Err != "" || m.Dirty() || !slices.Equal(b.Calls, []string{"preview", "apply", "preview", "apply"}) {
		t.Fatal("retry did not use a new reviewed plan")
	}
}

func TestWorkflowExamplesUseLabelledQuotes(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.WorkflowOpen = true
	for index := range session.Guides {
		m.WorkflowIndex = index
		lines := m.WorkflowGuideLines()
		labels := 0
		for i, line := range lines {
			if strings.TrimSpace(line) != "Example prompt" {
				continue
			}
			labels++
			if i+1 == len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i+1]), "> Use ") {
				t.Fatalf("prompt label has no quoted prompt: %q", line)
			}
			rows := m.WorkflowRender([]render.Block{render.Paragraph(line)}, 80)
			if len(rows) != 1 || rows[0] != render.Style(line, "muted") {
				t.Fatalf("prompt label must match supporting body text: %q", rows)
			}
		}
		if labels == 0 {
			t.Fatalf("workflow %q has no labelled prompts", session.Guides[index].Name)
		}
		for _, width := range []int{12, 24, 80} {
			rows := m.WorkflowRender(m.WorkflowGuideBlocks(), width)
			for _, row := range rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("workflow example exceeds width %d: %q", width, row)
				}
			}
		}
	}
}
