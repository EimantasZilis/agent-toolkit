package installation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestLongConflictReviewCanScrollAndReturn(t *testing.T) {
	for _, intent := range []install.Intent{install.Configure, install.Uninstall} {
		t.Run(string(intent), func(t *testing.T) {
			m, b := testkit.Ready(t, false)
			m.Page, m.Cursor = session.ManagementPage, 1
			m.Width, m.Height = 100, 18
			m.Status.Installed = true
			m.ApplyRequest.Intent = intent
			m.Draft.Concise = true
			before := m.DesiredSettings()
			preview := install.Preview{}
			for i := 0; i < 40; i++ {
				preview.Conflicts = append(preview.Conflicts, install.Operation{Path: fmt.Sprintf("/home/user/.claude/skills/skill-%02d", i)})
			}
			m, cmd := m.Result(app.Result{Action: "preview", Preview: preview})
			if cmd != nil || !strings.Contains(m.View().Content, "Installation blocked") || !strings.Contains(m.View().Content, "Resolve ownership conflicts") {
				t.Fatal("conflict explanation or recovery hidden on entry")
			}
			for _, key := range []string{"s", "y", "space"} {
				m, cmd = testkit.Press(m, key)
				if cmd != nil || m.Overlay != session.ConflictOverlay || !reflect.DeepEqual(m.DesiredSettings(), before) {
					t.Fatal("conflict review changed settings or started an operation")
				}
			}
			m, _ = testkit.Press(m, "down")
			if m.ViewOffset() != 1 || m.Cursor != 1 {
				t.Fatal("down moved the underlying menu instead of scrolling")
			}
			m, _ = testkit.Press(m, "up")
			if m.ViewOffset() != 0 {
				t.Fatal("up did not scroll back")
			}
			for i := 0; i < 50; i++ {
				m, _ = testkit.Press(m, "pgdown")
			}
			if !strings.Contains(m.View().Content, "skill-39") {
				t.Fatal("last conflicting path is unreachable")
			}
			m, cmd = testkit.Press(m, "backspace")
			if cmd != nil || m.Overlay == session.ConflictOverlay || m.Err != "" || m.Page != session.ManagementPage || !reflect.DeepEqual(m.DesiredSettings(), before) || len(b.Calls) != 0 {
				t.Fatal("back did not restore menu and preserve draft without I/O")
			}
		})
	}
}

func TestManagementReviewAndUninstall(t *testing.T) {
	for _, providers := range [][]string{{"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(strings.Join(providers, "+"), func(t *testing.T) {
			m, root := testkit.Installation(t)
			m.Draft.Providers = providers
			m.Draft.Requested = []string{"commit-message"}
			m.Draft.Concise, m.Draft.FullTemplate = true, true
			m = testkit.SaveFixture(t, m)
			if m.Page != session.HomePage {
				t.Fatal("setup did not open Home")
			}
			m.Page = session.ManagementPage
			for _, label := range []string{"Codex", "Claude Code"} {
				if !strings.Contains(strings.Join(m.ViewLines(), "\n"), label) {
					t.Fatal("missing action: " + label)
				}
			}
			saved := session.CloneSettings(m.Saved)
			before, err := m.Backend.Status(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			m.OpenSkills(session.HomePage)
			m, cmd := testkit.Press(m, "s")
			m, _ = testkit.Complete(m, cmd)
			if m.ApplyRequest.Intent != install.Configure || len(m.Dialogs) == 0 {
				t.Fatal("review did not preview")
			}
			m = testkit.FinishDialogs(t, m)
			if !reflect.DeepEqual(m.Saved, saved) || !strings.Contains(m.Notice, "No changes to apply") {
				t.Fatal("unchanged review changed preferences or omitted no-change message")
			}
			after, err := m.Backend.Status(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if before.Revision != after.Revision {
				t.Fatal("unchanged review changed installation")
			}
			m.Page, m.Cursor = session.SettingsMenuPage, 2
			m, cmd = testkit.Press(m, "enter")
			m, _ = testkit.Complete(m, cmd)
			if len(m.Dialogs) != 1 || !strings.Contains(strings.Join(m.ReviewItems().Lines(), "\n"), "Agent configuration") {
				t.Fatal("missing explicit final uninstall prompt")
			}
			testkit.AssertBreadcrumb(t, m, "Home › Settings › Uninstall › Review changes")
			for _, size := range [][2]int{{40, 12}, {80, 24}, {120, 40}} {
				m.Width, m.Height = size[0], size[1]
				view := m.View().Content
				if len(strings.Split(view, "\n")) > m.Height {
					t.Fatal("uninstall review exceeds terminal height")
				}
				for _, line := range strings.Split(view, "\n") {
					if ansi.StringWidth(line) > m.Width {
						t.Fatal("uninstall review exceeds terminal width")
					}
				}
			}
			for _, item := range m.ReviewItems() {
				if item.Group != "Remove" {
					t.Fatalf("uninstall staged a non-removal: %+v", item)
				}
			}
			m, cmd = testkit.Press(m, "enter")
			if cmd != nil {
				t.Fatal("default No started uninstall")
			}
			if m.Page != session.SettingsMenuPage || m.Cursor != 2 {
				t.Fatal("cancel did not return to Settings with Uninstall selected")
			}
			testkit.AssertBreadcrumb(t, m, "Home › Settings")
			testkit.AssertFile(t, filepath.Join(root, "toolkit/config/state.json"), true)
			m, cmd = testkit.Press(m, "enter")
			m, _ = testkit.Complete(m, cmd)
			m = testkit.FinishDialogs(t, m)
			if m.Wizard || m.Status.Installed || m.Page != session.HomePage {
				t.Fatal("uninstall did not return to fresh setup")
			}
			testkit.AssertFile(t, filepath.Join(root, "toolkit/config/state.json"), false)
		})
	}
}

func TestReviewConflictShowsPathAndPreservesChoices(t *testing.T) {
	m, root := testkit.Installation(t)
	m.Draft.Providers = []string{"codex"}
	m.Draft.Requested = []string{"commit-message"}
	m = testkit.SaveFixture(t, m)
	before := m.DesiredSettings()
	path := filepath.Join(root, "agents/skills/agent-toolkit/commit-message/SKILL.md")
	if err := os.WriteFile(path, []byte("modified by user\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m.OpenSkills(session.HomePage)
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	if len(m.Dialogs) != 0 || !strings.Contains(m.Err, filepath.Dir(path)) || !reflect.DeepEqual(m.DesiredSettings(), before) {
		t.Fatalf("conflict lost choices or hid its path: dialogs=%v error=%q draft=%+v before=%+v", m.Dialogs, m.Err, m.Draft, before)
	}
}

func TestSetupCanForgetUnavailableSavedSkill(t *testing.T) {
	m, root := testkit.Installation(t)
	m.Draft.Providers = []string{"codex"}
	m.Draft.Requested = []string{"commit-message"}
	m = testkit.SaveFixture(t, m)
	path := filepath.Join(root, "toolkit/config/state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var state struct {
		Settings  install.Settings `json:"settings"`
		Inventory json.RawMessage  `json:"inventory"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatal(err)
	}
	profile := state.Settings.ByProvider["codex"]
	profile.Requested = append(profile.Requested, "unavailable-skill")
	state.Settings.ByProvider["codex"] = profile
	data, err = json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	m, _ = testkit.Complete(m, m.Init())
	visible := false
	for _, skill := range m.Catalog {
		if skill.Name == "unavailable-skill" {
			visible = true
		}
	}
	if !visible {
		t.Fatal("unavailable saved choice cannot be reviewed")
	}
	m.ToggleSkill("unavailable-skill")
	m = testkit.SaveFixture(t, m)
	if strings.Contains(strings.Join(m.Saved.ForProvider("codex").Requested, " "), "unavailable") {
		t.Fatal("unavailable selection was retained")
	}
}

func TestGlobalGuidanceTogglesAreIndependent(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page, m.Cursor = 2, len(m.StorageRows())
	m, _ = testkit.Press(m, "enter")
	if !m.Draft.FullTemplate || m.Draft.Concise || m.Selected()["concise-output"] == "automatic" {
		t.Fatal("coding guidance enabled concise replies")
	}
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "down")
	m, _ = testkit.Press(m, "enter")
	if !m.Draft.Concise || !m.Draft.FullTemplate || m.Selected()["concise-output"] != "automatic" {
		t.Fatal("concise replies did not install their skill")
	}
	m, _ = testkit.Press(m, "up")
	m, _ = testkit.Press(m, "up")
	m, _ = testkit.Press(m, "enter")
	if !m.Draft.Concise || m.Draft.FullTemplate {
		t.Fatal("disabling coding guidance changed concise replies")
	}
}

func TestSkillsReviewCombinesContentAndSelectionChanges(t *testing.T) {
	m, root := testkit.Installation(t)
	m.Draft.Providers = []string{"codex"}
	m.Draft.Requested = []string{"commit-message"}
	m = testkit.SaveFixture(t, m)
	source := filepath.Join(m.Root, ".agents/skills/productivity/commit-message/pending.txt")
	writeFixtureFile(t, source, []byte("updated source\n"))
	m.OpenSkills(session.HomePage)
	m.ToggleSkill("python-standards")
	m, cmd := testkit.Press(m, "s")
	m, _ = testkit.Complete(m, cmd)
	if m.Err != "" || m.Overlay == session.UnsavedOverlayKind || m.RefreshPending || len(m.Dialogs) == 0 {
		t.Fatalf("combined review failed: %s", m.Err)
	}
	changes := map[string]string{}
	for _, op := range m.Preview.Operations {
		changes[op.Name] = op.Action
	}
	if changes["commit-message"] != "update" || changes["python-standards"] != "install" {
		t.Fatalf("review omitted content or selection changes: %v", changes)
	}
	m = testkit.FinishDialogs(t, m)
	installed := filepath.Join(root, "agents/skills/agent-toolkit")
	data, err := os.ReadFile(filepath.Join(installed, "commit-message/pending.txt"))
	if err != nil || string(data) != "updated source\n" {
		t.Fatalf("source update not applied: %q %v", data, err)
	}
	testkit.AssertFile(t, filepath.Join(installed, "python-standards/SKILL.md"), true)
}

func TestSkillsHasSingleReviewAction(t *testing.T) {
	for _, dirty := range []bool{false, true} {
		m, b := testkit.Ready(t, false)
		m.Page, m.Width, m.Height = session.SkillsPage, 240, 40
		m.Draft.Concise = dirty
		if !strings.Contains(m.PageShortcuts(), "s save") || strings.Contains(m.PageShortcuts(), "refresh") {
			t.Fatal("Skills footer must offer one review action")
		}
		next, cmd := testkit.Press(m, "r")
		if cmd != nil || next.Overlay == session.UnsavedOverlayKind || next.RefreshPending || len(b.Calls) != 0 || !reflect.DeepEqual(next.Draft, m.Draft) {
			t.Fatal("removed refresh shortcut changed the draft or started work")
		}
	}
}
