package tui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSkillListLayoutStaysFixedWhileBrowsing(t *testing.T) {
	for _, mode := range []string{"installation", "setup", "scoped", "workflow"} {
		for _, size := range [][2]int{{20, 8}, {40, 14}, {80, 24}, {109, 24}, {110, 14}, {120, 24}, {180, 40}} {
			t.Run(fmt.Sprintf("%s/%dx%d", mode, size[0], size[1]), func(t *testing.T) {
				m, _ := workflowModel(t)
				m.width, m.height, m.page = size[0], size[1], 1
				m.draft.Providers = []string{"codex", "claude"}
				switch mode {
				case "setup":
					m.wizard = true
				case "scoped":
					m.skillScope = []string{"ticket-to-plan", "plan-review"}
				case "workflow":
					m.workflowSetup = true
					m.workflowTargets = m.enabledProviders()
					m.skillScope = m.workflowSkills()
				}
				for _, item := range m.catalog.Skills {
					m.expanded[item.Category] = true
				}

				width, height := m.viewportSize()
				frame := func() []string {
					var rules []string
					lines := strings.Split(ansi.Strip(m.View().Content), "\n")
					if len(lines) != m.height {
						t.Fatalf("view height = %d, want %d", len(lines), m.height)
					}
					for i, line := range lines {
						if ansi.StringWidth(line) != m.width {
							t.Fatalf("row %d width = %d, want %d", i, ansi.StringWidth(line), m.width)
						}
						if strings.HasPrefix(line, "├") {
							rules = append(rules, fmt.Sprintf("%d:%s", i, line))
						}
					}
					return rules
				}
				wantFrame := frame()
				checkLayout := func() {
					t.Helper()
					if w, h := m.viewportSize(); w != width || h != height {
						t.Fatalf("cursor %d changed viewport from %dx%d to %dx%d", m.cursor, width, height, w, h)
					}
					if got := frame(); !reflect.DeepEqual(got, wantFrame) {
						t.Fatalf("cursor %d moved pane dividers: %v, want %v", m.cursor, got, wantFrame)
					}

				}
				seen := map[string]bool{}
				for cursor, row := range m.skillRows() {
					kind := "bulk"
					if row.category != "" {
						kind = "category"
					} else if row.name != "" {
						kind = "skill"
					}
					key := row.provider + "/" + kind
					if seen[key] {
						continue
					}
					seen[key] = true
					m.cursor = cursor
					checkLayout()
				}
				// Active filters reserve bottom rows; selection changes still preserve the list layout.
				m.searches = map[string]string{}
				for _, id := range m.enabledProviders() {
					m.searches[id] = "no-skill-matches-this-query"
				}
				m.cursor = 0
				width, height = m.viewportSize()
				wantFrame = frame()
				checkLayout()
				m.searches[m.enabledProviders()[0]] = "plan"
				checkLayout()
			})
		}
	}
}

func TestSkillListUsesNeutralFrame(t *testing.T) {
	for _, workflow := range []bool{false, true} {
		for _, size := range [][2]int{{80, 24}, {110, 14}, {120, 24}, {180, 40}, {240, 40}} {
			t.Run(fmt.Sprintf("workflow=%t/%dx%d", workflow, size[0], size[1]), func(t *testing.T) {
				m, _ := workflowModel(t)
				m.width, m.height, m.page = size[0], size[1], 1
				if workflow {
					m.workflowSetup = true
					m.workflowTargets = m.enabledProviders()
					m.skillScope = m.workflowSkills()
				}
				for _, item := range m.catalog.Skills {
					m.expanded[item.Category] = true
				}
				for i, row := range m.skillRows() {
					if row.name != "" {
						m.cursor = i
						break
					}
				}
				content := m.View().Content
				plain := ansi.Strip(content)
				if strings.ContainsAny(plain, "┏┓┗┛┳┻━┃") {
					t.Fatal("read-only preview has a heavy active-pane outline")
				}
				if !strings.Contains(plain, "> ") {
					t.Fatal("selected-item focus is missing")
				}
				lines := strings.Split(content, "\n")
				if len(lines) != m.height {
					t.Fatalf("view height = %d, want %d", len(lines), m.height)
				}
				for _, line := range lines {
					if ansi.StringWidth(line) != m.width {
						t.Fatalf("view row width = %d, want %d", ansi.StringWidth(line), m.width)
					}
				}
				for _, index := range []int{2, m.height - 4} {
					edge := ansi.Strip(lines[index])
					if lines[index] != m.style(edge, "muted") || !strings.HasPrefix(edge, "├─") || !strings.HasSuffix(edge, "─┤") {
						t.Fatalf("pane edge does not match the muted outer frame: %q", lines[index])
					}
				}
				if strings.ContainsAny(plain, "┬┴") {
					t.Fatal("Skills view retains a description divider")
				}
			})
		}
	}
}
