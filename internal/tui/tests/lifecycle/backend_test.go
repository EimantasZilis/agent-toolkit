package lifecycle_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestSignalWaitsForApplyResult(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	testkit.SetWorking(&m, true)
	next, cmd := m.Update(app.Shutdown{})
	m = next.(app.Model)
	if cmd != nil || !m.QuitAfter {
		t.Fatal("signal interrupted apply")
	}
	next, cmd = m.Update(app.Result{Action: "apply", Err: errors.New("recovery backups at /tmp/example")})
	m = next.(app.Model)
	if cmd == nil || !strings.Contains(m.Err, "recovery backups") {
		t.Fatal("signal lost completed apply diagnostics")
	}
}
