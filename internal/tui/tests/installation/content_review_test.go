package installation_test

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func previewAction(t *testing.T, m app.Model, intent install.Intent) app.Model {
	t.Helper()
	m, cmd := m.StartAction(intent)
	if cmd == nil {
		t.Fatalf("preview did not start: %s", m.Err)
	}
	result := cmd().(app.Result)
	updated, _ := m.Update(result)
	m = updated.(app.Model)
	if m.Err != "" || len(m.Dialogs) == 0 {
		t.Fatalf("preview failed: %s", m.Err)
	}
	if !reflect.DeepEqual(m.Preview, result.Preview) {
		t.Fatal("review did not retain the service preview")
	}
	return m
}

func TestDevelopmentReviewRepeatedWorkingTreeLoop(t *testing.T) {
	for _, providers := range [][]string{{"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(strings.Join(providers, "+"), func(t *testing.T) {
			m, base := testkit.Installation(t)
			m.Draft = session.NewDraft(install.Settings{
				Providers: providers,
				Output:    filepath.Join(base, "custom output"),
				ByProvider: map[string]install.ProviderSettings{
					"codex":  {Requested: []string{"python-standards", "ticket-to-plan"}, Concise: true, FullTemplate: true},
					"claude": {Requested: []string{"python-standards", "ticket-to-plan"}, Concise: true, FullTemplate: true},
				},
			})
			m.SyncOutput()
			source := filepath.Join(m.Root, ".agents/skills/coding/python-standards")
			manifest := filepath.Join(source, "SKILL.md")
			original, err := os.ReadFile(manifest)
			if err != nil {
				t.Fatal(err)
			}
			helper := filepath.Join(source, "scripts/safe.sh")
			writeFixtureFile(t, helper, []byte("#!/bin/sh\nexit 0\n"))
			writeFixtureFile(t, filepath.Join(source, "references/deleted.txt"), []byte("remove later\n"))
			for generation := 0; generation < 3; generation++ {
				before := installationSnapshot(t, base)
				marker := fmt.Sprintf("Working tree generation %d", generation)
				writeFixtureFile(t, manifest, append(append([]byte(nil), original...), []byte("\n"+marker+"\n")...))
				resource := filepath.Join(source, "references/current.txt")
				writeFixtureFile(t, resource, []byte(marker+" resource\n"))
				if generation == 1 {
					if err := os.Chmod(helper, 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.Remove(filepath.Join(source, "references/deleted.txt")); err != nil {
						t.Fatal(err)
					}
					writeFixtureFile(t, filepath.Join(source, "references/added.txt"), []byte("new resource\n"))
					writeFixtureFile(t, filepath.Join(m.Root, ".agents/providers/codex/skills/coding/python-standards/agents/openai.yaml"), []byte("interface:\n  display_name: Changed\n"))
					guidance := filepath.Join(m.Root, ".agents/global/instructions.md")
					data, err := os.ReadFile(guidance)
					if err != nil {
						t.Fatal(err)
					}
					writeFixtureFile(t, guidance, append(data, []byte("\nChanged managed guidance\n")...))
				}
				if generation > 0 {
					for _, home := range []string{filepath.Join(base, "agents"), filepath.Join(base, "codex"), filepath.Join(base, "claude"), filepath.Join(m.Root, "config")} {
						if _, err := os.Stat(home); os.IsNotExist(err) {
							continue
						} else if err != nil {
							t.Fatal(err)
						}
						// Source changes must not alter any installed home or saved state.
						assertSnapshotContains(t, before, installationSnapshot(t, home))
					}
				}
				intent := install.Refresh
				if generation == 0 {
					intent = install.Configure
				}
				saved := session.CloneSettings(m.Saved)
				m = previewAction(t, m, intent)
				review := strings.Join(operationLines(m), "\n")
				if strings.Contains(review, "Changed managed guidance") {
					t.Fatal("refresh copied linked guidance into provider files")
				}

				for _, text := range []string{marker, "SKILL.md", "references/current.txt", "Content changes"} {
					if !strings.Contains(review, text) {
						t.Fatalf("review missing %q", text)
					}
				}
				if generation == 1 {
					for _, text := range []string{"scripts/safe.sh", "file mode 0644 -> file mode 0755", "removed", "references/deleted.txt", "references/added.txt"} {
						if !strings.Contains(review, text) {
							t.Fatalf("refresh missing %q", text)
						}
					}
					if strings.Contains(strings.Join(providers, ","), "codex") && !strings.Contains(review, "agents/openai.yaml") {
						t.Fatal("adapter missing from review")
					}
					for _, cancel := range []string{"enter", "n", "backspace", "esc"} {
						snapshot := installationSnapshot(t, base)
						next, cmd := testkit.Press(m, cancel)
						m = next
						if cmd != nil || len(m.Dialogs) != 0 || installationSnapshot(t, base) != snapshot {
							t.Fatal("cancel mutated installation")
						}
						m = previewAction(t, m, intent)
					}
				}
				m = testkit.FinishDialogs(t, m)
				if generation > 0 && !reflect.DeepEqual(m.Saved, saved) {
					t.Fatal("refresh changed saved preferences")
				}
				for _, provider := range providers {
					root := filepath.Join(base, "agents/skills/agent-toolkit/python-standards")
					if provider == "claude" {
						root = filepath.Join(base, "claude/skills/python-standards")
					}
					for _, rel := range []string{"SKILL.md", "references/current.txt"} {
						data, err := os.ReadFile(filepath.Join(root, rel))
						if err != nil || !strings.Contains(string(data), marker) {
							t.Fatalf("installed marker missing: %s %v", rel, err)
						}
					}
					info, err := os.Stat(filepath.Join(root, "scripts/safe.sh"))
					mode := os.FileMode(0644)
					if generation > 0 {
						mode = 0755
					}
					if err != nil || info.Mode().Perm() != mode {
						t.Fatal("reviewed helper mode not applied")
					}
				}
			}
			m = previewAction(t, m, install.Refresh)
			if !strings.Contains(strings.Join(m.ViewLines(), "\n"), "No changes to apply") {
				t.Fatal("no-op review not labelled")
			}
		})
	}
}

func assertSnapshotContains(t *testing.T, whole, part string) {
	t.Helper()
	if !strings.Contains(whole, part) {
		t.Fatal("source edit changed installed content or saved state")
	}
}

func TestStaleReviewRequiresCorrectAction(t *testing.T) {
	for _, change := range []string{"source", "destination", "settings", "inventory"} {
		t.Run(change, func(t *testing.T) {
			m, base := testkit.Installation(t)
			m.Draft = session.NewDraft(install.Settings{
				Providers: []string{"codex"},
				ByProvider: map[string]install.ProviderSettings{
					"codex": {Requested: []string{"commit-message"}},
				},
			})
			m = testkit.SaveFixture(t, m)
			writeFixtureFile(t, filepath.Join(m.Root, ".agents/skills/productivity/commit-message/pending.txt"), []byte("pending change\n"))
			m = previewAction(t, m, install.Refresh)
			switch change {
			case "source":
				writeFixtureFile(t, filepath.Join(m.Root, ".agents/skills/productivity/commit-message/new.txt"), []byte("new\n"))
			case "destination":
				writeFixtureFile(t, filepath.Join(base, "agents/skills/agent-toolkit/commit-message/user.txt"), []byte("user\n"))
			case "settings", "inventory":
				path := filepath.Join(m.Root, "config/settings.env")
				if change == "inventory" {
					path = filepath.Join(m.Root, "config/inventory.json")
				}
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeFixtureFile(t, path, append(data, '\n'))
			}
			before := installationSnapshot(t, base)
			m, cmd := testkit.Press(m, "y")
			if cmd == nil {
				t.Fatal("no apply command")
			}
			m, followup := testkit.Complete(m, cmd)
			if followup != nil || len(m.Dialogs) != 0 || m.Err == "" || !strings.Contains(m.Notice, "Choose Save") {
				t.Fatalf("stale recovery: %s %s", m.Err, m.Notice)
			}
			if installationSnapshot(t, base) != before {
				t.Fatal("stale apply wrote files")
			}
			if change == "source" || change == "inventory" {
				m.OpenSkills(session.HomePage)
				m, cmd = testkit.Press(m, "s")
				m, _ = testkit.Complete(m, cmd)
				if m.Err != "" || m.Preview.Request.Intent != install.Configure || len(m.Dialogs) == 0 {
					t.Fatal("refresh retry did not require review")
				}
			}
		})
	}
	for _, intent := range []install.Intent{install.Configure, install.Refresh} {
		m, b := testkit.Ready(t, false)
		m = previewAction(t, m, intent)
		b.Fail = "apply"
		m, cmd := testkit.Press(m, "y")
		m, followup := testkit.Complete(m, cmd)
		if followup != nil {
			t.Fatal("failure automatically retried")
		}
		expected := map[install.Intent]string{install.Configure: "Choose Save", install.Refresh: "Choose Save"}[intent]
		if !strings.Contains(m.Notice, expected) {
			t.Fatalf("wrong recovery for %s: %s", intent, m.Notice)
		}
	}
}

func TestContentReviewControlsAndScrolling(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Width, m.Height = 30, 8
	m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}})
	m.Preview.Desired = session.CloneSettings(m.Saved)
	m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "update", Path: strings.Repeat("/long-destination", 30) + "\x1b[2J\r\u202e"}}
	for i := 0; i < 150; i++ {
		m.Preview.Changes = append(m.Preview.Changes, install.ContentChange{Provider: "codex", Name: "fixture", Path: fmt.Sprintf("resource-%03d", i), Kind: "modified", Before: &install.ContentState{Type: "file", Mode: 0644}, After: &install.ContentState{Type: "file", Mode: 0755}, Lines: []string{"- old", "+ new"}})
	}
	m.Preview.Changes[0].Path += "\x1b[2J\r\u202e"
	m.Preview.Changes[0].Lines = []string{"+ malicious\x1b]52;c;data\a\b\t"}
	m.Preview.Changes[1].Binary, m.Preview.Changes[1].Truncated = true, true
	m.Preview.Changes[1].After.Size, m.Preview.Changes[1].After.SHA256 = 42, "binary-digest"
	rendered := strings.Join(operationLines(m), "\n")
	for _, raw := range []string{"\x1b", "\r", "\a", "\b", "\t", "\u202e"} {
		if strings.Contains(rendered, raw) {
			t.Fatalf("unescaped terminal control %q", raw)
		}
	}
	for _, text := range []string{"\\x1b", "\\r", "\\u202e", "Binary content", "42 bytes, sha256 binary-digest", "Text excerpt truncated", "0644 -> file mode 0755"} {
		if !strings.Contains(rendered, text) {
			t.Fatalf("missing %q", text)
		}
	}
	items := m.ReviewItems()
	width, height := m.ViewportSize()
	ph := height
	all, _ := m.ReviewTableRows(items, width)
	covered := make([]bool, len(all))
	for {
		offset := m.ReviewScroll
		for i := offset; i < min(offset+ph, len(all)); i++ {
			covered[i] = true
		}
		next, cmd := testkit.Press(m, "pgdown")
		if cmd != nil {
			t.Fatal("scroll triggered an action")
		}
		if next.ReviewScroll == offset {
			break
		}
		m = next
	}
	for i, seen := range covered {
		if !seen {
			t.Fatalf("review row %d unreachable", i)
		}
	}
	for m.ReviewScroll > 0 {
		m, _ = testkit.Press(m, "pgup")
	}
	if !strings.Contains(m.PageShortcuts(), "PgUp/PgDn") {
		t.Fatal("missing scroll controls")
	}
	// The original review collection and plan keep the source bytes unchanged.
	if !strings.Contains(m.Preview.Changes[0].Lines[0], "\x1b") {
		t.Fatal("display escaping altered review data")
	}
}

func TestReviewListsItemsAndAppliesOnce(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Width, m.Height = 160, 35
	m.Preview.Desired = session.CloneSettings(m.Saved)
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("skill-%03d", i)
		m.Preview.Operations = append(m.Preview.Operations, install.Operation{Provider: "codex", Action: "install", Name: name, Path: "/skills/" + name})
		m.Preview.Changes = append(m.Preview.Changes, install.ContentChange{Provider: "codex", Name: name, Path: "/skills/" + name, Lines: []string{"+ detailed guidance text"}})
	}
	m.OutputPathsToCreate = []string{"/tmp/output"}
	m.SetReviewDialogs(m.Confirmations())
	before := m.View().Content
	for _, text := range []string{"101 to install", "skill-000", "/skills/skill-000", "Apply? [y/N]"} {
		if !strings.Contains(ansi.Strip(before), text) {
			t.Fatalf("review hides %q", text)
		}
	}
	m, cmd := testkit.Press(m, "v")
	if cmd != nil || m.View().Content != before || len(b.Calls) != 0 {
		t.Fatal("obsolete toggle changed review")
	}
	m, _ = testkit.Press(m, "down")
	if m.ReviewIndex != 1 || m.ReviewScroll != 0 {
		t.Fatal("arrow key did not select next item")
	}
	m, cmd = testkit.Press(m, "y")
	if cmd == nil || len(m.Dialogs) != 0 || !m.Working() {
		t.Fatal("apply did not start immediately")
	}
	m, _ = testkit.Complete(m, cmd)
	if strings.Join(b.Calls, ",") != "apply" {
		t.Fatal(b.Calls)
	}
}

func operationLines(m app.Model) []string {
	lines := []string{"Proposed changes:"}
	for _, op := range m.Preview.Operations {
		if op.Action != "keep" {
			lines = append(lines, render.TerminalText(op.Provider+": "+op.Action+" "+op.Name), "  "+render.TerminalText(op.Path))
		}
	}
	// Saved preferences can contain untrusted paths as well as resource text.
	for i := range lines {
		lines[i] = render.TerminalText(lines[i])
	}
	lines = append(lines, contentReviewLines(m.Preview.Changes)...)
	return lines
}

func contentReviewLines(changes []install.ContentChange) []string {
	if len(changes) == 0 {
		return []string{"Installed content: unchanged."}
	}
	lines := []string{"Content changes (guidance shows managed blocks only):"}
	provider, name := "", ""
	for _, change := range changes {
		if change.Provider != provider || change.Name != name {
			provider, name = change.Provider, change.Name
			lines = append(lines, render.TerminalText(provider+" / "+name))
		}
		lines = append(lines, "  "+render.TerminalText(change.Kind+" "+change.Path), "    "+reviewMode(change.Before)+" -> "+reviewMode(change.After))
		if change.Binary {
			lines = append(lines, "    Binary content:", "    before: "+reviewBytes(change.Before), "    after:  "+reviewBytes(change.After))
		}
		for _, line := range change.Lines {
			lines = append(lines, "    "+render.TerminalText(line))
		}
		if change.Truncated {
			lines = append(lines, "    [Text excerpt truncated: limited to 100 lines / 8192 bytes; path and modes retained.]")
		}
	}
	return lines
}

func reviewMode(state *install.ContentState) string {
	if state == nil {
		return "absent"
	}
	return fmt.Sprintf("%s mode %04o", state.Type, state.Mode)
}

func reviewBytes(state *install.ContentState) string {
	if state == nil {
		return "absent"
	}
	if state.Type == "directory" {
		return "directory"
	}
	return fmt.Sprintf("%d bytes, sha256 %s", state.Size, state.SHA256)
}

func writeFixtureFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func installationSnapshot(t *testing.T, root string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(&out, "%s %s\n", path, info.Mode())
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			fmt.Fprintln(&out, link)
		} else if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&out, "%x\n", sha256.Sum256(data))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}
