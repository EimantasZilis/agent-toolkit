package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// A step invokes a skill or offers alternative paths. Skill steps describe
// when to use them independently of whether they are optional.
type workflowStep struct {
	skill, when, prompt, requires, returns, next string
	optional                                     bool
	alternatives                                 []workflowPath
}

type workflowPath struct {
	name  string
	steps []workflowStep
}

type workflow struct {
	name, purpose string
	steps         []workflowStep
}

// Keep these curated entry points aligned with docs/usage/workflows.md.
var workflows = []workflow{
	{
		name:    "Scope a feature",
		purpose: "Investigate an uncertain idea and split a build-worthy brief into tickets.",
		steps: []workflowStep{
			{
				skill:    "quick-plan",
				when:     "Use when feasibility or a technical unknown blocks a decision to build.",
				optional: true,
				prompt:   "Use quick-plan to investigate <question>, excluding <out-of-scope work>.",
				requires: "A decision to investigate, relevant context, and exclusions.",
				returns:  "Evidence and one recommendation: proceed, requirements-to-tickets, or abandon.",
				next:     "Continue only if the evidence supports building; use requirements-to-tickets when ticket boundaries are needed.",
			},
			{
				skill:    "requirements-to-tickets",
				when:     "Use when a feature brief needs focused ticket boundaries before implementation planning.",
				prompt:   "Use requirements-to-tickets to split <brief> into focused Markdown tickets.",
				requires: "The intended outcome, users, constraints, and any feasibility findings.",
				returns:  "Self-contained tickets with acceptance criteria and dependencies.",
				next:     "Choose a ticket, then follow Plan a change; add ticket-context when repository context is needed.",
			},
		},
	},
	{
		name:    "Plan a change",
		purpose: "Turn a ticket into a reviewed implementation plan.",
		steps: []workflowStep{
			{
				skill:    "ticket-context",
				when:     "Use when domain rules or repository code paths need explanation.",
				optional: true,
				prompt:   "Use ticket-context for <ticket>.",
				requires: "A ticket path or link.",
				returns:  "An explanation of the ticket and how it fits into the repository.",
			},
			{
				skill:    "ticket-to-plan",
				when:     "Use when a ticket is ready to turn into an implementation plan.",
				prompt:   "Use ticket-to-plan for <ticket>, using <context> if available.",
				requires: "A ticket path or link; the context brief if created.",
				returns:  "After scope confirmation, a planning README and phase files checked with plan-review.",
				next:     "Resolve review findings and open decisions before implementation.",
			},
			{
				skill:    "plan-review",
				when:     "Use after revising a plan or when it needs another readiness check. ticket-to-plan already includes the initial review.",
				optional: true,
				prompt:   "Use plan-review for <planning-readme>.",
				requires: "An implementation plan and its linked phase files.",
				returns:  "Readiness findings covering scope, dependencies, validation, and risks.",
				next:     "Resolve findings, then choose next-commit or next-phase.",
			},
		},
	},
	{
		name:    "Implement a plan",
		purpose: "Implement development plan on a feature branch.",
		steps: []workflowStep{
			{alternatives: []workflowPath{
				{
					name: "Work one unit at a time",
					steps: []workflowStep{
						{
							skill:    "next-commit",
							when:     "Use when you want to implement one planned unit and review it before committing.",
							prompt:   "Use next-commit with <planning-readme>.",
							requires: "A reviewed planning README and a clean feature branch.",
							returns:  "The next planned change implemented and checked, ready for you to commit.",
							next:     "Inspect and stage changes before using commit-message.",
						},
						{
							skill:    "commit-message",
							when:     "Use after inspecting and staging changes, before creating a commit.",
							prompt:   "Use commit-message for my staged changes.",
							requires: "Changes you have inspected and staged.",
							returns:  "A commit message for your staged changes.",
							next:     "Commit separately, then repeat for the next unit.",
						},
					},
				},
				{
					name: "Complete an entire phase",
					steps: []workflowStep{
						{
							skill:    "next-phase",
							when:     "Use when you want to implement and commit every remaining unit in the current phase.",
							prompt:   "Use next-phase with <planning-readme>.",
							requires: "A reviewed planning README and a clean feature branch.",
							returns:  "The current phase implemented, checked, and committed locally.",
							next:     "Repeat for remaining phases; commits remain local.",
						},
					},
				},
			}},
		},
	},
	{
		name:    "Prepare a pull request",
		purpose: "Review completed work and prepare evidence for a pull request.",
		steps: []workflowStep{
			{
				skill:    "review-branch",
				when:     "Use when committed work is ready for review before merging.",
				prompt:   "Use review-branch against main, using <ticket> and <planning-readme>.",
				requires: "A committed feature branch and a base branch; a ticket or plan if available.",
				returns:  "Issues to fix before merging with explanations.",
				next:     "Resolve findings, validate, commit, and repeat review.",
			},
			{
				skill:    "test-cases",
				when:     "Use when reviewed changes need manual validation before publication.",
				prompt:   "Use test-cases for this branch against main, using <ticket> and <planning-readme>.",
				requires: "The changed branch and base branch, plus the ticket or specification.",
				returns:  "Manual test cases for behavior that's hard to automate, with steps and expected results.",
				next:     "Run the cases and record results; fix and re-review failures.",
			},
			{
				skill:    "pr-description",
				when:     "Use when the change is complete and validation results are recorded.",
				prompt:   "Use pr-description for this change, using the ticket, diff, and recorded validation results.",
				requires: "The completed changes, ticket or plan, and recorded validation results.",
				returns:  "A pull request description explaining the changes and checks performed.",
				next:     "Publish separately.",
			},
		},
	},
	{
		name:    "Review a pull request",
		purpose: "Review a pull request and turn findings into focused review comments.",
		steps: []workflowStep{
			{
				skill:    "review-branch",
				when:     "Use when a pull request is ready for review.",
				prompt:   "Use review-branch against <base-branch>, using <ticket> and <pull-request>.",
				requires: "A pull request, its committed branch and base branch; ticket context if available.",
				returns:  "Actionable findings backed by evidence, or No issues found.",
				next:     "Choose a finding to discuss; continue with pr-comment when a reply or reformatted comment is useful.",
			},
			{
				skill:    "pr-comment",
				when:     "Use when a finding or review discussion needs a concise teammate-facing comment.",
				prompt:   "Use pr-comment to turn the finding above into a concise review comment.",
				requires: "A selected finding or review comment, plus supporting code context.",
				returns:  "A factual Markdown comment ready to paste into the PR.",
				next:     "Inspect the draft and post it separately.",
			},
		},
	},
}

// workflowStepSkills includes optional steps and every alternative path.
func workflowStepSkills(steps []workflowStep) []string {
	var names []string
	for _, step := range steps {
		if step.skill != "" && !slices.Contains(names, step.skill) {
			names = append(names, step.skill)
		}
		for _, path := range step.alternatives {
			for _, name := range workflowStepSkills(path.steps) {
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
	}
	return names
}

func (m model) workflowSkills() []string {
	names := workflowStepSkills(workflows[m.workflowIndex].steps)
	for changed := true; changed; {
		changed = false
		for _, item := range m.catalog.Skills {
			if !slices.Contains(names, item.Name) {
				continue
			}
			for _, helper := range item.Helpers {
				if !slices.Contains(names, helper) {
					names = add(names, helper)
					changed = true
				}
			}
		}
	}
	return names
}

// workflowKey handles step selection, preview scrolling, and setup.
func (m *model) workflowKey(key string) bool {
	if key == "esc" || key == "backspace" {
		if m.workflowOpen {
			m.workflowOpen = false
			m.cursor = m.workflowIndex
			return true
		}
		return false
	}
	switch key {
	case "up", "k", "down", "j", "pgup", "pgdown", "ctrl+u", "ctrl+d":
		step := 1
		page := key == "pgup" || key == "pgdown" || key == "ctrl+u" || key == "ctrl+d"
		if page {
			_, height := m.viewportSize()
			step = max(1, height-1)
		}
		if key == "up" || key == "k" || key == "pgup" || key == "ctrl+u" {
			step = -step
		}
		if !m.workflowOpen {
			m.cursor = min(len(workflows)-1, max(0, m.cursor+step))
			return true
		}
		width, height := m.viewportSize()
		if !page {
			count := len(m.workflowEntries())
			index := min(count-1, max(0, m.workflowStepIndex+step))
			if index != m.workflowStepIndex {
				m.workflowStepIndex, m.workflowScroll = index, 0
			}
			return true
		}
		width, height = m.workflowPreviewSize(width, m.workflowGuideHeight(width, height))
		limit := max(0, len(m.workflowRender(m.workflowGuideLines(), width))-height)
		m.workflowScroll = min(limit, max(0, m.workflowScroll+step))
		return true
	case "enter", "space", " ":
		if !m.workflowOpen {
			m.workflowIndex = m.cursor
			m.workflowOpen = true
			m.workflowScroll = 0
			m.workflowStepIndex = 0
			return true
		}
		if len(m.saved.Providers) == 0 {
			return true
		}
		m.beginInstallation()
		m.workflowSetup = true
		m.skillScope = m.workflowSkills()
		m.wizard = false
		m.initial = nil
		m.workflowTargets = nil
		m.page, m.cursor = agentsSetupPage, 0
		m.notice = "Choose an installed agent to review required skills."
		if m.skipWorkflowAgentPicker() {
			m.openWorkflowSkills(m.saved.Providers[0])
		}
		return true
	}
	return false
}

func (m model) skipWorkflowAgentPicker() bool {
	ids := m.installedProviders()
	return len(m.saved.Providers) == 1 && len(ids) == 1 && ids[0] == m.saved.Providers[0]
}

func (m *model) openWorkflowSkills(id string) {
	for _, name := range m.workflowSkills() {
		if !slices.ContainsFunc(m.catalog.Skills, func(s skill) bool { return s.Name == name }) {
			m.err = "Workflow skill unavailable in this checkout: " + name
			return
		}
	}
	m.workflowTargets = []string{id}
	m.focusProvider(id)
	m.positions[0] = m.cursor
	m.page, m.cursor = skillsPage, 0
	m.scroll, m.manualScroll = 0, false
	m.notice = "Review required skills for " + providerName(id) + "."
}

func (m model) workflowNavigationLines() []string {
	lines := []string{"Choose a workflow", ""}
	for i, w := range workflows {
		lines = append(lines, row(m.cursor == i, w.name)+"\t"+w.purpose)
	}
	return lines
}

// Only providers needing a selection change offer an install action.
func (m model) workflowActionProviders() []string {
	var ids []string
	for _, id := range m.enabledProviders() {
		if _, complete := m.workflowAction(id); !complete {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m model) workflowGuideLines() []string {
	entry := m.workflowEntries()[m.workflowStepIndex]
	step := entry.step
	lines := []string{step.label(), "", "Description: " + stepSummary(step), "When: " + step.when, "Requires: " + step.requires}
	lines = append(lines, "", "Example prompt", "> "+step.prompt)
	lines = append(lines, "", "Returns: "+step.returns)
	if step.next != "" {
		lines = append(lines, "", "Next: "+step.next)
	}
	return lines
}

func (m model) workflowAction(id string) (string, bool) {
	view := m.providerView(id)
	roles := view.selected()
	installed, selected := true, true
	for _, name := range m.workflowSkills() {
		installed = installed && slices.Contains(m.status.Observed[id], name)
		selected = selected && roles[name] != ""
	}
	if installed && selected {
		return "Skills already installed in " + providerName(id), true
	}
	if selected {
		return "Skills already staged for " + providerName(id), true
	}
	if installed {
		return "Restore for " + providerName(id), false
	}
	return "Install skills in " + providerName(id) + " (stage for review)", false
}

func (step workflowStep) label() string {
	if step.optional {
		return step.skill + " [Optional]"
	}
	return step.skill
}

func (m model) workflowLines() []string {
	if !m.workflowOpen {
		return m.workflowNavigationLines()
	}
	return m.workflowGuideLines()
}

func (m model) workflowRender(lines []string, width int) []string {
	var rows []string
	for i, line := range lines {
		text := terminalText(line)
		if m.workflowOpen && strings.HasPrefix(line, "> Use ") {
			rows = append(rows, m.exampleQuoteRows(strings.TrimPrefix(line, "> "), 0, width)...)
			continue
		}
		if promptRows, ok := m.examplePromptRows(line, width); ok {
			rows = append(rows, promptRows...)
			continue
		}
		label, _, _ := strings.Cut(strings.TrimSpace(line), ":")
		switch label {
		case "Description", "When", "Requires", "Returns", "Next":
			rows = append(rows, m.indentedRows(line, width, "muted")...)
			continue
		}
		if number, _, ok := strings.Cut(strings.TrimSpace(line), ". "); ok {
			if n, err := strconv.Atoi(number); err == nil && n > 0 {
				text = m.style(text, "value")
				rows = append(rows, strings.Split(ansi.Hardwrap(ansi.Wrap(text, width, ""), width, true), "\n")...)
				continue
			}
		}
		if description, ok := m.descriptionRows(line, width); ok {
			rows = append(rows, description...)
			continue
		}
		if m.workflowOpen && line == workflows[m.workflowIndex].purpose {
			rows = append(rows, m.indentedRows(line, width, "muted")...)
			continue
		} else if !m.workflowOpen && i > 0 && i%3 == 0 {
			// Descriptions share row indentation but are never menu items.
			text = m.style(text, "muted")
		} else {
			text = m.contentLine(text, width, i == 0)
		}
		rows = append(rows, strings.Split(ansi.Hardwrap(ansi.Wrap(text, width, ""), width, true), "\n")...)
	}
	return rows
}

func (m model) workflowGuideHeight(width, height int) int {
	actions := m.workflowActionRows(width)
	return max(1, height-len(actions)-1)
}

func (m model) workflowActionRows(width int) []string {
	var lines []string
	for _, id := range m.installedProviders() {
		missing := 0
		for _, name := range m.workflowSkills() {
			if !slices.Contains(m.status.Observed[id], name) {
				missing++
			}
		}
		status := "All workflow skills installed"
		if missing > 0 {
			status = fmt.Sprintf("%d workflow skills missing", missing)
			if missing == 1 {
				status = "1 workflow skill missing"
			}
		}
		lines = append(lines, providerName(id)+": "+status)
	}
	if len(m.saved.Providers) == 0 {
		return m.workflowRender([]string{"Set up an agent from Home › Set up to install workflow skills."}, width)
	}
	if len(m.installedProviders()) == 0 {
		lines = append([]string{"No agents installed. Open Home › Skills to set up an agent first.", ""}, lines...)
	}
	return m.workflowRender(append([]string{""}, lines...), width)[1:]
}

func (m model) workflowRows(width int) []string {
	_, height := m.viewportSize()
	if !m.workflowOpen {
		rows := m.menuTableRows(m.workflowNavigationLines(), width, "Workflow")
		anchor := 0
		for i, line := range rows {
			if strings.HasPrefix(ansi.Strip(line), "> ") {
				anchor = i
			}
		}
		start := min(max(0, len(rows)-height), max(0, anchor-height+2))
		return rows[start:min(len(rows), start+height)]
	}

	actions := m.workflowActionRows(width)
	// Tiny terminals show the available installation status.
	if len(actions)+2 > height {
		start := max(0, len(actions)-height)
		return actions[start:min(len(actions), start+height)]
	}
	bodyHeight := m.workflowGuideHeight(width, height)
	body := m.workflowCompactRows(width, bodyHeight)
	body = append(body, "")
	return append(body, actions...)
}

func (m model) workflowVisible() bool {
	return m.loaded && m.page == workflowsPage && !m.help && !m.conflictReview && !m.errorReview && len(m.dialogs) == 0
}
