package tui

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/charmbracelet/x/ansi"
)

func workflowModel(t *testing.T) (model, *fakeBackend) {
	t.Helper()
	m, b := readyModel(t, false)
	c, err := catalog.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	m.catalog, m.page = catalogResponse(c), workflowsPage
	m.status.Observed = map[string][]string{"codex": {"concise-output"}}
	m.workflowIndex = slices.IndexFunc(workflows, func(w workflow) bool { return w.name == "Plan a change" })
	m.cursor = m.workflowIndex
	return m, b
}

func TestWorkflowNavigation(t *testing.T) {
	for index := range workflows {
		m, b := workflowModel(t)
		m.width, m.height, m.cursor = 80, 24, index
		draft := clone(m.draft)
		m, _ = press(m, "enter")
		if !m.workflowOpen || m.workflowIndex != index {
			t.Fatal("wrong guide opened")
		}
		m, _ = press(m, "down")
		if m.workflowStepIndex != 1 || m.workflowScroll != 0 {
			t.Fatal("arrow did not select the next step")
		}
		m, _ = press(m, "pgdown")
		offset := m.workflowScroll
		m, _ = press(m, "?")
		m, _ = press(m, "esc")
		if !m.workflowOpen || m.workflowScroll != offset {
			t.Fatal("help lost guide position")
		}
		m, _ = press(m, "v")
		if !m.workflowOpen || m.workflowScroll != offset || strings.Contains(m.shortcuts(), "examples") {
			t.Fatal("removed example toggle changed guide")
		}
		m, _ = press(m, "esc")
		if m.workflowOpen || m.cursor != index {
			t.Fatal("guide back lost list position")
		}
		if !reflect.DeepEqual(draft, m.draft) || len(b.calls) != 0 {
			t.Fatal("browsing changed installation")
		}
		m, _ = press(m, "esc")
		if m.page != homePage {
			t.Fatal("list back did not open Home")
		}
	}
}

func TestWorkflowStagingAndReview(t *testing.T) {
	for index := range workflows {
		m, b := workflowModel(t)
		m.saved.Requested = []string{"concise-output"}
		m.draft = clone(m.saved)
		m.cursor = index
		m, _ = press(m, "enter")
		m, cmd := press(m, "enter")
		if cmd != nil || !m.workflowSetup || m.page != 1 || !slices.Equal(m.workflowTargets, []string{"codex"}) {
			t.Fatal("handoff must open the only installed agent's skills")
		}
		if m.dirty() {
			t.Fatal("opening setup staged changes")
		}
		m, _ = press(m, "a")
		for _, name := range m.workflowSkills() {
			if m.selected()[name] == "" {
				t.Fatal("missing workflow requirement", name)
			}
		}
		m, cmd = press(m, "s")
		if cmd == nil {
			t.Fatal("installation review unavailable")
		}
		m, _ = complete(m, cmd)
		m, cmd = press(m, "esc")
		if cmd != nil || m.page != 1 || !m.dirty() || len(m.dialogs) != 0 || len(b.calls) != 1 {
			t.Fatal("cancel lost installation draft")
		}
	}
}

func TestWorkflowAvailability(t *testing.T) {
	for _, installed := range []bool{false, true} {
		m, _ := workflowModel(t)
		m.status.Observed = map[string][]string{"codex": {}}
		if installed {
			m.status.Observed["codex"] = m.workflowSkills()
		}
		text := strings.Join(m.workflowGuideLines(), "\n")
		if strings.Contains(text, "Status: ") {
			t.Fatal("workflow guide must omit agent status", text)
		}
		before := clone(m.draft)
		m, cmd := press(m, "s")
		if cmd != nil || !slices.Equal(before.Requested, m.draft.Requested) {
			t.Fatal("workflow review shortcut changed state")
		}
	}
}

func TestUnavailableWorkflowDoesNotPartiallyStage(t *testing.T) {
	m, b := workflowModel(t)
	m.cursor = slices.IndexFunc(workflows, func(w workflow) bool { return w.name == "Implement a plan" })
	m, _ = press(m, "enter")
	m.catalog.Skills = slices.DeleteFunc(m.catalog.Skills, func(s skill) bool { return s.Name == "next-phase" })
	m, _ = press(m, "enter")
	before := clone(m.draft)
	m, cmd := press(m, "enter")
	if cmd != nil || len(b.calls) != 0 || !slices.Equal(before.Requested, m.draft.Requested) || !strings.Contains(m.err, "next-phase") {
		t.Fatal("unavailable workflow partially staged or omitted error")
	}
}

func TestWorkflowContentAndLayouts(t *testing.T) {
	for _, size := range [][2]int{{4, 5}, {24, 12}, {40, 24}, {80, 18}, {80, 24}, {120, 24}, {120, 12}, {120, 5}} {
		for index := range workflows {
			t.Run(fmt.Sprintf("%dx%d/%d", size[0], size[1], index), func(t *testing.T) {
				m, _ := workflowModel(t)
				m.width, m.height, m.cursor = size[0], size[1], index
				m.draft.Providers = []string{"codex", "claude"}
				check := func() {
					t.Helper()
					content := ansi.Strip(m.View().Content)
					if len(strings.Split(content, "\n")) > m.height {
						t.Fatal("height exceeded")
					}
					for _, line := range strings.Split(content, "\n") {
						if ansi.StringWidth(line) > m.width {
							t.Fatal("width exceeded", line)
						}
					}
				}
				check()
				m, _ = press(m, "enter")
				check()
				m, _ = press(m, "down")
				for range 100 {
					m, _ = press(m, "pgdown")
					check()
				}
				if m.width >= 40 {
					width, _ := m.viewportSize()
					previewWidth, _ := m.workflowPreviewSize(width, m.workflowGuideHeight(width, m.height))
					rows := m.workflowRender(m.workflowGuideBlocks(), previewWidth)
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
	m, _ := workflowModel(t)
	summary := strings.Join(m.workflowGuideLines(), "\n")
	if !strings.Contains(summary, "ticket-context [Optional]") || !strings.Contains(summary, "When: Use when") {
		t.Fatal("optional step guidance missing")
	}
	m.workflowIndex = slices.IndexFunc(workflows, func(w workflow) bool { return w.name == "Implement a plan" })
	rows, _ := m.workflowStepRows(120)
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
				m, _ := workflowModel(t)
				m.width, m.height, m.workflowOpen = size[0], size[1], true
				width, height := m.viewportSize()
				width, height = m.workflowPreviewSize(width, m.workflowGuideHeight(width, height))
				rows := m.workflowRender(m.workflowGuideBlocks(), width)
				limit := max(0, len(rows)-height)
				if height <= 0 || limit == 0 {
					t.Fatal("fixture must have an overflowing preview")
				}
				for direction, key := range keys {
					seen := make([]bool, len(rows))
					for range len(rows) + 1 {
						for i := m.workflowScroll; i < min(len(rows), m.workflowScroll+height); i++ {
							seen[i] = true
						}
						if direction == 0 && m.workflowScroll == limit || direction == 1 && m.workflowScroll == 0 {
							break
						}
						before := m.workflowScroll
						m, _ = press(m, key)
						if m.workflowScroll == before {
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
	m, _ := workflowModel(t)
	rows := m.renderContent(m.workflowNavigationBlocks(), 160, "Workflow").rows
	for _, w := range workflows {
		if !strings.Contains(strings.Join(rows, "\n"), m.style(w.purpose, "muted")) {
			t.Fatalf("description for %q must use muted styling", w.name)
		}
	}
	m.workflowOpen = true
	for index := range workflows {
		m.workflowIndex = index
		for _, width := range []int{24, 80} {
			for _, row := range m.workflowRender([]contentBlock{paragraph(workflows[index].purpose)}, width) {
				if row != m.style(ansi.Strip(row), "muted") {
					t.Fatalf("wrapped workflow description must be muted: %q", row)
				}
			}
		}
		for _, block := range m.workflowGuideBlocks() {
			if block.kind != labelledBlock {
				continue
			}
			for _, width := range []int{24, 80} {
				for _, row := range m.workflowRender([]contentBlock{block}, width) {
					if strings.HasPrefix(ansi.Strip(row), " ") {
						t.Fatalf("guidance must be flush left: %q", row)
					}
					if row != m.style(ansi.Strip(row), "muted") {
						t.Fatalf("supporting guidance must be muted: %q", row)
					}
				}
			}
		}
	}
}

func TestWorkflowStepRequirementsAndResults(t *testing.T) {
	for index := range workflows {
		m, _ := workflowModel(t)
		m.workflowIndex = index
		for selected, entry := range m.workflowEntries() {
			if strings.TrimSpace(entry.step.when) == "" {
				t.Fatalf("missing When guidance for %s", entry.step.skill)
			}
			m.workflowStepIndex = selected
			guide := strings.Join(m.workflowGuideLines(), "\n")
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
			if strings.Index(guide, entry.step.prompt) > strings.Index(guide, "Returns:") {
				t.Fatal("Returns must follow the example prompt")
			}
			if !strings.Contains(guide, entry.step.prompt) {
				t.Fatal("wrong selected prompt")
			}
			expanded := m.workflowGuideLines()
			for _, line := range expanded[2:] {
				if strings.HasPrefix(line, " ") {
					t.Fatalf("section must be flush left for %s: %q", entry.step.skill, line)
				}
				if line != "" && line != "Example prompt" && !strings.HasPrefix(line, "> ") && !strings.HasPrefix(line, "Replace <placeholders>") {
					label, _, _ := strings.Cut(line, ":")
					if !slices.Contains([]string{"Description", "When", "Requires", "Returns", "Next"}, label) {
						t.Fatalf("guidance outside a section: %q", line)
					}
				}
			}
			if entry.step.next != "" {
				text := strings.Join(expanded, "\n")
				if strings.Index(text, "Returns:") > strings.Index(text, "Next:") {
					t.Fatal("result must precede follow-up guidance")
				}
			}
			if !strings.Contains(strings.Join(m.workflowGuideLines(), "\n"), "Returns: "+entry.step.returns) {
				t.Fatal("details omit result")
			}
		}
	}
}

func TestInstalledWorkflowHasNoReviewActionWithoutPendingChanges(t *testing.T) {
	m, _ := workflowModel(t)
	m.status.Observed = map[string][]string{"codex": m.workflowSkills()}
	m.draft.Requested = workflowStepSkills(workflows[m.workflowIndex].steps)
	m.storeProvider()
	m.saved = clone(m.draft)
	m, _ = press(m, "enter")
	if footer := strings.Join(m.workflowActionRows(80), "\n"); strings.Contains(footer, "Set up required skills") {
		t.Fatal("footer repeats the setup shortcut")
	}

	summary := strings.Join(m.workflowGuideLines(), "\n")
	for _, unwanted := range []string{"Status: ", "Run prompts in your agent session."} {
		if strings.Contains(summary, unwanted) {
			t.Fatalf("workflow guide contains redundant guidance %q", unwanted)
		}
	}
}

func TestWorkflowAgentPickerUsesInstalledProviders(t *testing.T) {
	for _, ids := range [][]string{nil, {"codex"}, {"claude"}, {"codex", "claude"}} {
		t.Run(fmt.Sprint(ids), func(t *testing.T) {
			m, b := workflowModel(t)
			m.saved.Providers = []string{"codex", "claude"}
			m.status.Observed = map[string][]string{}
			for _, id := range ids {
				m.status.Observed[id] = []string{"concise-output"}
			}
			m, _ = press(m, "enter")
			m, _ = press(m, "enter")
			if m.page != 0 {
				t.Fatal("multiple configured agents must show the Agents view")
			}
			before := clone(m.draft)
			for _, size := range [][2]int{{20, 8}, {40, 12}, {80, 24}, {160, 40}} {
				m.width, m.height = size[0], size[1]
				view := m.View().Content
				if len(strings.Split(view, "\n")) > m.height {
					t.Fatal("agent picker exceeds terminal height")
				}
				for _, line := range strings.Split(view, "\n") {
					if ansi.StringWidth(line) > m.width {
						t.Fatal("agent picker exceeds terminal width")
					}
				}
			}
			lines := strings.Join(m.pageLines(), "\n")
			for _, id := range providerIDs {
				if strings.Contains(lines, providerName(id)) != slices.Contains(ids, id) {
					t.Fatalf("picker does not match installed agents: %s", lines)
				}
			}
			if strings.Contains(lines, "[x]") || strings.Contains(lines, "[ ]") || strings.Contains(m.shortcuts(), "Tab next") {
				t.Fatal("picker still offers provider selection or Tab navigation")
			}
			m, _ = press(m, "tab")
			if m.page != 0 || !reflect.DeepEqual(before, m.draft) {
				t.Fatal("Tab staged skills or left the picker")
			}
			m, _ = press(m, "down")
			m, _ = press(m, "enter")
			if !slices.Equal(m.draft.Providers, before.Providers) || len(b.calls) != 0 {
				t.Fatal("picker changed providers or performed installation I/O")
			}
			if len(ids) == 0 {
				if m.page != 0 || !strings.Contains(lines, "Home › Skills") || m.dirty() {
					t.Fatal("empty picker must explain how to install without changing the draft")
				}
				return
			}
			id := ids[len(ids)-1]
			if m.page != 1 || !slices.Equal(m.workflowTargets, []string{id}) {
				t.Fatalf("Enter did not open %s skills", id)
			}
			for _, r := range m.skillRows() {
				if r.provider != id {
					t.Fatalf("opened skills for %s instead of %s", r.provider, id)
				}
			}
			m, _ = press(m, "shift+tab")
			if m.page != 0 || m.cursor != len(ids)-1 {
				t.Fatal("returning lost the selected agent")
			}
		})
	}
}

func TestWorkflowWithoutInstallationExplainsSetupPrerequisite(t *testing.T) {
	m, _ := workflowModel(t)
	m.saved = settings{}
	m.status.Observed = nil
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	if m.wizard || m.page != workflowsPage || !m.workflowOpen {
		t.Fatal("workflow browsing started setup")
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.workflowActionRows(100), "\n")), "Home › Set up") {
		t.Fatal("workflow did not explain the setup prerequisite")
	}
}

func TestWorkflowReadinessStaysWithSetup(t *testing.T) {
	m, _ := workflowModel(t)
	m.workflowOpen = true
	m.status.Observed["codex"] = m.workflowSkills()
	ready := strings.Join(m.workflowActionRows(80), "\n")
	if !strings.Contains(ansi.Strip(ready), "Codex: All workflow skills installed") {
		t.Fatal("installed workflow must explain that all workflow skills are installed beside setup")
	}
	m.status.Observed["codex"] = []string{"concise-output"}
	missing := ansi.Strip(strings.Join(m.workflowActionRows(80), "\n"))
	if !strings.Contains(missing, "skills missing") {
		t.Fatal("missing skill count must remain visible")
	}
}

func TestShortWorkflowGuideKeepsInstallationStatus(t *testing.T) {
	for _, size := range [][2]int{{80, 10}, {40, 12}, {20, 8}, {120, 10}} {
		for _, agents := range [][]string{{"codex"}, {"codex", "claude"}} {
			t.Run(fmt.Sprintf("%dx%d/%d agents", size[0], size[1], len(agents)), func(t *testing.T) {
				m, _ := workflowModel(t)
				m.saved.Providers = agents
				m.draft = clone(m.saved)
				m.width, m.height, m.workflowOpen = size[0], size[1], true
				m.status.Observed = map[string][]string{}
				for _, id := range agents {
					m.status.Observed[id] = []string{"concise-output"}
				}
				for _, ready := range []bool{false, true} {
					for _, id := range agents {
						if ready {
							m.status.Observed[id] = m.workflowSkills()
						}
					}
					for range 2 {
						view := ansi.Strip(m.View().Content)
						text := strings.Join(strings.Fields(view), " ")
						want := "missing"
						if ready {
							want = "installed"
						}
						if !strings.Contains(text, want) || !strings.Contains(view, "> ") || len(strings.Split(view, "\n")) > m.height {
							t.Fatalf("installation status or selected step hidden:\n%s", view)
						}
						if !ready && !strings.Contains(text, "3 workflow skills missing") && !strings.Contains(text, fmt.Sprintf("%d missing", 3*len(agents))) {
							t.Fatalf("missing count hidden:\n%s", view)
						}
						m, _ = press(m, "pgdown")
					}
				}
			})
		}
	}
}

func TestWorkflowPositionSurvivesNavigation(t *testing.T) {
	m, b := workflowModel(t)
	m.width, m.height = 80, 24
	m, _ = press(m, "enter")
	m, _ = press(m, "pgdown")
	offset := m.workflowScroll
	if strings.Contains(m.shortcuts(), "details") {
		t.Fatal("removed details shortcut remains visible")
	}
	m, _ = press(m, "d")
	if m.workflowScroll != offset || !strings.Contains(strings.Join(m.workflowGuideLines(), "\n"), "Returns:") {
		t.Fatal("removed details key changed preview")
	}
	m, _ = press(m, "?")
	m, _ = press(m, "esc")
	if m.workflowScroll != offset {
		t.Fatal("help lost preview state")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "esc")
	if !m.workflowOpen || m.workflowScroll != offset {
		t.Fatal("setup return lost preview state")
	}
	m, _ = press(m, "down")
	if m.workflowScroll != 0 || m.workflowStepIndex != 1 {
		t.Fatal("selection did not reset preview")
	}
	if m.dirty() || len(b.calls) != 0 {
		t.Fatal("browsing staged or applied changes")
	}
}

func TestWorkflowPreviewIsolationAndStablePanes(t *testing.T) {
	for _, width := range []int{40, 80, 120} {
		m, _ := workflowModel(t)
		m.workflowOpen = true
		m.workflowIndex = slices.IndexFunc(workflows, func(w workflow) bool { return w.name == "Implement a plan" })
		m.width, m.height = width, 24
		bodyWidth, bodyHeight := m.viewportSize()
		bodyHeight = m.workflowGuideHeight(bodyWidth, bodyHeight)
		for index, entry := range m.workflowEntries() {
			m.workflowStepIndex = index
			rows := m.workflowCompactRows(bodyWidth, bodyHeight)
			if len(rows) != bodyHeight {
				t.Fatal("selection changed body height")
			}
			preview := strings.Join(m.workflowGuideLines(), "\n")
			for other, candidate := range m.workflowEntries() {
				if other != index && strings.Contains(preview, candidate.step.prompt) {
					t.Fatal("unselected prompt visible")
				}
			}
			if entry.step.skill == "next-phase" && !strings.Contains(preview, "Next: Repeat for remaining phases; commits remain local.") {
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
	content, err := os.ReadFile("../../docs/usage/workflows.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(content), "## Workflows available in the TUI\n")
	if !ok {
		t.Fatal("workflow index missing")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	skillPattern := regexp.MustCompile("`([^`]+)`")
	documented := map[string][]string{}
	var order []string
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "| ") {
			continue
		}
		columns := strings.Split(line, "|")
		name := strings.TrimSpace(columns[1])
		if name == "Workflow" || name == "---" {
			continue
		}
		if _, exists := documented[name]; exists {
			t.Fatalf("duplicate documented workflow %q", name)
		}
		var names []string
		for _, match := range skillPattern.FindAllStringSubmatch(columns[2], -1) {
			names = append(names, match[1])
		}
		documented[name] = names
		order = append(order, name)
	}
	if len(documented) != len(workflows) {
		t.Fatalf("documented %d workflows, menu has %d", len(documented), len(workflows))
	}
	for i, workflow := range workflows {
		if order[i] != workflow.name {
			t.Fatalf("workflow %d: menu has %q, documentation has %q", i, workflow.name, order[i])
		}
		want, exists := documented[workflow.name]
		if !exists {
			t.Fatalf("menu workflow %q is undocumented", workflow.name)
		}
		if got := workflowStepSkills(workflow.steps); !slices.Equal(got, want) {
			t.Fatalf("%s: menu skills %v differ from documented sequence %v", workflow.name, got, want)
		}
	}
}
