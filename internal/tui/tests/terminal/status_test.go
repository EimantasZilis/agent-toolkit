package terminal_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestSkillsFeedbackSurvivesSummary(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page = session.SkillsPage
	for _, notice := range []string{"Required by: parent. Remove those skills first.", "Changes applied. Start a new agent session to load the changes."} {
		m.Notice = notice
		if got := ansi.Strip(m.StatusLine(180)); !strings.Contains(got, notice) {
			t.Fatalf("feedback lost: %s", got)
		}
	}
	m.Err = "operation failed"
	if got := ansi.Strip(m.StatusLine(180)); !strings.Contains(got, m.Err) {
		t.Fatal(got)
	}
}

func TestInputHelpMatchesEditor(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.EditingSearch = true
	if strings.Contains(m.InputShortcuts(64), "clear") {
		t.Fatal("search advertises unsupported clear")
	}
	m.EditingSearch = false
	m.EditingPath = true
	m.OutputPath = "/tmp/path"
	if !strings.Contains(m.InputShortcuts(64), "clear") {
		t.Fatal("path clear missing")
	}
}

func TestWorkflowHelpIncludesOverflowScroll(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page, m.WorkflowOpen, m.Width, m.Height = session.WorkflowsPage, true, 80, 24
	if !m.WorkflowPreviewOverflows() {
		t.Fatal("fixture must overflow")
	}
	if !strings.Contains(m.PageShortcuts(), "PgUp/PgDn scroll") {
		t.Fatal("footer omits preview scroll")
	}
	if !strings.Contains(strings.Join(m.HelpLines(), "\n"), "scroll the guide preview") {
		t.Fatal("help omits preview scroll")
	}
}

func TestStatusPrioritizesPendingErrorsAndOperations(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page = session.SkillsPage
	m.Draft.Concise = !m.Saved.ForProvider("codex").Concise
	if got := ansi.Strip(m.StatusLine(76)); !strings.Contains(got, "Unsaved") {
		t.Fatal(got)
	}
	m.Notice = "Required by: parent"
	m.Err = "failed"
	if got := ansi.Strip(m.StatusLine(76)); !strings.Contains(got, "full error") {
		t.Fatal(got)
	}
	testkit.SetWorking(&m, true)
	if got := ansi.Strip(m.StatusLine(76)); !strings.Contains(got, "Working") {
		t.Fatal(got)
	}
}
