package testkit

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
)

func SetWorking(m *app.Model, working bool) {
	if working {
		m.Operation = session.ApplyingOperation
	} else {
		m.Operation = session.IdleOperation
	}
}

type FakeBackend struct {
	Calls []string
	Fail  string
}

func (b *FakeBackend) record(action string) error {
	b.Calls = append(b.Calls, action)
	if b.Fail == action {
		return errors.New("stale_revision: preview again; recovery /tmp/backup")
	}
	return nil
}

func (b *FakeBackend) Catalog() (*catalog.Catalog, error) {
	if err := b.record("catalog"); err != nil {
		return nil, err
	}
	return &catalog.Catalog{}, nil
}

func (b *FakeBackend) Status(context.Context) (install.Status, error) {
	return install.Status{}, b.record("status")
}

func (b *FakeBackend) Preview(_ context.Context, r install.Request) (install.Preview, error) {
	return install.Preview{Request: r, Desired: r.Desired, Revision: "revision", Operations: []install.Operation{{Provider: "codex", Action: "update", Name: "fixture"}}}, b.record("preview")
}

func (b *FakeBackend) Apply(context.Context, install.Preview, install.Confirmations) (install.Status, error) {
	return install.Status{Installed: true, Desired: install.Settings{Providers: []string{"codex"}, ByProvider: map[string]install.ProviderSettings{"codex": {Concise: true}}}}, b.record("apply")
}

func Ready(t *testing.T, wizard bool) (app.Model, *FakeBackend) {
	t.Helper()
	b := &FakeBackend{}
	m := app.New(b, t.TempDir())
	m.Content = FixtureContent()
	m.Loaded, m.Wizard, m.Page = true, wizard, 0
	m.Operation = session.IdleOperation
	m.Saved = install.Settings{Providers: []string{"codex"}, ByProvider: map[string]install.ProviderSettings{"codex": {}}}
	m.Draft = session.NewDraft(m.Saved)
	return m, b
}

func Press(m app.Model, key string) (app.Model, tea.Cmd) {
	return m.HandleKey(key)
}

func Complete(m app.Model, cmd tea.Cmd) (app.Model, tea.Cmd) {
	next, nextCmd := m.Update(cmd())
	return next.(app.Model), nextCmd
}
