package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/charmbracelet/x/ansi"
)

func TestQuitPromptOverlaysScreenAndCancels(t *testing.T) {
	m, b := readyModel(t, false)
	m.width, m.height = 100, 30
	m.catalog, m.page = selectionCatalog(), 1
	m.draft.Concise = true
	before := m.View().Content
	m, cmd := press(m, "q")
	if cmd != nil || m.overlay != unsavedOverlayKind {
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
	if boxTop < 1 || boxBottom <= boxTop || boxTop != (m.height-(boxBottom-boxTop+1))/2 {
		t.Fatal("quit dialog is not centered in a separate bordered box")
	}
	if !strings.Contains(lines[1], "agent-toolkit") || !strings.Contains(strings.Join(lines, "\n"), "Unsaved changes") {
		t.Fatal("dialog or underlying screen is missing")
	}
	for _, key := range []string{"down", "pgdown", "enter", "backspace", "n"} {
		m, cmd = press(m, key)
		if cmd != nil || m.overlay != unsavedOverlayKind {
			t.Fatal("underlying controls handled input while dialog was open")
		}
	}
	m, cmd = press(m, "esc")
	if cmd != nil || m.overlay == unsavedOverlayKind || m.View().Content != before || len(b.calls) != 0 {
		t.Fatal("cancel did not restore the unchanged screen without I/O")
	}
}

func TestQuitPromptFitsSmallTerminals(t *testing.T) {
	m, _ := readyModel(t, false)
	m.setOverlayFlag(unsavedOverlayKind, true)
	for _, size := range [][2]int{{80, 24}, {30, 8}, {12, 6}, {5, 6}, {4, 5}, {1, 1}} {
		m.width, m.height = size[0], size[1]
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) > m.height {
			t.Fatalf("dialog exceeds terminal height at %v", size)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > m.width {
				t.Fatalf("dialog exceeds terminal width at %v", size)
			}
		}
	}
}

func TestWorkspaceTabsPreserveDraftAndFocus(t *testing.T) {
	m, b := readyModel(t, false)
	m.catalog = selectionCatalog()
	m.page, m.cursor = 1, 2
	m.draft.Concise = true
	m, cmd := press(m, "tab")
	if cmd != nil || m.page != 1 || m.overlay == unsavedOverlayKind {
		t.Fatal("tab prompted or performed I/O")
	}
	m, _ = press(m, "shift+tab")
	if m.page != 1 || m.cursor != 2 || !m.draft.Concise || len(b.calls) != 0 {
		t.Fatal("tab lost draft or focus")
	}
	m, _ = press(m, "4")
	if m.page != 1 {
		t.Fatal("removed global shortcut changed screen")
	}
}

func TestWorkspaceFitsAndKeepsActionsVisible(t *testing.T) {
	for _, size := range [][2]int{{24, 14}, {80, 24}, {109, 24}, {110, 24}, {120, 35}, {149, 24}, {150, 24}, {180, 35}, {40, 12}} {
		m, _ := readyModel(t, false)
		m.width, m.height, m.page = size[0], size[1], 1
		m.catalog = selectionCatalog()
		for _, skill := range m.catalog.Skills {
			m.expanded[skill.Category] = true
		}
		m.cursor = len(m.skillRows()) - 1
		for _, review := range []bool{false, true} {
			if review {
				m.setReviewDialogs([]dialog{{"Apply the reviewed changes? [y/N]"}})
				m.preview.Operations = []operation{{Provider: "codex", Name: "fixture", Action: "install"}}
			}
			content := ansi.Strip(m.View().Content)
			rows := strings.Split(content, "\n")
			if len(rows) > m.height {
				t.Fatalf("height overflow at %v", size)
			}
			for _, row := range rows {
				if ansi.StringWidth(row) > m.width {
					t.Fatalf("width overflow at %v: %s", size, row)
				}
				if strings.Count(row, "[y/N]") > 1 {
					t.Fatalf("duplicate confirmation choices at %v: %s", size, row)
				}
			}
			if m.width >= 36 && !strings.Contains(content, "agent-toolkit: ") {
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
			m, _ := readyModel(t, false)
			m.width, m.height, m.page = width, 40, managementPage
			m.status.Observed = map[string][]string{}
			for _, id := range providers {
				m.status.Observed[id] = []string{"commit-message"}
			}
			rows := m.bodyRows(width - 4)
			body := ansi.Strip(strings.Join(rows, "\n"))
			if strings.Contains(body, "│") {
				t.Fatalf("overview contains a column separator at width %d: %s", width, body)
			}
			for _, id := range providers {
				if !strings.Contains(body, providerName(id)) {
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
		m, _ := readyModel(t, false)
		m.width, m.height, m.page = width, 32, managementPage
		m.status.Observed = map[string][]string{"codex": {"commit-message"}, "claude": {"commit-message"}}
		m.settingsDetails = true
		m.root = "/checkout/" + strings.Repeat("long-directory/", 20) + "\x1b[31m"
		m.saved.Output = "/artifacts/" + strings.Repeat("output/", 20)
		for cursor, action := range m.managementActions() {
			m.cursor = cursor
			content := m.View().Content
			rows := strings.Split(content, "\n")
			if len(rows) > m.height {
				t.Fatalf("overview exceeds height at width %d", width)
			}
			for _, row := range rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("overview exceeds width %d: %q", width, row)
				}
			}
			if !strings.Contains(ansi.Strip(strings.Join(m.bodyRows(width-4), "")), "> "+action) {
				t.Fatalf("focused action %q truncated at width %d", action, width)
			}
			if !strings.Contains(ansi.Strip(content), "> "+ansi.Truncate(action, width-6, "")) {
				t.Fatalf("focused action %q hidden at width %d", action, width)
			}
		}
		body := ansi.Strip(strings.Join(m.bodyRows(width-4), "\n"))
		if !strings.Contains(strings.ReplaceAll(body, "\n", ""), `\x1b[31m`) {
			t.Fatal("source path control sequence was not shown as escaped text")
		}
	}
}

func TestSharedPresentationFitsEveryScreen(t *testing.T) {
	for _, size := range [][2]int{{24, 12}, {80, 24}, {120, 35}} {
		for _, screen := range []string{"providers", "skills", "storage", "guidance", "setup", "help", "review", "conflict", "unsaved", "loading"} {
			t.Run(fmt.Sprintf("%s/%dx%d", screen, size[0], size[1]), func(t *testing.T) {
				m, _ := readyModel(t, false)
				m.width, m.height = size[0], size[1]
				m.catalog = selectionCatalog()
				m.globalOutput, m.outputPath = true, "/tmp/artifacts/日本語/long-output-directory"
				switch screen {
				case "skills":
					m.page = 1
				case "storage":
					m.page, m.cursor, m.editingPath = 2, 2, true
				case "guidance":
					m.page, m.cursor = 2, len(m.storageRows())
				case "setup":
					m.page, m.wizard = 3, true
				case "help":
					m.setOverlayFlag(helpOverlay, true)
				case "review":
					m.setReviewDialogs([]dialog{{"Apply changes? [y/N]"}})
					m.preview.Operations = []operation{{Provider: "codex", Name: "fixture", Action: "install"}}
				case "conflict":
					m.err = "Conflicting path: /tmp/managed-skill"
					m.setOverlayFlag(conflictOverlay, true)
				case "unsaved":
					m.setOverlayFlag(unsavedOverlayKind, true)
				case "loading":
					m.loaded = false
				}
				content := m.View().Content
				if len(strings.Split(content, "\n")) > m.height {
					t.Fatal("screen exceeds terminal height")
				}
				for _, row := range strings.Split(content, "\n") {
					if ansi.StringWidth(row) > m.width {
						t.Fatalf("screen exceeds terminal width: %q", row)
					}
				}
				if screen == "providers" || screen == "storage" || screen == "guidance" {
					body := m.bodyRows(size[0] - 4)
					if !strings.Contains(ansi.Strip(body[0]), "─") || body[0] == ansi.Strip(body[0]) {
						t.Fatal("page heading lacks shared divider and emphasis")
					}
				}
			})
		}
	}
}

func TestSkillDescriptionFollowsFocus(t *testing.T) {
	c, err := catalog.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{80, 110, 120, 150, 180, 240} {
		m, _ := readyModel(t, false)
		m.width, m.height, m.page = width, 35, 1
		m.catalog = catalogResponse(c)
		for _, item := range m.catalog.Skills {
			m.expanded[item.Category] = true
		}
		for _, name := range []string{"commit-message", "ticket-to-plan"} {
			for i, row := range m.skillRows() {
				if row.name == name {
					m.cursor = i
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
		for i, row := range m.skillRows() {
			if row.name == "" {
				m.cursor = i
				break
			}
		}
		if strings.Contains(m.shortcuts(), "D Description") {
			t.Fatal("category focus advertises an unavailable description")
		}
	}
}

func TestSkillDescriptionEscapesControlsAndHandlesMissingMetadata(t *testing.T) {
	m, _ := readyModel(t, false)
	m.catalog, m.page, m.width, m.height = selectionCatalog(), 1, 180, 35
	for _, item := range m.catalog.Skills {
		m.expanded[item.Category] = true
	}
	for i, row := range m.skillRows() {
		if row.name == "ticket-to-plan" {
			m.cursor = i
		}
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "No description available.") {
		t.Fatal("missing description has no fallback")
	}
	m.catalog.Skills[0].Description = "Text with \x1b[31m control."
	if !strings.Contains(ansi.Strip(m.View().Content), `\x1b[31m`) {
		t.Fatal("description interpreted a terminal control")
	}
	m.catalog.Skills[0].Description = strings.Repeat("説明 long description with words. ", 100)
	for _, width := range []int{40, 80, 110, 150, 180} {
		m.width, m.height = width, 24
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
