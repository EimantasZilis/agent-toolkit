package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSettingsGroupingAndFocus(t *testing.T) {
	for _, providers := range [][]string{nil, {"codex"}, {"codex", "claude"}} {
		for _, external := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/external=%t", providers, external), func(t *testing.T) {
				m, _ := readyModel(t, false)
				m.page = 2
				m.draft.Providers = providers
				m.draft.SharedStorage = true
				m.globalOutput = external
				m.outputPath = "/tmp/artifacts/a-long-output-directory"
				text := strings.Join(m.settingsLines(), "\n")
				storage, guidance := strings.Index(text, "Markdown storage"), strings.Index(text, "Global settings")
				if storage < 0 || guidance <= storage || strings.Contains(text, "Other settings") {
					t.Fatal(text)
				}
				if strings.Index(text, "Configured storage path:") > guidance {
					t.Fatal("storage controls outside storage section", text)
				}
				if len(providers) == 0 && !strings.Contains(text, "Add an agent") {
					t.Fatal("missing empty guidance message", text)
				}
				for _, id := range providers {
					if strings.Index(text, "  "+providerName(id)+"\n") < guidance {
						t.Fatal("provider outside guidance section", text)
					}
				}
				for _, size := range [][2]int{{80, 24}, {120, 35}} {
					m.width, m.height = size[0], size[1]
					for i, r := range m.globalSettingsRows() {
						m.cursor = i
						lines := m.settingsLines()
						var selected []string
						for _, line := range lines {
							if strings.HasPrefix(line, "> ") {
								selected = append(selected, line)
							}
						}
						if len(selected) != 1 {
							t.Fatalf("row %v: selections %v", r, selected)
						}
						visible := ansi.Strip(m.View().Content)
						if !strings.Contains(visible, "> ") {
							t.Fatalf("focus hidden for %v: %s", r, visible)
						}
						if r.provider != "" {
							name := map[string]string{"guidance": "Coding guidance", "documentation": "Documentation guidance", "concise": "Concise replies"}[r.kind]
							if !strings.Contains(selected[0], name) {
								t.Fatalf("wrong row for %v: %s", r, selected[0])
							}
						}
					}
				}
				heading := ansi.Strip(m.renderContent([]contentBlock{heading("Global settings")}, 76, "").rows[0])
				provider := ansi.Strip(m.renderContent([]contentBlock{{kind: valueBlock, text: "Codex", indent: 2}}, 76, "").rows[0])
				if !strings.Contains(heading, "─") || strings.Contains(provider, "─") || provider != "  Codex" {
					t.Fatalf("incorrect hierarchy: %q / %q", heading, provider)
				}
			})
		}
	}
}

func TestGuidanceTableLayout(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page, m.settingsGroup = 2, "guidance"
	m.draft.Providers = []string{"codex", "claude"}
	for _, size := range [][2]int{{40, 20}, {80, 24}, {120, 35}} {
		m.width, m.height = size[0], size[1]
		width := m.width - 4
		for cursor := range m.globalSettingsRows() {
			m.cursor = cursor
			rows := m.bodyRows(width)
			text := ansi.Strip(strings.Join(rows, "\n"))
			for _, removed := range []string{"Installed guidance:", "Turning off Concise replies", "Setting", "Description", "Markdown output instructions"} {
				if strings.Contains(text, removed) {
					t.Fatalf("unexpected %q: %s", removed, text)
				}
			}
			if width >= 54 {
				for _, label := range []string{"Coding guidance", "Documentation guidance", "Concise replies"} {
					found := 0
					for _, line := range rows {
						line = ansi.Strip(line)
						if strings.Contains(line, label) {
							if len(line) <= 32 || line[32] == ' ' {
								t.Fatalf("missing aligned description for %q: %q", label, line)
							}
							found++
						}
					}
					if found != 2 {
						t.Fatalf("expected %q for both agents: %s", label, text)
					}
				}
			}
			for _, line := range rows {
				if ansi.StringWidth(line) > width {
					t.Fatalf("width %d overflow: %q", width, line)
				}
			}
			if !strings.Contains(ansi.Strip(m.View().Content), "> ") {
				t.Fatalf("width %d hides selected setting %d", m.width, cursor)
			}
		}
	}
}

func TestStorageTableLayout(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page, m.settingsGroup = 2, "storage"
	m.draft.SharedStorage = true
	m.outputPath = "/tmp/artifacts/a-long-output-directory"
	for _, external := range []bool{false, true} {
		m.globalOutput = external
		for _, size := range [][2]int{{40, 20}, {80, 24}, {120, 35}} {
			m.width, m.height = size[0], size[1]
			width := max(1, m.width-4)
			for cursor := range m.storageRows() {
				m.cursor = cursor
				rows := m.bodyRows(width)
				text := ansi.Strip(strings.Join(rows, "\n"))
				if strings.Count(text, "Markdown storage") != 1 || strings.Contains(text, "Global settings") || strings.Contains(text, "\t") {
					t.Fatalf("unexpected heading or raw table delimiter: %s", text)
				}
				for _, line := range rows {
					if ansi.StringWidth(line) > width {
						t.Fatalf("width %d overflow: %q", width, line)
					}
				}
				if external {
					externalColumn, pathColumn := -1, -1
					for _, line := range rows {
						plain := ansi.Strip(line)
						if column := strings.Index(plain, "External path"); column >= 0 {
							externalColumn = column
						}
						if column := strings.Index(plain, "Path:"); column >= 0 {
							pathColumn = column
						}
					}
					if externalColumn < 0 || pathColumn != externalColumn {
						t.Fatalf("path label is not aligned with external label: %s", text)
					}
				}
				if width >= 54 {
					for _, label := range []string{"Local repo", "External path", "Path:"} {
						if label == "Path:" && !external {
							continue
						}
						found := false
						for _, line := range rows {
							plain := ansi.Strip(line)
							if strings.Contains(plain, label) {
								found = true
								if len(plain) <= 32 || plain[32] == ' ' {
									t.Fatalf("missing aligned value for %q: %q", label, plain)
								}
							}
						}
						if !found {
							t.Fatalf("missing %q: %s", label, text)
						}
					}
				}
				if !strings.Contains(ansi.Strip(m.View().Content), "> ") {
					t.Fatalf("width %d hides selected storage row %d", m.width, cursor)
				}
			}
		}
	}
}
