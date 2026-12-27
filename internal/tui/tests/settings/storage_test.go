package settings_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
)

func storageFocus(t *testing.T, m app.Model, id, kind string) app.Model {
	t.Helper()
	for i, r := range m.StorageRows() {
		if r.Provider == id && r.Kind == kind {
			m.Cursor = i
			return m
		}
	}
	t.Fatalf("missing storage row: %s %s", id, kind)
	return m
}

func storagePath(t *testing.T, m app.Model, id, path string) app.Model {
	t.Helper()
	m.Page = 2
	m = storageFocus(t, m, id, "external")
	m, _ = testkit.Press(m, "enter")
	m = storageFocus(t, m, id, "path")
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "ctrl+u")
	next, _ := m.Update(tea.PasteMsg{Content: path})
	m = next.(app.Model)
	m, _ = testkit.Press(m, "enter")
	return m
}

func TestSharedStorageEditingAndDirectoryConfirmation(t *testing.T) {
	m, root := testkit.Installation(t)
	m.Draft.Providers = []string{"codex", "claude"}
	m.Draft.Requested = []string{"ticket-to-plan"}
	path := filepath.Join(root, "artifacts")
	m = storagePath(t, m, "", path)
	lines := strings.Join(m.SettingsLines(), "\n")
	if !strings.Contains(lines, path+"/<repo>/<skill>/<branch>/") {
		t.Fatal(lines)
	}
	m = testkit.SaveFixture(t, m)
	if m.Saved.Output != path || m.Dirty() {
		t.Fatal("shared settings not saved")
	}
	testkit.AssertFile(t, path, true)
	m.Page = 2
	m = storageFocus(t, m, "", "local")
	m, _ = testkit.Press(m, "enter")
	if !m.Dirty() {
		t.Fatal("shared root change not detected")
	}
	m.Target = session.NavigationDestination{Page: session.ConfigurePage}
	m.SetOverlayFlag(session.UnsavedOverlayKind, true)
	m, _ = testkit.Press(m, "d")
	if m.Dirty() || m.Draft.Output != path {
		t.Fatal("discard lost shared root")
	}
	m.Draft.Providers = []string{"claude"}
	m.LoadProvider()
	if m.Draft.Output != path {
		t.Fatal("provider count changed storage")
	}
}

func TestSharedBlankStorageBlocksSave(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Draft.Providers = []string{"codex", "claude"}
	m = storagePath(t, m, "", "")
	m, cmd := m.StartSave()
	if cmd != nil || !strings.Contains(m.Err, "absolute") {
		t.Fatal("blank storage accepted", m.Err)
	}
}

func TestDisappearedSharedOutputRequiresNewPreview(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Draft.Providers = []string{"codex", "claude"}
	path := filepath.Join(t.TempDir(), "artifacts")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	m = storagePath(t, m, "", path)
	m, cmd := m.StartSave()
	m, _ = testkit.Complete(m, cmd)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m, cmd = m.Apply()
	m, _ = testkit.Complete(m, cmd)
	if !strings.Contains(m.Err, "preview again") {
		t.Fatal("created an unreviewed root", m.Err)
	}
	testkit.AssertFile(t, path, false)
}
