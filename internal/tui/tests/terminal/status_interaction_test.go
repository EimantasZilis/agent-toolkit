package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestProtectedSelectionFeedbackAndLifetime(t *testing.T) {
	for _, kind := range []string{"automatic", "required"} {
		t.Run(kind, func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			m.Catalog = testkit.SelectionCatalog()
			m.OpenSkills(session.HomePage)
			name := "concise-output"
			if kind == "automatic" {
				m.Saved.ByProvider["codex"] = install.ProviderSettings{Concise: true}
				m.Draft.Concise = true
			} else {
				name = "plan-review"
				m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: []string{"ticket-to-plan"}}
				m.Draft.Requested = []string{"ticket-to-plan"}
			}
			m = testkit.SearchStatusSkill(m, name)
			m, _ = testkit.Press(m, "enter")
			if m.Notice == "" || m.ProjectStatus().Role != "accent" {
				t.Fatalf("missing protected feedback: %+v", m.ProjectStatus())
			}
			if !strings.Contains(ansi.Strip(m.View().Content), m.Notice) {
				t.Fatal("explanation hidden")
			}
			m, _ = testkit.Press(m, "up")
			if m.Notice != "" {
				t.Fatal("focus-dependent feedback outlived its selection")
			}
			if len(b.Calls) != 0 {
				t.Fatal("blocked selection performed I/O")
			}
		})
	}
}

func TestSelectionUndoClearsStagedFeedback(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog = testkit.SelectionCatalog()
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m, _ = testkit.Press(m, "enter")
	if !m.ProjectStatus().Pending || m.NoticeKind != session.FeedbackSelection {
		t.Fatal("selection not staged")
	}
	m, _ = testkit.Press(m, "enter")
	if m.ProjectStatus().Pending || m.Notice != "" {
		t.Fatalf("undo retained stale status: %+v", m.ProjectStatus())
	}
}

func TestPendingFeedbackAcrossAgentSwitch(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog = testkit.SelectionCatalog()
	m.Saved.Providers = []string{"codex", "claude"}
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "p")
	if m.Provider() != "claude" || !m.ProjectStatus().Pending {
		t.Fatal("other agent's changes hidden")
	}
	if !strings.Contains(ansi.Strip(m.StatusLine(76)), "Unsaved") {
		t.Fatal("pending indicator missing")
	}
}

func TestApplyFeedbackSurvivesNavigationAndNewActionReplacesIt(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog = testkit.SelectionCatalog()
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m, _ = testkit.Press(m, "enter")
	m, cmd := testkit.Press(m, "s")
	if cmd == nil {
		t.Fatal("preview not started")
	}
	m, _ = testkit.Complete(m, cmd)
	m, cmd = testkit.Press(m, "y")
	if cmd == nil {
		t.Fatal("apply not started")
	}
	m, _ = testkit.Complete(m, cmd)
	if m.NoticeKind != session.FeedbackSuccess {
		t.Fatal("apply success severity missing")
	}
	m, _ = testkit.Press(m, "esc")
	if !strings.Contains(ansi.Strip(m.View().Content), "Start a new agent session") {
		t.Fatal("navigation lost success instruction")
	}
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m, _ = testkit.Press(m, "enter")
	if m.NoticeKind != session.FeedbackSelection || strings.Contains(m.Notice, "Start a new") {
		t.Fatal("new action retained old success")
	}
}

func TestSkillsApplyShowsCompleteSessionInstructionAtNarrowWidth(t *testing.T) {
	m, _ := testkit.Journey(t)
	m.Width, m.Height = 40, 14
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m, _ = testkit.Press(m, "enter")
	m = testkit.JourneySave(t, m)
	if m.Page != session.SkillsPage || m.Dirty() {
		t.Fatal("apply did not return to saved Skills")
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Start a new agent session.") {
		t.Fatalf("complete session instruction hidden:\n%s", view)
	}
}

func TestStatusSemanticPriorityAndSupportingCounts(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page = session.SkillsPage
	m.SetNotice("Arbitrary wording", session.FeedbackAttention)
	if s := m.ProjectStatus(); s.Role != "accent" || s.Supporting == "" {
		t.Fatalf("semantic feedback missing: %+v", s)
	}
	if got := ansi.Strip(m.StatusLine(180)); !strings.Contains(got, "Arbitrary wording") || !strings.Contains(got, "installed") {
		t.Fatal(got)
	}
	if got := ansi.Strip(m.StatusLine(20)); !strings.Contains(got, "Arbitrary wording") {
		t.Fatal("counts displaced feedback:", got)
	}
	m.Err = "failed"
	if m.ProjectStatus().Role != "error" {
		t.Fatal("error priority")
	}
	testkit.SetWorking(&m, true)
	if !strings.Contains(m.ProjectStatus().Primary, "Working") {
		t.Fatal("operation priority")
	}
	m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}})
	if m.ProjectStatus().Role != "accent" || m.ProjectStatus().Confirmation != "Apply? [y/N]" {
		t.Fatal("confirmation priority")
	}
}

func TestPreviewFailureKeepsFullErrorAccessible(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Catalog = testkit.SelectionCatalog()
	m.OpenSkills(session.HomePage)
	m = testkit.SearchStatusSkill(m, "commit-message")
	m, _ = testkit.Press(m, "enter")
	b.Fail = "preview"
	m, cmd := testkit.Press(m, "s")
	if cmd == nil {
		t.Fatal("preview not started")
	}
	m, _ = testkit.Complete(m, cmd)
	if !m.ProjectStatus().Pending || m.ProjectStatus().Role != "error" {
		t.Fatal("failed preview lost draft or error")
	}
	full := m.Err
	m, _ = testkit.Press(m, "e")
	if m.Overlay != session.ErrorOverlay || !strings.Contains(strings.Join(m.ViewLines(), "\n"), full) {
		t.Fatal("full diagnostic inaccessible")
	}
	m, _ = testkit.Press(m, "enter")
	if m.Overlay == session.ErrorOverlay || !m.Dirty() {
		t.Fatal("error dismissal lost draft")
	}
}

func TestConfirmationStatusKeepsPromptAtNarrowWidths(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Draft.Concise = true
	m.Preview.Operations = []install.Operation{{Action: "install", Name: "fixture", Provider: "codex"}}
	m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}})
	for _, width := range []int{20, 40, 76, 180} {
		text := ansi.Strip(m.StatusLine(width))
		if ansi.StringWidth(text) > width || strings.Count(text, "Apply? [y/N]") != 1 {
			t.Fatalf("width %d: %q", width, text)
		}
	}
}

func TestCompactSkillsKeepsStatusAboveKeyboardHelp(t *testing.T) {
	for _, size := range [][2]int{{40, 8}, {80, 8}, {18, 24}} {
		for _, state := range []string{"pending", "error", "success", "working"} {
			t.Run(fmt.Sprintf("%s/%dx%d", state, size[0], size[1]), func(t *testing.T) {
				m, _ := testkit.Ready(t, false)
				m.Catalog = testkit.SelectionCatalog()
				m.OpenSkills(session.HomePage)
				m.Width, m.Height = size[0], size[1]
				want := "Unsaved"
				switch state {
				case "pending":
					m.Draft.Concise = true
				case "error":
					m.Err, want = "preview failed", "full error"
				case "success":
					m.SetNotice("Applied. Start a new agent session.", session.FeedbackSuccess)
					want = "Applied."
					if m.Width >= 40 {
						want = m.Notice
					}
				case "working":
					testkit.SetWorking(&m, true)
					want = "Working"
				}
				view := ansi.Strip(m.View().Content)
				rows := strings.Split(view, "\n")
				if len(rows) > m.Height || !strings.Contains(rows[len(rows)-2], want) {
					t.Fatalf("status %q missing above keyboard help:\n%s", want, view)
				}
			})
		}
	}
}
