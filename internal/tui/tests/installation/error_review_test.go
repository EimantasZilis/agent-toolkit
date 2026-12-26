package installation_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestErrorDetailsCanScrollWithoutChangingDraft(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Draft.Concise = true
	m.Err = strings.Repeat("long error with path /tmp/example\n", 80) + "last diagnostic"
	m, cmd := testkit.Press(m, "e")
	if cmd != nil || m.Overlay != session.ErrorOverlay || !strings.Contains(m.View().Content, "Operation error") {
		t.Fatal("missing full error view")
	}
	m, _ = testkit.Press(m, "pgdown")
	if !m.ManualScroll || m.Scroll == 0 {
		t.Fatal("error cannot scroll")
	}
	m, cmd = testkit.Press(m, "esc")
	if cmd != nil || m.Overlay == session.ErrorOverlay || !m.Draft.Concise || len(b.Calls) != 0 {
		t.Fatal("error view changed draft or installation")
	}
}

func TestConflictIncludesCauseAndRecovery(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m, _ = m.Result(app.Result{Action: "preview", Preview: install.Preview{Conflicts: []install.Operation{{Provider: "codex", Name: "example", Path: "/tmp/example", Reason: "Changed permissions", Recovery: "Restore matching backup"}}}})
	for _, want := range []string{"Codex / example", "/tmp/example", "Changed permissions", "Restore matching backup"} {
		if !strings.Contains(strings.Join(m.ViewLines(), "\n"), want) {
			t.Fatal("missing diagnostic", want)
		}
	}
}
