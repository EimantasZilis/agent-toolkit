package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func searchStatusSkill(m model, name string) model {
	m, _ = press(m, "/")
	for m.searches[m.searchProvider] != "" {
		m, _ = press(m, "backspace")
	}
	next, _ := m.Update(tea.PasteMsg{Content: name})
	m = next.(model)
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	return m
}

func TestProtectedSelectionFeedbackAndLifetime(t *testing.T) {
	for _, kind := range []string{"automatic", "required"} {
		t.Run(kind, func(t *testing.T) {
			m, b := readyModel(t, false)
			m.catalog = selectionCatalog()
			m.openSkills(homePage)
			name := "concise-output"
			if kind == "automatic" {
				m.saved.Concise = true
				m.draft.Concise = true
			} else {
				name = "plan-review"
				m.saved.Requested = []string{"ticket-to-plan"}
				m.draft.Requested = []string{"ticket-to-plan"}
			}
			m = searchStatusSkill(m, name)
			m, _ = press(m, "enter")
			if m.notice == "" || m.projectStatus().role != "accent" {
				t.Fatalf("missing protected feedback: %+v", m.projectStatus())
			}
			if !strings.Contains(ansi.Strip(m.View().Content), m.notice) {
				t.Fatal("explanation hidden")
			}
			m, _ = press(m, "up")
			if m.notice != "" {
				t.Fatal("focus-dependent feedback outlived its selection")
			}
			if len(b.calls) != 0 {
				t.Fatal("blocked selection performed I/O")
			}
		})
	}
}

func TestSelectionUndoClearsStagedFeedback(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog = selectionCatalog()
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m, _ = press(m, "enter")
	if !m.projectStatus().pending || m.noticeKind != feedbackSelection {
		t.Fatal("selection not staged")
	}
	m, _ = press(m, "enter")
	if m.projectStatus().pending || m.notice != "" {
		t.Fatalf("undo retained stale status: %+v", m.projectStatus())
	}
}

func TestPendingFeedbackAcrossAgentSwitch(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog = selectionCatalog()
	m.saved.Providers = []string{"codex", "claude"}
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m, _ = press(m, "enter")
	m, _ = press(m, "p")
	if m.provider() != "claude" || !m.projectStatus().pending {
		t.Fatal("other agent's changes hidden")
	}
	if !strings.Contains(ansi.Strip(m.statusLine(76)), "Unsaved") {
		t.Fatal("pending indicator missing")
	}
}

func TestApplyFeedbackSurvivesNavigationAndNewActionReplacesIt(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog = selectionCatalog()
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m, _ = press(m, "enter")
	m, cmd := press(m, "s")
	if cmd == nil {
		t.Fatal("preview not started")
	}
	m, _ = complete(m, cmd)
	m, cmd = press(m, "y")
	if cmd == nil {
		t.Fatal("apply not started")
	}
	m, _ = complete(m, cmd)
	if m.noticeKind != feedbackSuccess {
		t.Fatal("apply success severity missing")
	}
	m, _ = press(m, "esc")
	if !strings.Contains(ansi.Strip(m.View().Content), "Start a new agent session") {
		t.Fatal("navigation lost success instruction")
	}
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m, _ = press(m, "enter")
	if m.noticeKind != feedbackSelection || strings.Contains(m.notice, "Start a new") {
		t.Fatal("new action retained old success")
	}
}

func TestSkillsApplyShowsCompleteSessionInstructionAtNarrowWidth(t *testing.T) {
	m, _ := journeyModel(t)
	m.width, m.height = 40, 14
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m, _ = press(m, "enter")
	m = journeySave(t, m)
	if m.page != skillsPage || m.dirty() {
		t.Fatal("apply did not return to saved Skills")
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "Start a new agent session.") {
		t.Fatalf("complete session instruction hidden:\n%s", view)
	}
}

func TestStatusSemanticPriorityAndSupportingCounts(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page = skillsPage
	m.setNotice("Arbitrary wording", feedbackAttention)
	if s := m.projectStatus(); s.role != "accent" || s.supporting == "" {
		t.Fatalf("semantic feedback missing: %+v", s)
	}
	if got := ansi.Strip(m.statusLine(180)); !strings.Contains(got, "Arbitrary wording") || !strings.Contains(got, "installed") {
		t.Fatal(got)
	}
	if got := ansi.Strip(m.statusLine(20)); !strings.Contains(got, "Arbitrary wording") {
		t.Fatal("counts displaced feedback:", got)
	}
	m.err = "failed"
	if m.projectStatus().role != "error" {
		t.Fatal("error priority")
	}
	m.setWorking(true)
	if !strings.Contains(m.projectStatus().primary, "Working") {
		t.Fatal("operation priority")
	}
	m.setReviewDialogs([]dialog{{"Apply? [y/N]"}})
	if m.projectStatus().role != "accent" || m.projectStatus().confirmation != "Apply? [y/N]" {
		t.Fatal("confirmation priority")
	}
}

func TestPreviewFailureKeepsFullErrorAccessible(t *testing.T) {
	m, b := readyModel(t, false)
	m.catalog = selectionCatalog()
	m.openSkills(homePage)
	m = searchStatusSkill(m, "commit-message")
	m, _ = press(m, "enter")
	b.fail = "preview"
	m, cmd := press(m, "s")
	if cmd == nil {
		t.Fatal("preview not started")
	}
	m, _ = complete(m, cmd)
	if !m.projectStatus().pending || m.projectStatus().role != "error" {
		t.Fatal("failed preview lost draft or error")
	}
	full := m.err
	m, _ = press(m, "e")
	if m.overlay != errorOverlay || !strings.Contains(strings.Join(m.viewLines(), "\n"), full) {
		t.Fatal("full diagnostic inaccessible")
	}
	m, _ = press(m, "enter")
	if m.overlay == errorOverlay || !m.dirty() {
		t.Fatal("error dismissal lost draft")
	}
}

func TestConfirmationStatusKeepsPromptAtNarrowWidths(t *testing.T) {
	m, _ := readyModel(t, false)
	m.draft.Concise = true
	m.preview.Operations = []operation{{Action: "install", Name: "fixture", Provider: "codex"}}
	m.setReviewDialogs([]dialog{{"Apply? [y/N]"}})
	for _, width := range []int{20, 40, 76, 180} {
		text := ansi.Strip(m.statusLine(width))
		if ansi.StringWidth(text) > width || strings.Count(text, "Apply? [y/N]") != 1 {
			t.Fatalf("width %d: %q", width, text)
		}
	}
}

func TestCompactSkillsKeepsStatusAboveKeyboardHelp(t *testing.T) {
	for _, size := range [][2]int{{40, 8}, {80, 8}, {18, 24}} {
		for _, state := range []string{"pending", "error", "success", "working"} {
			t.Run(fmt.Sprintf("%s/%dx%d", state, size[0], size[1]), func(t *testing.T) {
				m, _ := readyModel(t, false)
				m.catalog = selectionCatalog()
				m.openSkills(homePage)
				m.width, m.height = size[0], size[1]
				want := "Unsaved"
				switch state {
				case "pending":
					m.draft.Concise = true
				case "error":
					m.err, want = "preview failed", "full error"
				case "success":
					m.setNotice("Applied. Start a new agent session.", feedbackSuccess)
					want = "Applied."
					if m.width >= 40 {
						want = m.notice
					}
				case "working":
					m.setWorking(true)
					want = "Working"
				}
				view := ansi.Strip(m.View().Content)
				rows := strings.Split(view, "\n")
				if len(rows) > m.height || !strings.Contains(rows[len(rows)-2], want) {
					t.Fatalf("status %q missing above keyboard help:\n%s", want, view)
				}
			})
		}
	}
}
