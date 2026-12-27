package workflows_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
	"github.com/charmbracelet/x/ansi"
)

func TestWorkflowNavigation(t *testing.T) {
	for index := range testkit.FixtureContent().Guides {
		m, b := testkit.Workflow(t)
		m.Width, m.Height, m.Cursor = 80, 24, index
		draft := m.Draft.Clone()
		m, _ = testkit.Press(m, "enter")
		if !m.WorkflowOpen || m.WorkflowIndex != index {
			t.Fatal("wrong guide opened")
		}
		m, _ = testkit.Press(m, "down")
		wantStep := min(1, len(m.Guides[index].Entries())-1)
		if m.WorkflowStepIndex != wantStep || m.WorkflowScroll != 0 {
			t.Fatal("arrow did not select the next step")
		}
		m, _ = testkit.Press(m, "pgdown")
		offset := m.WorkflowScroll
		m, _ = testkit.Press(m, "?")
		m, _ = testkit.Press(m, "esc")
		if !m.WorkflowOpen || m.WorkflowScroll != offset {
			t.Fatal("help lost guide position")
		}
		m, _ = testkit.Press(m, "v")
		if !m.WorkflowOpen || m.WorkflowScroll != offset || strings.Contains(m.Shortcuts(), "examples") {
			t.Fatal("removed example toggle changed guide")
		}
		m, _ = testkit.Press(m, "esc")
		if m.WorkflowOpen || m.Cursor != index {
			t.Fatal("guide back lost list position")
		}
		if !reflect.DeepEqual(draft, m.Draft) || len(b.Calls) != 0 {
			t.Fatal("browsing changed installation")
		}
		m, _ = testkit.Press(m, "esc")
		if m.Page != session.HomePage {
			t.Fatal("list back did not open Home")
		}
	}
}

func TestWorkflowStagingAndReview(t *testing.T) {
	for index := range testkit.FixtureContent().Guides {
		m, b := testkit.Workflow(t)
		m.Saved.ByProvider["codex"] = install.ProviderSettings{Requested: []string{"concise-output"}}
		m.Draft = session.NewDraft(m.Saved)
		m.Cursor = index
		m, _ = testkit.Press(m, "enter")
		m, cmd := testkit.Press(m, "enter")
		if cmd != nil || !m.WorkflowSetup || m.Page != 1 || !slices.Equal(m.WorkflowTargets, []string{"codex"}) {
			t.Fatal("handoff must open the only installed agent's skills")
		}
		if m.Dirty() {
			t.Fatal("opening setup staged changes")
		}
		m, _ = testkit.Press(m, "a")
		for _, name := range m.WorkflowSkills() {
			if m.Selected()[name] == "" {
				t.Fatal("missing workflow requirement", name)
			}
		}
		m, cmd = testkit.Press(m, "s")
		if cmd == nil {
			t.Fatal("installation review unavailable")
		}
		m, _ = testkit.Complete(m, cmd)
		m, cmd = testkit.Press(m, "esc")
		if cmd != nil || m.Page != 1 || !m.Dirty() || len(m.Dialogs) != 0 || len(b.Calls) != 1 {
			t.Fatal("cancel lost installation draft")
		}
	}
}

func TestWorkflowAvailability(t *testing.T) {
	for _, installed := range []bool{false, true} {
		m, _ := testkit.Workflow(t)
		m.Status.Observed = map[string][]string{"codex": {}}
		if installed {
			m.Status.Observed["codex"] = m.WorkflowSkills()
		}
		text := strings.Join(m.WorkflowGuideLines(), "\n")
		if strings.Contains(text, "Status: ") {
			t.Fatal("workflow guide must omit agent status", text)
		}
		before := m.Draft.Clone()
		m, cmd := testkit.Press(m, "s")
		if cmd != nil || !slices.Equal(before.Requested, m.Draft.Requested) {
			t.Fatal("workflow review shortcut changed state")
		}
	}
}

func TestUnavailableWorkflowDoesNotPartiallyStage(t *testing.T) {
	m, b := testkit.Workflow(t)
	m.Cursor = slices.IndexFunc(m.Guides, func(w workflow.Guide) bool { return w.Name == "Implement a plan" })
	m, _ = testkit.Press(m, "enter")
	m.Catalog = slices.DeleteFunc(m.Catalog, func(s catalog.Skill) bool { return s.Name == "next-phase" })
	m, _ = testkit.Press(m, "enter")
	before := m.Draft.Clone()
	m, cmd := testkit.Press(m, "enter")
	if cmd != nil || len(b.Calls) != 0 || !slices.Equal(before.Requested, m.Draft.Requested) || !strings.Contains(m.Err, "next-phase") {
		t.Fatal("unavailable workflow partially staged or omitted error")
	}
}

func TestWorkflowContentAndLayouts(t *testing.T) {
	for _, size := range [][2]int{{4, 5}, {24, 12}, {40, 24}, {80, 18}, {80, 24}, {120, 24}, {120, 12}, {120, 5}} {
		for index := range testkit.FixtureContent().Guides {
			t.Run(fmt.Sprintf("%dx%d/%d", size[0], size[1], index), func(t *testing.T) {
				m, _ := testkit.Workflow(t)
				m.Width, m.Height, m.Cursor = size[0], size[1], index
				m.Draft.Providers = []string{"codex", "claude"}
				check := func() {
					t.Helper()
					content := ansi.Strip(m.View().Content)
					if len(strings.Split(content, "\n")) > m.Height {
						t.Fatal("height exceeded")
					}
					for _, line := range strings.Split(content, "\n") {
						if ansi.StringWidth(line) > m.Width {
							t.Fatal("width exceeded", line)
						}
					}
				}
				check()
				m, _ = testkit.Press(m, "enter")
				check()
				m, _ = testkit.Press(m, "down")
				for range 100 {
					m, _ = testkit.Press(m, "pgdown")
					check()
				}
				if m.Width >= 40 {
					width, _ := m.ViewportSize()
					previewWidth, _ := m.WorkflowPreviewSize(width, m.WorkflowGuideHeight(width, m.Height))
					rows := m.WorkflowRender(m.WorkflowGuideBlocks(), previewWidth)
					last := ""
					for i := len(rows) - 1; i >= 0; i-- {
						last = strings.TrimSpace(ansi.Strip(rows[i]))
						if last != "" {
							break
						}
					}
					if !strings.Contains(ansi.Strip(m.View().Content), last) {
						t.Fatal("guide end unreachable", last)
					}
				}
				check()
			})
		}
	}
	m, _ := testkit.Workflow(t)
	summary := strings.Join(m.WorkflowGuideLines(), "\n")
	if !strings.Contains(summary, "ticket-context [Optional]") || !strings.Contains(summary, "When: Use when") {
		t.Fatal("optional step guidance missing")
	}
	m.WorkflowIndex = slices.IndexFunc(m.Guides, func(w workflow.Guide) bool { return w.Name == "Implement a plan" })
	rows, _ := m.WorkflowStepRows(120)
	summary = strings.Join(rows, "\n")
	for _, want := range []string{"Path A: Work one unit at a time", "Path B: Complete an entire phase", "next-commit", "commit-message", "next-phase"} {
		if !strings.Contains(summary, want) {
			t.Fatal("alternative missing", want)
		}
	}
}

func TestWorkflowPagingShowsEveryPreviewRow(t *testing.T) {
	for _, size := range [][2]int{{20, 8}, {40, 14}, {80, 24}, {120, 14}} {
		for _, keys := range [][2]string{{"pgdown", "pgup"}, {"ctrl+d", "ctrl+u"}} {
			t.Run(fmt.Sprintf("%dx%d/%s", size[0], size[1], keys[0]), func(t *testing.T) {
				m, _ := testkit.Workflow(t)
				m.Width, m.Height, m.WorkflowOpen = size[0], size[1], true
				width, height := m.ViewportSize()
				width, height = m.WorkflowPreviewSize(width, m.WorkflowGuideHeight(width, height))
				rows := m.WorkflowRender(m.WorkflowGuideBlocks(), width)
				limit := max(0, len(rows)-height)
				if height <= 0 || limit == 0 {
					t.Fatal("fixture must have an overflowing preview")
				}
				for direction, key := range keys {
					seen := make([]bool, len(rows))
					for range len(rows) + 1 {
						for i := m.WorkflowScroll; i < min(len(rows), m.WorkflowScroll+height); i++ {
							seen[i] = true
						}
						if direction == 0 && m.WorkflowScroll == limit || direction == 1 && m.WorkflowScroll == 0 {
							break
						}
						before := m.WorkflowScroll
						m, _ = testkit.Press(m, key)
						if m.WorkflowScroll == before {
							t.Fatal("paging stopped before reaching the preview boundary")
						}
					}
					for i, visible := range seen {
						if !visible {
							t.Fatalf("%s skipped preview row %d: %q", key, i, rows[i])
						}
					}
				}
			})
		}
	}
}

func TestWorkflowDescriptionStyle(t *testing.T) {
	m, _ := testkit.Workflow(t)
	rows := render.Blocks(m.WorkflowNavigationBlocks(), 160, "Workflow").Rows
	for _, w := range m.Guides {
		if !strings.Contains(strings.Join(rows, "\n"), render.Style(w.Purpose, "muted")) {
			t.Fatalf("description for %q must use muted styling", w.Name)
		}
	}
	m.WorkflowOpen = true
	for index := range m.Guides {
		m.WorkflowIndex = index
		for _, width := range []int{24, 80} {
			for _, row := range m.WorkflowRender([]render.Block{render.Paragraph(m.Guides[index].Purpose)}, width) {
				if row != render.Style(ansi.Strip(row), "muted") {
					t.Fatalf("wrapped workflow description must be muted: %q", row)
				}
			}
		}
		for _, block := range m.WorkflowGuideBlocks() {
			if block.Kind != render.LabelledBlock {
				continue
			}
			for _, width := range []int{24, 80} {
				for _, row := range m.WorkflowRender([]render.Block{block}, width) {
					if strings.HasPrefix(ansi.Strip(row), " ") {
						t.Fatalf("guidance must be flush left: %q", row)
					}
					if row != render.Style(ansi.Strip(row), "muted") {
						t.Fatalf("supporting guidance must be muted: %q", row)
					}
				}
			}
		}
	}
}

func TestWorkflowStepRequirementsAndResults(t *testing.T) {
	for index := range testkit.FixtureContent().Guides {
		m, _ := testkit.Workflow(t)
		m.WorkflowIndex = index
		for selected, entry := range m.Guides[m.WorkflowIndex].Entries() {
			if strings.TrimSpace(entry.Step.When) == "" {
				t.Fatalf("missing When guidance for %s", entry.Step.Skill)
			}
			m.WorkflowStepIndex = selected
			guide := strings.Join(m.WorkflowGuideLines(), "\n")
			if strings.Contains(guide, "Details [") {
				t.Fatal("redundant details toggle remains")
			}
			wantGuidance := 0
			if selected == 0 {
				wantGuidance = 1
			}
			if strings.Count(guide, "Replace <placeholders>") != wantGuidance {
				t.Fatal("placeholder guidance must appear once near the first example")
			}
			if selected == 0 && strings.Index(guide, "Replace <placeholders>") > strings.Index(guide, "Example prompt") {
				t.Fatal("placeholder guidance must precede the first example")
			}
			for _, label := range []string{"Description: ", "Example prompt"} {
				if !strings.Contains(guide, "\n\n"+label) {
					t.Fatalf("missing spacing before %s", label)
				}
			}
			for _, label := range []string{"When: ", "Requires: "} {
				if strings.Contains(guide, "\n\n"+label) {
					t.Fatalf("unexpected blank line before %s", label)
				}
			}
			for _, label := range []string{"Description: ", "When: ", "Requires: ", "Example prompt", "> Use ", "Returns: "} {
				if strings.Count(guide, label) != 1 {
					t.Fatalf("selected step must show %q once: %s", label, guide)
				}
			}
			if strings.Index(guide, entry.Step.Prompt) > strings.Index(guide, "Returns:") {
				t.Fatal("Returns must follow the example prompt")
			}
			if !strings.Contains(guide, entry.Step.Prompt) {
				t.Fatal("wrong selected prompt")
			}
			expanded := m.WorkflowGuideLines()
			for _, line := range expanded[2:] {
				if strings.HasPrefix(line, " ") {
					t.Fatalf("section must be flush left for %s: %q", entry.Step.Skill, line)
				}
				if line != "" && line != "Example prompt" && !strings.HasPrefix(line, "> ") && !strings.HasPrefix(line, "Replace <placeholders>") {
					label, _, _ := strings.Cut(line, ":")
					if !slices.Contains([]string{"Description", "When", "Requires", "Returns", "Next"}, label) {
						t.Fatalf("guidance outside a section: %q", line)
					}
				}
			}
			if entry.Step.Next != "" {
				text := strings.Join(expanded, "\n")
				if strings.Index(text, "Returns:") > strings.Index(text, "Next:") {
					t.Fatal("result must precede follow-up guidance")
				}
			}
			if !strings.Contains(strings.Join(m.WorkflowGuideLines(), "\n"), "Returns: "+entry.Step.Returns) {
				t.Fatal("details omit result")
			}
		}
	}
}

func TestInstalledWorkflowHasNoReviewActionWithoutPendingChanges(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.Status.Observed = map[string][]string{"codex": m.WorkflowSkills()}
	m.Draft.Requested = workflow.Skills(m.Guides[m.WorkflowIndex].Steps)
	m.StoreProvider()
	m.Saved = m.DesiredSettings()
	m, _ = testkit.Press(m, "enter")
	if footer := strings.Join(m.WorkflowActionRows(80), "\n"); strings.Contains(footer, "Set up required skills") {
		t.Fatal("footer repeats the setup shortcut")
	}

	summary := strings.Join(m.WorkflowGuideLines(), "\n")
	for _, unwanted := range []string{"Status: ", "Run prompts in your agent session."} {
		if strings.Contains(summary, unwanted) {
			t.Fatalf("workflow guide contains redundant guidance %q", unwanted)
		}
	}
}

func TestWorkflowAgentPickerUsesInstalledProviders(t *testing.T) {
	for _, ids := range [][]string{nil, {"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(fmt.Sprint(ids), func(t *testing.T) {
			m, b := testkit.Workflow(t)
			m.Saved.Providers = []string{"codex", "claude"}
			m.Status.Observed = map[string][]string{}
			for _, id := range ids {
				m.Status.Observed[id] = []string{"concise-output"}
			}
			m, _ = testkit.Press(m, "enter")
			m, _ = testkit.Press(m, "enter")
			if m.Page != 0 {
				t.Fatal("multiple configured agents must show the Agents view")
			}
			before := m.Draft.Clone()
			for _, size := range [][2]int{{20, 8}, {40, 12}, {80, 24}, {160, 40}} {
				m.Width, m.Height = size[0], size[1]
				view := m.View().Content
				if len(strings.Split(view, "\n")) > m.Height {
					t.Fatal("agent picker exceeds terminal height")
				}
				for _, line := range strings.Split(view, "\n") {
					if ansi.StringWidth(line) > m.Width {
						t.Fatal("agent picker exceeds terminal width")
					}
				}
			}
			lines := strings.Join(m.PageLines(), "\n")
			for _, id := range session.ProviderIDs {
				if strings.Contains(lines, labels.Provider(id)) != slices.Contains(ids, id) {
					t.Fatalf("picker does not match installed agents: %s", lines)
				}
			}
			if strings.Contains(lines, "[x]") || strings.Contains(lines, "[ ]") || strings.Contains(m.Shortcuts(), "Tab next") {
				t.Fatal("picker still offers provider selection or Tab navigation")
			}
			m, _ = testkit.Press(m, "tab")
			if m.Page != 0 || !reflect.DeepEqual(before, m.Draft) {
				t.Fatal("Tab staged skills or left the picker")
			}
			m, _ = testkit.Press(m, "down")
			m, _ = testkit.Press(m, "enter")
			if !slices.Equal(m.Draft.Providers, before.Providers) || len(b.Calls) != 0 {
				t.Fatal("picker changed providers or performed installation I/O")
			}
			if len(ids) == 0 {
				if m.Page != 0 || !strings.Contains(lines, "Home › Skills") || m.Dirty() {
					t.Fatal("empty picker must explain how to install without changing the draft")
				}
				return
			}
			id := ids[len(ids)-1]
			if m.Page != 1 || !slices.Equal(m.WorkflowTargets, []string{id}) {
				t.Fatalf("Enter did not open %s skills", id)
			}
			for _, r := range m.SkillRows() {
				if r.Provider != id {
					t.Fatalf("opened skills for %s instead of %s", r.Provider, id)
				}
			}
			m, _ = testkit.Press(m, "shift+tab")
			if m.Page != 0 || m.Cursor != len(ids)-1 {
				t.Fatal("returning lost the selected agent")
			}
		})
	}
}

func TestWorkflowWithoutInstallationExplainsSetupPrerequisite(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.Saved = install.Settings{}
	m.Status.Observed = nil
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	if m.Wizard || m.Page != session.WorkflowsPage || !m.WorkflowOpen {
		t.Fatal("workflow browsing started setup")
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.WorkflowActionRows(100), "\n")), "Home › Set up") {
		t.Fatal("workflow did not explain the setup prerequisite")
	}
}

func TestWorkflowReadinessStaysWithSetup(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m.WorkflowOpen = true
	m.Status.Observed["codex"] = m.WorkflowSkills()
	ready := strings.Join(m.WorkflowActionRows(80), "\n")
	if !strings.Contains(ansi.Strip(ready), "Codex: All workflow skills installed") {
		t.Fatal("installed workflow must explain that all workflow skills are installed beside setup")
	}
	m.Status.Observed["codex"] = []string{"concise-output"}
	missing := ansi.Strip(strings.Join(m.WorkflowActionRows(80), "\n"))
	if !strings.Contains(missing, "skills missing") {
		t.Fatal("missing skill count must remain visible")
	}
}

func TestShortWorkflowGuideKeepsInstallationStatus(t *testing.T) {
	for _, size := range [][2]int{{80, 10}, {40, 12}, {20, 8}, {120, 10}} {
		for _, agents := range [][]string{{"codex"}, {"codex", "claude"}} {
			t.Run(fmt.Sprintf("%dx%d/%d agents", size[0], size[1], len(agents)), func(t *testing.T) {
				m, _ := testkit.Workflow(t)
				m.Saved.Providers = agents
				m.Draft = session.NewDraft(m.Saved)
				m.Width, m.Height, m.WorkflowOpen = size[0], size[1], true
				m.Status.Observed = map[string][]string{}
				for _, id := range agents {
					m.Status.Observed[id] = []string{"concise-output"}
				}
				for _, ready := range []bool{false, true} {
					for _, id := range agents {
						if ready {
							m.Status.Observed[id] = m.WorkflowSkills()
						}
					}
					for range 2 {
						view := ansi.Strip(m.View().Content)
						text := strings.Join(strings.Fields(view), " ")
						want := "missing"
						if ready {
							want = "installed"
						}
						if !strings.Contains(text, want) || !strings.Contains(view, "> ") || len(strings.Split(view, "\n")) > m.Height {
							t.Fatalf("installation status or selected step hidden:\n%s", view)
						}
						if !ready && !strings.Contains(text, "3 workflow skills missing") && !strings.Contains(text, fmt.Sprintf("%d missing", 3*len(agents))) {
							t.Fatalf("missing count hidden:\n%s", view)
						}
						m, _ = testkit.Press(m, "pgdown")
					}
				}
			})
		}
	}
}

func TestWorkflowPositionSurvivesNavigation(t *testing.T) {
	m, b := testkit.Workflow(t)
	m.Width, m.Height = 80, 24
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "pgdown")
	offset := m.WorkflowScroll
	if strings.Contains(m.Shortcuts(), "details") {
		t.Fatal("removed details shortcut remains visible")
	}
	m, _ = testkit.Press(m, "d")
	if m.WorkflowScroll != offset || !strings.Contains(strings.Join(m.WorkflowGuideLines(), "\n"), "Returns:") {
		t.Fatal("removed details key changed preview")
	}
	m, _ = testkit.Press(m, "?")
	m, _ = testkit.Press(m, "esc")
	if m.WorkflowScroll != offset {
		t.Fatal("help lost preview state")
	}
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "esc")
	if !m.WorkflowOpen || m.WorkflowScroll != offset {
		t.Fatal("setup return lost preview state")
	}
	m, _ = testkit.Press(m, "down")
	if m.WorkflowScroll != 0 || m.WorkflowStepIndex != 1 {
		t.Fatal("selection did not reset preview")
	}
	if m.Dirty() || len(b.Calls) != 0 {
		t.Fatal("browsing staged or applied changes")
	}
}

func TestWorkflowPreviewIsolationAndStablePanes(t *testing.T) {
	for _, width := range []int{40, 80, 120} {
		m, _ := testkit.Workflow(t)
		m.WorkflowOpen = true
		m.WorkflowIndex = slices.IndexFunc(m.Guides, func(w workflow.Guide) bool { return w.Name == "Implement a plan" })
		m.Width, m.Height = width, 24
		bodyWidth, bodyHeight := m.ViewportSize()
		bodyHeight = m.WorkflowGuideHeight(bodyWidth, bodyHeight)
		for index, entry := range m.Guides[m.WorkflowIndex].Entries() {
			m.WorkflowStepIndex = index
			rows := m.WorkflowCompactRows(bodyWidth, bodyHeight)
			if len(rows) != bodyHeight {
				t.Fatal("selection changed body height")
			}
			preview := strings.Join(m.WorkflowGuideLines(), "\n")
			for other, candidate := range m.Guides[m.WorkflowIndex].Entries() {
				if other != index && strings.Contains(preview, candidate.Step.Prompt) {
					t.Fatal("unselected prompt visible")
				}
			}
			if entry.Step.Skill == "next-phase" && !strings.Contains(preview, "Next: Repeat for remaining phases; commits remain local.") {
				t.Fatal("commit consequence hidden")
			}
			for _, line := range rows {
				if ansi.StringWidth(line) > bodyWidth {
					t.Fatal("pane exceeds available width")
				}
			}
		}
	}
}

// The published index and the TUI must expose the same guides and ordered skills.
func TestWorkflowDocumentationMatchesMenu(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(testkit.SourceRoot(t), "docs/usage/workflows.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "<!-- workflow-index:start -->\n" + workflow.IndexTable(testkit.CheckoutContent(t).Guides) + "<!-- workflow-index:end -->"
	if !strings.Contains(string(content), want) {
		t.Fatal("workflow index is stale: run make workflow-index")
	}
}

func TestCheckoutWorkflowMenuAndNavigation(t *testing.T) {
	m, _ := testkit.Installation(t)
	dir := filepath.Join(m.Root, ".agents", "catalog")
	writeJSON := func(name string, value any) {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}

	first := workflow.Step{Skill: "ticket-to-plan", Description: "Plan", When: "Before work", Prompt: "Use ticket-to-plan.", Requires: "Ticket", Returns: "Plan"}
	second := workflow.Step{Skill: "plan-review", Description: "Review", When: "After planning", Prompt: "Use plan-review.", Requires: "Plan", Returns: "Findings"}
	guides := []workflow.Guide{
		{Name: "Checkout planning", Purpose: "Make a plan", Steps: []workflow.Step{first}},
		{Name: "Checkout review", Purpose: "Plan and review", Steps: []workflow.Step{first, second}},
	}
	writeJSON("workflows.json", guides)
	groups := map[string]string{}
	var descriptions []map[string]string
	for _, skill := range m.Catalog {
		if _, ok := groups[skill.Category]; ok {
			continue
		}
		groups[skill.Category] = "Checkout description for " + skill.Category
		descriptions = append(descriptions, map[string]string{"name": skill.Category, "description": groups[skill.Category]})
	}
	writeJSON("groups.json", descriptions)

	m, _ = testkit.Complete(m, m.Init())
	if m.Err != "" {
		t.Fatal(m.Err)
	}
	for category, want := range groups {
		if got := m.GroupDescription(category); got != want {
			t.Fatalf("group %s: got %q, want %q", category, got, want)
		}
	}
	m.Page = session.WorkflowsPage
	menu := strings.Join(m.PageLines(), "\n")
	for i, guide := range guides {
		if !strings.Contains(menu, guide.Name) {
			t.Fatalf("menu missing %q", guide.Name)
		}
		m.Cursor = i
		m, _ = testkit.Press(m, "enter")
		m, _ = testkit.Press(m, "down")
		if !m.WorkflowOpen || m.WorkflowStepIndex != i {
			t.Fatalf("%s: Down selected step %d, want %d", guide.Name, m.WorkflowStepIndex, i)
		}
		m, _ = testkit.Press(m, "esc")
	}
}
