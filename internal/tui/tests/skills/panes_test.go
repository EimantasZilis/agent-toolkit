package skills_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestSkillListLayoutStaysFixedWhileBrowsing(t *testing.T) {
	for _, mode := range []string{"installation", "setup", "scoped", "workflow"} {
		for _, size := range [][2]int{{20, 8}, {40, 14}, {80, 24}, {109, 24}, {110, 14}, {120, 24}, {180, 40}} {
			t.Run(fmt.Sprintf("%s/%dx%d", mode, size[0], size[1]), func(t *testing.T) {
				m, _ := testkit.Workflow(t)
				m.Width, m.Height, m.Page = size[0], size[1], 1
				m.Draft.Providers = []string{"codex", "claude"}
				switch mode {
				case "setup":
					m.Wizard = true
				case "scoped":
					m.SkillScope = []string{"ticket-to-plan", "plan-review"}
				case "workflow":
					m.WorkflowSetup = true
					m.WorkflowTargets = m.EnabledProviders()
					m.SkillScope = m.WorkflowSkills()
				}
				for _, item := range m.Catalog {
					m.Expanded[item.Category] = true
				}

				width, height := m.ViewportSize()
				frame := func() []string {
					var rules []string
					lines := strings.Split(ansi.Strip(m.View().Content), "\n")
					if len(lines) != m.Height {
						t.Fatalf("view height = %d, want %d", len(lines), m.Height)
					}
					for i, line := range lines {
						if ansi.StringWidth(line) != m.Width {
							t.Fatalf("row %d width = %d, want %d", i, ansi.StringWidth(line), m.Width)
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
					if w, h := m.ViewportSize(); w != width || h != height {
						t.Fatalf("cursor %d changed viewport from %dx%d to %dx%d", m.Cursor, width, height, w, h)
					}
					if got := frame(); !reflect.DeepEqual(got, wantFrame) {
						t.Fatalf("cursor %d moved pane dividers: %v, want %v", m.Cursor, got, wantFrame)
					}

				}
				seen := map[string]bool{}
				for cursor, row := range m.SkillRows() {
					kind := "bulk"
					if row.Category != "" {
						kind = "category"
					} else if row.Name != "" {
						kind = "skill"
					}
					key := row.Provider + "/" + kind
					if seen[key] {
						continue
					}
					seen[key] = true
					m.Cursor = cursor
					checkLayout()
				}
				// Active filters reserve bottom rows; selection changes still preserve the list layout.
				m.Searches = map[string]string{}
				for _, id := range m.EnabledProviders() {
					m.Searches[id] = "no-skill-matches-this-query"
				}
				m.Cursor = 0
				width, height = m.ViewportSize()
				wantFrame = frame()
				checkLayout()
				m.Searches[m.EnabledProviders()[0]] = "plan"
				checkLayout()
			})
		}
	}
}

func TestSkillListUsesNeutralFrame(t *testing.T) {
	for _, workflow := range []bool{false, true} {
		for _, size := range [][2]int{{80, 24}, {110, 14}, {120, 24}, {180, 40}, {240, 40}} {
			t.Run(fmt.Sprintf("workflow=%t/%dx%d", workflow, size[0], size[1]), func(t *testing.T) {
				m, _ := testkit.Workflow(t)
				m.Width, m.Height, m.Page = size[0], size[1], 1
				if workflow {
					m.WorkflowSetup = true
					m.WorkflowTargets = m.EnabledProviders()
					m.SkillScope = m.WorkflowSkills()
				}
				for _, item := range m.Catalog {
					m.Expanded[item.Category] = true
				}
				for i, row := range m.SkillRows() {
					if row.Name != "" {
						m.Cursor = i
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
				if len(lines) != m.Height {
					t.Fatalf("view height = %d, want %d", len(lines), m.Height)
				}
				for _, line := range lines {
					if ansi.StringWidth(line) != m.Width {
						t.Fatalf("view row width = %d, want %d", ansi.StringWidth(line), m.Width)
					}
				}
				for _, index := range []int{2, m.Height - 4} {
					edge := ansi.Strip(lines[index])
					if lines[index] != render.Style(edge, "muted") || !strings.HasPrefix(edge, "├─") || !strings.HasSuffix(edge, "─┤") {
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
