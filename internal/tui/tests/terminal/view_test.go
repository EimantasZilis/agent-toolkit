package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestQuitPromptOverlaysScreenAndCancels(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Width, m.Height = 100, 30
	m.Catalog, m.Page = testkit.SelectionCatalog(), 1
	m.Draft.Concise = true
	before := m.View().Content
	m, cmd := testkit.Press(m, "q")
	if cmd != nil || m.Overlay != session.UnsavedOverlayKind {
		t.Fatal("quit did not open the unsaved dialog")
	}
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	boxTop, boxBottom := -1, -1
	for i, line := range lines {
		if strings.HasPrefix(ansi.Cut(line, 14, 86), "┌") {
			boxTop = i
		}
		if strings.HasPrefix(ansi.Cut(line, 14, 86), "└") {
			boxBottom = i
		}
	}
	if boxTop < 1 || boxBottom <= boxTop || boxTop != (m.Height-(boxBottom-boxTop+1))/2 {
		t.Fatal("quit dialog is not centered in a separate bordered box")
	}
	if !strings.Contains(lines[1], "agent-toolkit") || !strings.Contains(strings.Join(lines, "\n"), "Unsaved changes") {
		t.Fatal("dialog or underlying screen is missing")
	}
	for _, key := range []string{"down", "pgdown", "enter", "backspace", "n"} {
		m, cmd = testkit.Press(m, key)
		if cmd != nil || m.Overlay != session.UnsavedOverlayKind {
			t.Fatal("underlying controls handled input while dialog was open")
		}
	}
	m, cmd = testkit.Press(m, "esc")
	if cmd != nil || m.Overlay == session.UnsavedOverlayKind || m.View().Content != before || len(b.Calls) != 0 {
		t.Fatal("cancel did not restore the unchanged screen without I/O")
	}
}

func TestQuitPromptFitsSmallTerminals(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.SetOverlayFlag(session.UnsavedOverlayKind, true)
	for _, size := range [][2]int{{80, 24}, {30, 8}, {12, 6}, {5, 6}, {4, 5}, {1, 1}} {
		m.Width, m.Height = size[0], size[1]
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) > m.Height {
			t.Fatalf("dialog exceeds terminal height at %v", size)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > m.Width {
				t.Fatalf("dialog exceeds terminal width at %v", size)
			}
		}
	}
}

func TestWorkspaceTabsPreserveDraftAndFocus(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Catalog = testkit.SelectionCatalog()
	m.Page, m.Cursor = 1, 2
	m.Draft.Concise = true
	m, cmd := testkit.Press(m, "tab")
	if cmd != nil || m.Page != 1 || m.Overlay == session.UnsavedOverlayKind {
		t.Fatal("tab prompted or performed I/O")
	}
	m, _ = testkit.Press(m, "shift+tab")
	if m.Page != 1 || m.Cursor != 2 || !m.Draft.Concise || len(b.Calls) != 0 {
		t.Fatal("tab lost draft or focus")
	}
	m, _ = testkit.Press(m, "4")
	if m.Page != 1 {
		t.Fatal("removed global shortcut changed screen")
	}
}

func TestWorkspaceFitsAndKeepsActionsVisible(t *testing.T) {
	for _, size := range [][2]int{{24, 14}, {80, 24}, {109, 24}, {110, 24}, {120, 35}, {149, 24}, {150, 24}, {180, 35}, {40, 12}} {
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height, m.Page = size[0], size[1], 1
		m.Catalog = testkit.SelectionCatalog()
		for _, skill := range m.Catalog {
			m.Expanded[skill.Category] = true
		}
		m.Cursor = len(m.SkillRows()) - 1
		for _, review := range []bool{false, true} {
			if review {
				m.SetReviewDialogs([]session.Dialog{{Text: "Apply the reviewed changes? [y/N]"}})
				m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "install"}}
			}
			content := ansi.Strip(m.View().Content)
			rows := strings.Split(content, "\n")
			if len(rows) > m.Height {
				t.Fatalf("height overflow at %v", size)
			}
			for _, row := range rows {
				if ansi.StringWidth(row) > m.Width {
					t.Fatalf("width overflow at %v: %s", size, row)
				}
				if strings.Count(row, "[y/N]") > 1 {
					t.Fatalf("duplicate confirmation choices at %v: %s", size, row)
				}
			}
			if m.Width >= 36 && !strings.Contains(content, "agent-toolkit: ") {
				t.Fatal("header disappeared")
			}
			if review && !strings.Contains(content, "[y/N]") {
				t.Fatal("confirmation disappeared")
			}
			if review && strings.Count(content, "[y/N]") != 1 {
				t.Fatal("confirmation appears in both the body and footer")
			}
		}
	}
}

func TestOverviewUsesSingleColumn(t *testing.T) {
	for _, providers := range [][]string{{"codex"}, {"codex", "claude"}} {
		for _, width := range []int{40, 80, 110, 160, 240} {
			m, _ := testkit.Ready(t, false)
			m.Width, m.Height, m.Page = width, 40, session.ManagementPage
			m.Status.Observed = map[string][]string{}
			for _, id := range providers {
				m.Status.Observed[id] = []string{"commit-message"}
			}
			rows := m.BodyRows(width - 4)
			body := ansi.Strip(strings.Join(rows, "\n"))
			if strings.Contains(body, "│") {
				t.Fatalf("overview contains a column separator at width %d: %s", width, body)
			}
			for _, id := range providers {
				if !strings.Contains(body, labels.Provider(id)) {
					t.Fatalf("provider %s missing at width %d", id, width)
				}
			}
			for _, line := range strings.Split(m.View().Content, "\n") {
				if ansi.StringWidth(line) > width {
					t.Fatalf("column exceeds width %d: %q", width, line)
				}
			}
		}
	}
}

func TestOverviewWrapsPathsAndKeepsFocusedActionVisible(t *testing.T) {
	for _, width := range []int{24, 40, 80, 240} {
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height, m.Page = width, 32, session.ManagementPage
		m.Status.Observed = map[string][]string{"codex": {"commit-message"}, "claude": {"commit-message"}}
		m.SettingsDetails = true
		m.Root = "/checkout/" + strings.Repeat("long-directory/", 20) + "\x1b[31m"
		m.Saved.Output = "/artifacts/" + strings.Repeat("output/", 20)
		for cursor, action := range m.ManagementActions() {
			m.Cursor = cursor
			content := m.View().Content
			rows := strings.Split(content, "\n")
			if len(rows) > m.Height {
				t.Fatalf("overview exceeds height at width %d", width)
			}
			for _, row := range rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("overview exceeds width %d: %q", width, row)
				}
			}
			if !strings.Contains(ansi.Strip(strings.Join(m.BodyRows(width-4), "")), "> "+action) {
				t.Fatalf("focused action %q truncated at width %d", action, width)
			}
			if !strings.Contains(ansi.Strip(content), "> "+ansi.Truncate(action, width-6, "")) {
				t.Fatalf("focused action %q hidden at width %d", action, width)
			}
		}
		body := ansi.Strip(strings.Join(m.BodyRows(width-4), "\n"))
		if !strings.Contains(strings.ReplaceAll(body, "\n", ""), `\x1b[31m`) {
			t.Fatal("source path control sequence was not shown as escaped text")
		}
	}
}

func TestSharedPresentationFitsEveryScreen(t *testing.T) {
	for _, size := range [][2]int{{24, 12}, {80, 24}, {120, 35}} {
		for _, screen := range []string{"providers", "skills", "storage", "guidance", "setup", "help", "review", "conflict", "unsaved", "loading"} {
			t.Run(fmt.Sprintf("%s/%dx%d", screen, size[0], size[1]), func(t *testing.T) {
				m, _ := testkit.Ready(t, false)
				m.Width, m.Height = size[0], size[1]
				m.Catalog = testkit.SelectionCatalog()
				m.GlobalOutput, m.OutputPath = true, "/tmp/artifacts/日本語/long-output-directory"
				switch screen {
				case "skills":
					m.Page = 1
				case "storage":
					m.Page, m.Cursor, m.EditingPath = 2, 2, true
				case "guidance":
					m.Page, m.Cursor = 2, len(m.StorageRows())
				case "setup":
					m.Page, m.Wizard = 3, true
				case "help":
					m.SetOverlayFlag(session.HelpOverlay, true)
				case "review":
					m.SetReviewDialogs([]session.Dialog{{Text: "Apply changes? [y/N]"}})
					m.Preview.Operations = []install.Operation{{Provider: "codex", Name: "fixture", Action: "install"}}
				case "conflict":
					m.Err = "Conflicting path: /tmp/managed-skill"
					m.SetOverlayFlag(session.ConflictOverlay, true)
				case "unsaved":
					m.SetOverlayFlag(session.UnsavedOverlayKind, true)
				case "loading":
					m.Loaded = false
				}
				content := m.View().Content
				if len(strings.Split(content, "\n")) > m.Height {
					t.Fatal("screen exceeds terminal height")
				}
				for _, row := range strings.Split(content, "\n") {
					if ansi.StringWidth(row) > m.Width {
						t.Fatalf("screen exceeds terminal width: %q", row)
					}
				}
				if screen == "providers" || screen == "storage" || screen == "guidance" {
					body := m.BodyRows(size[0] - 4)
					if !strings.Contains(ansi.Strip(body[0]), "─") || body[0] == ansi.Strip(body[0]) {
						t.Fatal("page heading lacks shared divider and emphasis")
					}
				}
			})
		}
	}
}

func TestSkillDescriptionFollowsFocus(t *testing.T) {
	c, err := catalog.Load(testkit.SourceRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{80, 110, 120, 150, 180, 240} {
		m, _ := testkit.Ready(t, false)
		m.Width, m.Height, m.Page = width, 35, 1
		m.Catalog = skills.FromCatalog(c)
		for _, item := range m.Catalog {
			m.Expanded[item.Category] = true
		}
		for _, name := range []string{"commit-message", "ticket-to-plan"} {
			for i, row := range m.SkillRows() {
				if row.Name == name {
					m.Cursor = i
				}
			}
			item, err := c.Lookup(name)
			if err != nil {
				t.Fatal(err)
			}
			content := ansi.Strip(m.View().Content)
			phrase := strings.Join(strings.Fields(item.Description)[:2], " ")
			if !strings.Contains(content, name) || !strings.Contains(content, "Description") || !strings.Contains(content, phrase) {
				t.Fatalf("description for %s missing at width %d", name, width)
			}
		}
		if width >= 110 && strings.Count(strings.Split(ansi.Strip(m.View().Content), "\n")[3], "│") != 3 {
			t.Fatal("Skills view must include a description column")
		}
		for i, row := range m.SkillRows() {
			if row.Name == "" {
				m.Cursor = i
				break
			}
		}
		if strings.Contains(m.Shortcuts(), "D Description") {
			t.Fatal("category focus advertises an unavailable description")
		}
	}
}

func TestSkillDescriptionEscapesControlsAndHandlesMissingMetadata(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Catalog, m.Page, m.Width, m.Height = testkit.SelectionCatalog(), 1, 180, 35
	for _, item := range m.Catalog {
		m.Expanded[item.Category] = true
	}
	for i, row := range m.SkillRows() {
		if row.Name == "ticket-to-plan" {
			m.Cursor = i
		}
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "No description available.") {
		t.Fatal("missing description has no fallback")
	}
	m.Catalog[0].Description = "Text with \x1b[31m control."
	if !strings.Contains(ansi.Strip(m.View().Content), `\x1b[31m`) {
		t.Fatal("description interpreted a terminal control")
	}
	m.Catalog[0].Description = strings.Repeat("説明 long description with words. ", 100)
	for _, width := range []int{40, 80, 110, 150, 180} {
		m.Width, m.Height = width, 24
		content := m.View().Content
		if !strings.Contains(ansi.Strip(content), "説明") {
			t.Fatalf("description missing at width %d", width)
		}
		for _, row := range strings.Split(content, "\n") {
			if ansi.StringWidth(row) > width {
				t.Fatalf("long description exceeds width %d", width)
			}
		}
		if strings.Contains(ansi.Strip(content), "Selection:") || strings.Contains(ansi.Strip(content), "No required helpers") {
			t.Fatalf("removed details panel is visible at width %d", width)
		}
	}
}
