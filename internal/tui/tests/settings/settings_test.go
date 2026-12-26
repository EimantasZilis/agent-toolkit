package settings_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/screen"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestGlobalPathValidationDoesNotWrite(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "dangling")
	if err := os.Symlink(filepath.Join(root, "absent"), link); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(locked, 0700); err != nil {
			t.Error(err)
		}
	})
	cases := []struct {
		name, path string
		valid      bool
		missing    bool
	}{
		{"blank", "", false, false},
		{"relative", "../outputs", false, false},
		{"newline", root + "/bad\npath", false, false},
		{"control", root + "/bad\x1bpath", false, false},
		{"file", file, false, false},
		{"file parent", filepath.Join(file, "child"), false, false},
		{"dangling link", link, false, false},
		{"existing", root, true, false},
		{"missing", filepath.Join(root, "new", "outputs"), true, true},
	}
	if os.Geteuid() != 0 {
		cases = append(cases, struct {
			name, path string
			valid      bool
			missing    bool
		}{"unwritable", filepath.Join(locked, "new"), false, false})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, b := testkit.Ready(t, true)
			m.Page, m.GlobalOutput, m.Draft.Output = 2, true, tc.path
			missing, err := m.ValidateOutput()
			if (err == nil) != tc.valid || missing != tc.missing {
				t.Fatalf("missing=%t error=%v", missing, err)
			}
			next, cmd := testkit.Press(m, "tab")
			if cmd != nil || (next.Page == 0) != tc.valid || len(b.Calls) != 0 {
				t.Fatal("path validation did not control continuation without backend I/O")
			}
		})
	}
	testkit.AssertFile(t, filepath.Join(root, "new"), false)
}

func TestFreshOutputRecommendationAndSavedLocal(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, installed := range []bool{false, true} {
		m := app.New(&testkit.FakeBackend{}, t.TempDir())
		status := install.Status{Installed: installed}
		if installed {
			status.Desired.Providers = []string{"codex"}
		}
		next, _ := m.Update(app.Loaded{Status: status})
		m = next.(app.Model)
		if !installed {
			m, _ = testkit.Press(m, "enter")
		}
		if m.GlobalOutput == installed || (m.Draft.Output != "") == installed {
			t.Fatal("fresh recommendation or saved repo-local preference lost")
		}
		if !filepath.IsAbs(m.OutputPath) {
			t.Fatal("recommended path is not absolute")
		}
	}
}

func TestOutputEditingAndModes(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Page = 2
	m.Draft.Providers = []string{"codex", "claude"}
	m.SyncOutput()
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if !m.GlobalOutput || m.Draft.Output == "" {
		t.Fatal("global selection did not reveal the path")
	}
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if !m.EditingPath || m.Page != 2 {
		t.Fatal("path did not enter editing")
	}
	m, _ = testkit.Press(m, "ctrl+u")
	for _, text := range []string{"/tmp/", "s q space é"} {
		next, _ := m.Update(tea.KeyPressMsg{Text: text})
		m = next.(app.Model)
	}
	next, _ := m.Update(tea.PasteMsg{Content: "/pasted"})
	m = next.(app.Model)
	if m.OutputPath != "/tmp/s q space é/pasted" || len(b.Calls) != 0 {
		t.Fatal("printable path keys invoked shortcuts or were lost")
	}
	m, _ = testkit.Press(m, "left")
	m, _ = testkit.Press(m, "backspace")
	m, _ = testkit.Press(m, "delete")
	if m.OutputPath != "/tmp/s q space é/past" {
		t.Fatal(m.OutputPath)
	}
	next, _ = m.Update(tea.PasteMsg{Content: "bad\npath"})
	m = next.(app.Model)
	if m.Err == "" || strings.Contains(m.OutputPath, "\n") {
		t.Fatal("multiline paste accepted")
	}
	m, _ = testkit.Press(m, "ctrl+c")
	if m.EditingPath || m.OutputPath != m.OriginalPath {
		t.Fatal("cancel did not restore the path")
	}
	guidance := strings.Join(m.SettingsLines(), "\n")
	if !strings.Contains(guidance, "A shared storage policy helps agents find these files for later steps.") || !strings.Contains(guidance, "<skill>/<branch>/") {
		t.Fatal("missing shared output guidance")
	}
	m.Cursor = 0
	m, _ = testkit.Press(m, "enter")
	if m.GlobalOutput || m.Draft.Output != "" || strings.Contains(strings.Join(m.SettingsLines(), "\n"), "Path:") {
		t.Fatal("repo-local did not hide and clear path")
	}
}

func TestCreationConfirmationAndCancellation(t *testing.T) {
	for _, key := range []string{"enter", "n", "backspace", "esc"} {
		t.Run(key, func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			path := filepath.Join(t.TempDir(), "missing", "output")
			m.GlobalOutput, m.Draft.Output = true, path
			m, cmd := testkit.Press(m, "s")
			if cmd == nil || !m.CreateOutput || m.ApplyRequest.Desired.Output != path {
				t.Fatal("missing directory was not staged")
			}
			m, _ = testkit.Complete(m, cmd)
			rows, _ := m.ReviewTableRows(m.ReviewItems(), 1000)
			if !strings.Contains(strings.Join(rows, "\n"), path) && strings.Join(m.OutputPathsToCreate, "") != path {
				t.Fatal("missing creation confirmation")
			}
			m, cmd = testkit.Press(m, key)
			if cmd != nil || len(m.Dialogs) != 0 || !m.Dirty() || strings.Join(b.Calls, ",") != "preview" {
				t.Fatal("declined creation applied or lost draft")
			}
			testkit.AssertFile(t, path, false)
		})
	}
}

func TestBlankGlobalModeIsDirtyAndDiscardable(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.ResetNavigation(session.HomePage)
	m, _ = m.OpenArea(2)
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	m.GlobalOutput, m.OutputPath = true, ""
	if !m.Dirty() {
		t.Fatal("blank global mode lost its draft state")
	}
	m, _ = testkit.Press(m, "backspace")
	m, _ = testkit.Press(m, "backspace")
	if m.Overlay != session.UnsavedOverlayKind {
		t.Fatal("leaving a blank global mode skipped Save/Discard")
	}
	m, _ = testkit.Press(m, "d")
	if m.GlobalOutput || m.Dirty() || m.Page != session.HomePage {
		t.Fatal("discard did not restore repo-local mode")
	}
}

func TestDisappearedOutputRequiresNewConfirmation(t *testing.T) {
	m, b := testkit.Ready(t, false)
	path := filepath.Join(t.TempDir(), "outputs")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	m.GlobalOutput, m.Draft.Output = true, path
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m, cmd = testkit.Press(m, "y")
	m, _ = testkit.Complete(m, cmd)
	if !strings.Contains(m.Err, "preview again") || strings.Join(b.Calls, ",") != "preview" || !m.Dirty() {
		t.Fatal("created a directory without confirmation")
	}
}

func TestBackendOutputAndConcise(t *testing.T) {
	m, root := testkit.Installation(t)
	m.Draft.Providers = []string{"codex", "claude"}
	m.Draft.Requested = []string{"commit-message"}
	m = testkit.SaveFixture(t, m)
	path := filepath.Join(root, "new outputs", "literal $(touch PWN) 'quoted'")
	m.Page, m.GlobalOutput, m.OutputPath, m.Draft.Output = 2, true, path, path
	m.Draft.Concise, m.Draft.FullTemplate = true, true
	m.StoreProvider()
	if m.Provider() == "codex" {
		m.FocusProvider("claude")
	} else {
		m.FocusProvider("codex")
	}
	m.Draft.Concise, m.Draft.FullTemplate = true, true
	m.Draft.Output = path
	m.GlobalOutput = true
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	testkit.AssertFile(t, filepath.Dir(path), false)
	if m.Err != "" || len(m.Dialogs) != 1 {
		t.Fatalf("preview failed: %s", m.Err)
	}
	m = testkit.SaveFixture(t, m)
	testkit.AssertFile(t, path, true)
	if m.Dirty() || m.Saved.Output != path || !m.Draft.Concise {
		t.Fatal("actual backend result not reflected")
	}
	artifact := filepath.Join(path, "keep.md")
	if err := os.WriteFile(artifact, []byte("existing artifact"), 0600); err != nil {
		t.Fatal(err)
	}
	guidance := []string{filepath.Join(root, "codex", "AGENTS.md"), filepath.Join(root, "claude", "CLAUDE.md")}
	for _, file := range guidance {
		data, err := os.ReadFile(file)
		if err != nil || !strings.Contains(string(data), path) || !strings.Contains(string(data), "[Concise output](") {
			t.Fatalf("missing output/concise guidance: %s: %s: %v", file, data, err)
		}
		if !strings.Contains(string(data), "[Coding guidance](") {
			t.Fatal("combined guidance omitted full template")
		}
	}
	m.Page, m.Cursor = 2, len(m.StorageRows())+2
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	m = testkit.SaveFixture(t, m)
	for _, file := range guidance {
		data, err := os.ReadFile(file)
		if err != nil || !strings.Contains(string(data), path) || strings.Contains(string(data), "[Concise output](") {
			t.Fatalf("concise disable changed output guidance: %s: %v", data, err)
		}
	}
	testkit.AssertFile(t, filepath.Join(root, "agents", "skills", "agent-toolkit", "concise-output", "SKILL.md"), true)
	testkit.AssertFile(t, filepath.Join(root, "claude", "skills", "concise-output", "SKILL.md"), true)
	m.Page, m.Cursor = 2, 0
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	m = testkit.SaveFixture(t, m)
	for _, file := range guidance {
		testkit.AssertFile(t, file, true)
	}
	testkit.AssertFile(t, artifact, true)
}

func TestDocumentationGuidanceIsIndependent(t *testing.T) {
	m, _ := testkit.Installation(t)
	m.Draft.Providers = []string{"codex"}
	m.LoadProvider()
	m.Page, m.Cursor = 2, len(m.StorageRows())+1
	m, _ = testkit.Press(m, "enter")
	if !m.Draft.Documentation || m.Draft.FullTemplate || !m.Dirty() {
		t.Fatal("documentation toggle changed coding or was not tracked")
	}
	m = testkit.SaveFixture(t, m)
	if !m.Status.Guidance[m.Provider()].Documentation || m.Status.Guidance[m.Provider()].FullTemplate {
		t.Fatal("independent documentation preference was not installed")
	}
	m.Page, m.Cursor = 2, len(m.StorageRows())
	m, _ = testkit.Press(m, "enter")
	if !m.Draft.FullTemplate || !m.Draft.Documentation {
		t.Fatal("coding toggle changed documentation")
	}
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if !m.Draft.FullTemplate || m.Draft.Documentation {
		t.Fatal("documentation toggle changed coding")
	}
	m = testkit.SaveFixture(t, m)
	if m.Status.Guidance[m.Provider()].Documentation || !m.Status.Guidance[m.Provider()].FullTemplate {
		t.Fatal("coding-only setting was not installed")
	}
}

func TestConfigurePreservesIndependentGuidancePreferences(t *testing.T) {
	for _, concise := range []bool{false, true} {
		for _, full := range []bool{false, true} {
			m, _ := testkit.Ready(t, false)
			m.Saved.ByProvider["codex"] = install.ProviderSettings{Concise: concise, FullTemplate: full}
			m.Draft = session.NewDraft(m.Saved)
			m.Page, m.Cursor = 2, len(m.StorageRows())
			if m.Dirty() {
				t.Fatal("loading preferences created unsaved changes")
			}
			lines := strings.Join(m.SettingsLines(), "\n")
			if !strings.Contains(lines, screen.Check(concise)+"Concise replies") || !strings.Contains(lines, screen.Check(full)+"Coding guidance") {
				t.Fatal("settings do not reflect independent preferences", lines)
			}
			m, cmd := m.StartSave()
			desired := m.ApplyRequest.Desired.ForProvider(m.Provider())
			if cmd == nil || desired.Concise != concise || desired.FullTemplate != full {
				t.Fatalf("preferences (%t, %t) changed: %+v", concise, full, desired)
			}
		}
	}
}

func TestViewportResizeLongListsAndDialogs(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	for _, s := range m.Catalog {
		m.Expanded[s.Category] = true
	}
	m.Cursor = len(m.SkillRows()) - 1
	for _, size := range [][2]int{{80, 24}, {30, 8}, {12, 6}, {5, 6}, {4, 24}, {80, 5}, {4, 5}, {1, 1}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(app.Model)
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) > size[1] {
			t.Fatalf("height overflow at %v: %d", size, len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size[0] {
				t.Fatalf("width overflow at %v: %q", size, line)
			}
		}
	}
	m.Width, m.Height = 30, 8
	m.SetReviewDialogs(m.Confirmations())
	m.Preview.Desired = session.CloneSettings(m.Saved)
	m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "update", Path: strings.Repeat("/long-destination", 30)}}
	m.Preview.Changes = []install.ContentChange{{Provider: "codex", Name: "fixture", Lines: []string{strings.Repeat("+ changed content\n", 40)}}}
	if !strings.Contains(m.View().Content, "[y/N]") {
		t.Fatal("default choice is offscreen")
	}
	m, _ = testkit.Press(m, "pgdown")
	if m.ReviewScroll == 0 {
		t.Fatal("long details cannot be scrolled")
	}
	m, _ = testkit.Press(m, "pgup")
	if m.ReviewScroll != 0 {
		t.Fatal("cannot return to details start")
	}
}
