package tui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestSkillsFeedbackSurvivesSummary(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page = skillsPage
	for _, notice := range []string{"Required by: parent. Remove those skills first.", "Changes applied. Start a new agent session to load the changes."} {
		m.notice = notice
		if got := ansi.Strip(m.statusLine(180)); !strings.Contains(got, notice) {
			t.Fatalf("feedback lost: %s", got)
		}
	}
	m.err = "operation failed"
	if got := ansi.Strip(m.statusLine(180)); !strings.Contains(got, m.err) {
		t.Fatal(got)
	}
}

func TestInputHelpMatchesEditor(t *testing.T) {
	m, _ := readyModel(t, false)
	m.editingSearch = true
	if strings.Contains(m.inputShortcuts(64), "clear") {
		t.Fatal("search advertises unsupported clear")
	}
	m.editingSearch = false
	m.editingPath = true
	m.outputPath = "/tmp/path"
	if !strings.Contains(m.inputShortcuts(64), "clear") {
		t.Fatal("path clear missing")
	}
}

func TestFooterKeepsWholeActions(t *testing.T) {
	got := footerShortcuts("Enter toggle · s save · / search", "q Quit", 32)
	if got != "Enter toggle · s save · q Quit" {
		t.Fatalf("unexpected footer %q", got)
	}
}

func TestWorkflowHelpIncludesOverflowScroll(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page, m.workflowOpen, m.width, m.height = workflowsPage, true, 80, 24
	if !m.workflowPreviewOverflows() {
		t.Fatal("fixture must overflow")
	}
	if !strings.Contains(m.pageShortcuts(), "PgUp/PgDn scroll") {
		t.Fatal("footer omits preview scroll")
	}
	if !strings.Contains(strings.Join(m.helpLines(), "\n"), "scroll the guide preview") {
		t.Fatal("help omits preview scroll")
	}
}

func TestStatusPrioritizesPendingErrorsAndOperations(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page = skillsPage
	m.draft.Concise = !m.saved.Concise
	if got := ansi.Strip(m.statusLine(76)); !strings.Contains(got, "Unsaved") {
		t.Fatal(got)
	}
	m.notice = "Required by: parent"
	m.err = "failed"
	if got := ansi.Strip(m.statusLine(76)); !strings.Contains(got, "full error") {
		t.Fatal(got)
	}
	m.setWorking(true)
	if got := ansi.Strip(m.statusLine(76)); !strings.Contains(got, "Working") {
		t.Fatal(got)
	}
}
