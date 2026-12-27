package installation_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func TestRefreshProtectsPendingDraft(t *testing.T) {
	for _, key := range []string{"enter", "backspace", "esc", "n", "d"} {
		t.Run(key, func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			m.Page, m.Cursor = session.ManagementPage, 1
			m.Draft.Concise = true
			m.StoreProvider()
			m, cmd := m.StartAction(install.Refresh)
			if cmd != nil || !m.RefreshPending || len(b.Calls) != 0 {
				t.Fatal("refresh bypassed draft decision")
			}
			m, cmd = testkit.Press(m, key)
			if key == "d" {
				if cmd == nil || m.Dirty() {
					t.Fatal("discard did not prepare saved settings")
				}
				m, _ = testkit.Complete(m, cmd)
				if strings.Join(b.Calls, ",") != "preview" {
					t.Fatal(b.Calls)
				}
			} else {
				if cmd != nil || !m.Draft.Concise || m.Cursor != 1 {
					t.Fatal("prompt input lost draft or focus")
				}
				if m.RefreshPending != (key != "esc") || m.Overlay == session.UnsavedOverlayKind != (key != "esc") {
					t.Fatal("only Esc should go back from the prompt")
				}
			}
		})
	}
}

func TestNoticeKeepsUnsavedIndicator(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Draft.Concise, m.Notice = true, "Selection staged"
	if !strings.Contains(m.View().Content, "Unsaved configuration") {
		t.Fatal("notice hid unsaved state")
	}
}
