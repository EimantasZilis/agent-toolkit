package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/charmbracelet/x/ansi"
)

func TestLongConflictReviewCanScrollAndReturn(t *testing.T) {
	for _, intent := range []install.Intent{install.Configure, install.Uninstall} {
		t.Run(string(intent), func(t *testing.T) {
			m, b := readyModel(t, false)
			m.page, m.cursor = managementPage, 2
			m.width, m.height = 100, 18
			m.status.Installed, m.status.Linked = true, true
			m.applyRequest.Intent = intent
			m.draft.Concise = true
			before := clone(m.draft)
			preview := response{}
			for i := 0; i < 40; i++ {
				preview.Conflicts = append(preview.Conflicts, operation{Path: fmt.Sprintf("/home/user/.claude/skills/skill-%02d", i)})
			}
			next, cmd := m.result(resultMsg{action: "preview", response: preview})
			m = next.(model)
			if cmd != nil || !strings.Contains(m.View().Content, "Installation blocked") || !strings.Contains(m.View().Content, "Migrate linked installation") {
				t.Fatal("conflict explanation or recovery hidden on entry")
			}
			for _, key := range []string{"s", "y", "space"} {
				m, cmd = press(m, key)
				if cmd != nil || m.overlay != conflictOverlay || !reflect.DeepEqual(m.draft, before) {
					t.Fatal("conflict review changed settings or started an operation")
				}
			}
			m, _ = press(m, "down")
			if m.viewOffset() != 1 || m.cursor != 2 {
				t.Fatal("down moved the underlying menu instead of scrolling")
			}
			m, _ = press(m, "up")
			if m.viewOffset() != 0 {
				t.Fatal("up did not scroll back")
			}
			for i := 0; i < 50; i++ {
				m, _ = press(m, "pgdown")
			}
			if !strings.Contains(m.View().Content, "skill-39") {
				t.Fatal("last conflicting path is unreachable")
			}
			m, cmd = press(m, "backspace")
			if cmd != nil || m.overlay == conflictOverlay || m.err != "" || m.page != managementPage || !reflect.DeepEqual(m.draft, before) || len(b.calls) != 0 {
				t.Fatal("back did not restore menu and preserve draft without I/O")
			}
		})
	}
}

func finishDialogs(t *testing.T, m model) model {
	t.Helper()
	for len(m.dialogs) > 0 {
		key := "y"
		if len(m.reviewItems()) == 0 {
			key = "enter"
		}
		next, cmd := press(m, key)
		m = next
		if cmd != nil {
			m, _ = complete(m, cmd)
		}
	}
	if m.err != "" {
		t.Fatal(m.err)
	}
	return m
}

func TestManagementReviewAndUninstall(t *testing.T) {
	for _, providers := range [][]string{{"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(strings.Join(providers, "+"), func(t *testing.T) {
			m, root := backendFixture(t)
			m.draft.Providers = providers
			m.draft.Requested = []string{"commit-message"}
			m.draft.Concise, m.draft.FullTemplate = true, true
			m = saveFixture(t, m)
			if m.page != homePage {
				t.Fatal("setup did not open Home")
			}
			m.page = managementPage
			for _, label := range []string{"Codex", "Claude Code"} {
				if !strings.Contains(strings.Join(m.viewLines(), "\n"), label) {
					t.Fatal("missing action: " + label)
				}
			}
			saved := clone(m.saved)
			before, err := m.backend.Status(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			m.openSkills(homePage)
			m, cmd := press(m, "s")
			m, _ = complete(m, cmd)
			if m.applyRequest.Intent != install.Configure || len(m.dialogs) == 0 {
				t.Fatal("review did not preview")
			}
			m = finishDialogs(t, m)
			if !reflect.DeepEqual(m.saved, saved) || !strings.Contains(m.notice, "No changes to apply") {
				t.Fatal("unchanged review changed preferences or omitted no-change message")
			}
			after, err := m.backend.Status(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if before.Revision != after.Revision {
				t.Fatal("unchanged review changed installation")
			}
			m.page, m.cursor = settingsMenuPage, 2
			m, cmd = press(m, "enter")
			m, _ = complete(m, cmd)
			if len(m.dialogs) != 1 || !strings.Contains(strings.Join(m.reviewLines(), "\n"), "Agent configuration") {
				t.Fatal("missing explicit final uninstall prompt")
			}
			assertBreadcrumb(t, m, "Home › Settings › Uninstall › Review changes")
			for _, size := range [][2]int{{40, 12}, {80, 24}, {120, 40}} {
				m.width, m.height = size[0], size[1]
				view := m.View().Content
				if len(strings.Split(view, "\n")) > m.height {
					t.Fatal("uninstall review exceeds terminal height")
				}
				for _, line := range strings.Split(view, "\n") {
					if ansi.StringWidth(line) > m.width {
						t.Fatal("uninstall review exceeds terminal width")
					}
				}
			}
			for _, item := range m.reviewItems() {
				if item.group != "Remove" {
					t.Fatalf("uninstall staged a non-removal: %+v", item)
				}
			}
			m, cmd = press(m, "enter")
			if cmd != nil {
				t.Fatal("default No started uninstall")
			}
			if m.page != settingsMenuPage || m.cursor != 2 {
				t.Fatal("cancel did not return to Settings with Uninstall selected")
			}
			assertBreadcrumb(t, m, "Home › Settings")
			assertFile(t, filepath.Join(root, "toolkit/config/settings.env"), true)
			m, cmd = press(m, "enter")
			m, _ = complete(m, cmd)
			m = finishDialogs(t, m)
			if m.wizard || m.status.Installed || m.page != homePage {
				t.Fatal("uninstall did not return to fresh setup")
			}
			assertFile(t, filepath.Join(root, "toolkit/config/settings.env"), false)
			assertFile(t, filepath.Join(root, "toolkit/config/inventory.json"), false)
		})
	}
}

func TestReviewConflictShowsPathAndPreservesChoices(t *testing.T) {
	m, root := backendFixture(t)
	m.draft.Providers = []string{"codex"}
	m.draft.Requested = []string{"commit-message"}
	m = saveFixture(t, m)
	before := clone(m.draft)
	path := filepath.Join(root, "agents/skills/agent-toolkit/commit-message/SKILL.md")
	if err := os.WriteFile(path, []byte("modified by user\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m.openSkills(homePage)
	m, cmd := press(m, "s")
	m, _ = complete(m, cmd)
	if len(m.dialogs) != 0 || !strings.Contains(m.err, filepath.Dir(path)) || !reflect.DeepEqual(m.draft, before) {
		t.Fatalf("conflict lost choices or hid its path: dialogs=%v error=%q draft=%+v before=%+v", m.dialogs, m.err, m.draft, before)
	}
}

func TestSetupCanForgetUnavailableSavedSkill(t *testing.T) {
	m, root := backendFixture(t)
	m.draft.Providers = []string{"codex"}
	m.draft.Requested = []string{"commit-message"}
	m = saveFixture(t, m)
	path := filepath.Join(root, "toolkit/config/settings.env")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.ReplaceAll(string(data), `"Requested":["commit-message"]`, `"Requested":["commit-message","unavailable-skill"]`))
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	m, _ = complete(m, m.Init())
	visible := false
	for _, skill := range m.catalog.Skills {
		if skill.Name == "unavailable-skill" {
			visible = true
		}
	}
	if !visible {
		t.Fatal("unavailable saved choice cannot be reviewed")
	}
	m.toggleSkill("unavailable-skill")
	m = saveFixture(t, m)
	if strings.Contains(strings.Join(m.saved.Requested, " "), "unavailable") {
		t.Fatal("unavailable selection was retained")
	}
}

func TestGlobalGuidanceTogglesAreIndependent(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page, m.cursor = 2, len(m.storageRows())
	m, _ = press(m, "enter")
	if !m.draft.FullTemplate || m.draft.Concise || m.selected()["concise-output"] == "automatic" {
		t.Fatal("coding guidance enabled concise replies")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if !m.draft.Concise || !m.draft.FullTemplate || m.selected()["concise-output"] != "automatic" {
		t.Fatal("concise replies did not install their skill")
	}
	m, _ = press(m, "up")
	m, _ = press(m, "up")
	m, _ = press(m, "enter")
	if !m.draft.Concise || m.draft.FullTemplate {
		t.Fatal("disabling coding guidance changed concise replies")
	}
}

func TestSkillsReviewCombinesContentAndSelectionChanges(t *testing.T) {
	m, root := backendFixture(t)
	m.draft.Providers = []string{"codex"}
	m.draft.Requested = []string{"commit-message"}
	m = saveFixture(t, m)
	source := filepath.Join(m.root, ".agents/skills/productivity/commit-message/pending.txt")
	writeMigrationFile(t, source, []byte("updated source\n"))
	m.openSkills(homePage)
	m.toggleSkill("python-standards")
	m, cmd := press(m, "s")
	m, _ = complete(m, cmd)
	if m.err != "" || m.overlay == unsavedOverlayKind || m.refreshPending || len(m.dialogs) == 0 {
		t.Fatalf("combined review failed: %s", m.err)
	}
	changes := map[string]string{}
	for _, op := range m.preview.Operations {
		changes[op.Name] = op.Action
	}
	if changes["commit-message"] != "update" || changes["python-standards"] != "install" {
		t.Fatalf("review omitted content or selection changes: %v", changes)
	}
	m = finishDialogs(t, m)
	installed := filepath.Join(root, "agents/skills/agent-toolkit")
	data, err := os.ReadFile(filepath.Join(installed, "commit-message/pending.txt"))
	if err != nil || string(data) != "updated source\n" {
		t.Fatalf("source update not applied: %q %v", data, err)
	}
	assertFile(t, filepath.Join(installed, "python-standards/SKILL.md"), true)
}

func TestSkillsHasSingleReviewAction(t *testing.T) {
	for _, dirty := range []bool{false, true} {
		m, b := readyModel(t, false)
		m.page, m.width, m.height = skillsPage, 240, 40
		m.draft.Concise = dirty
		if !strings.Contains(m.pageShortcuts(), "s save") || strings.Contains(m.pageShortcuts(), "refresh") {
			t.Fatal("Skills footer must offer one review action")
		}
		next, cmd := press(m, "r")
		if cmd != nil || next.overlay == unsavedOverlayKind || next.refreshPending || len(b.calls) != 0 || !reflect.DeepEqual(next.draft, m.draft) {
			t.Fatal("removed refresh shortcut changed the draft or started work")
		}
	}
}
