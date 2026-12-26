package testkit

import (
	"context"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

type JourneyBackend struct {
	FakeBackend
	Conflict bool
}

func (b *JourneyBackend) Preview(ctx context.Context, r install.Request) (install.Preview, error) {
	p, err := b.FakeBackend.Preview(ctx, r)
	if b.Conflict {
		p.Conflicts = []install.Operation{{Provider: "codex", Name: "fixture", Path: "/tmp/fixture", Reason: "Ownership conflict", Recovery: "Restore the owned file"}}
	}
	return p, err
}

func (b *JourneyBackend) Apply(_ context.Context, p install.Preview, _ install.Confirmations) (install.Status, error) {
	return install.Status{Installed: true, Desired: session.CloneSettings(p.Desired)}, b.record("apply")
}

func Journey(t *testing.T) (app.Model, *JourneyBackend) {
	t.Helper()
	m, _ := Ready(t, false)
	b := &JourneyBackend{}
	m.Backend = b
	m.Catalog = SelectionCatalog()
	m.ResetDraft()
	m.ResetNavigation(session.HomePage)
	return m, b
}

func PressKeys(m app.Model, keys ...string) app.Model {
	for _, key := range keys {
		m, _ = Press(m, key)
	}
	return m
}

func JourneySave(t *testing.T, m app.Model) app.Model {
	t.Helper()
	m, cmd := Press(m, "s")
	if cmd == nil || m.Operation != session.PreviewingOperation {
		t.Fatalf("preview not started: page=%d error=%q operation=%d providers=%v", m.Page, m.Err, m.Operation, m.Draft.Providers)
	}
	m, _ = Complete(m, cmd)
	if m.Overlay != session.ReviewOverlay || m.Operation != session.IdleOperation {
		t.Fatal("preview did not open exclusive review")
	}
	m, cmd = Press(m, "y")
	if cmd == nil || m.Operation != session.ApplyingOperation || m.Overlay != session.NoOverlay {
		t.Fatal("apply did not replace review")
	}
	m, _ = Complete(m, cmd)
	return m
}
