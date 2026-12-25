package tui

import (
	"fmt"
	"slices"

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
		purpose: "Implement a plan on a feature branch. When installed, generic-coding-standards helps avoid duplicated rules.",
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
		purpose: "Gather evidence for a pull request. When installed, generic-coding-standards checks for gaps in tests.",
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
		purpose: "Draft review comments. When installed, generic-coding-standards checks for hidden state changes and duplicated rules.",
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
			m.returnPage()
			return true
		}
		return false
	}
	switch key {
	case "up", "k", "down", "j", "pgup", "pgdown", "ctrl+u", "ctrl+d":
		step := 1
		page := key == "pgup" || key == "pgdown" || key == "ctrl+u" || key == "ctrl+d"
		if key == "up" || key == "k" || key == "pgup" || key == "ctrl+u" {
			step = -step
		}
		if !m.workflowOpen {
			if page {
				_, height := m.viewportSize()
				step *= max(1, height-1)
			}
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
		step *= max(1, height-1)
		limit := max(0, len(m.workflowRender(m.workflowGuideBlocks(), width))-height)
		m.workflowScroll = min(limit, max(0, m.workflowScroll+step))
		return true
	case "enter", "space", " ":
		if !m.workflowOpen {
			m.openPage(workflowsPage, "")
			m.workflowIndex = m.parents[len(m.parents)-1].cursor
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
		m.replacePage(agentsSetupPage, 0)
		m.setNotice("Choose an installed agent to review required skills.", feedbackInfo)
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
	m.positions[agentsSetupPage] = m.cursor
	m.replacePage(skillsPage, 0)
	m.scroll, m.manualScroll = 0, false
	m.setNotice("Review required skills for "+providerName(id)+".", feedbackInfo)
}

func (m model) workflowNavigationBlocks() []contentBlock {
	blocks := []contentBlock{heading("Choose a workflow"), paragraph("")}
	for i, w := range workflows {
		blocks = append(blocks, menuItem(fmt.Sprint(i), w.name, w.purpose, i == m.cursor))
	}
	return blocks
}
func (m model) workflowNavigationLines() []string { return contentLines(m.workflowNavigationBlocks()) }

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

func (m model) workflowGuideBlocks() []contentBlock {
	step := m.workflowEntries()[m.workflowStepIndex].step
	blocks := []contentBlock{heading(step.label()), paragraph(""), labelled("Description", stepSummary(step)), labelled("When", step.when), labelled("Requires", step.requires), paragraph("")}
	if m.workflowStepIndex == 0 {
		blocks = append(blocks, paragraph("Replace <placeholders> with your task's paths, links, or details."), paragraph(""))
	}
	blocks = append(blocks, contentBlock{kind: promptBlock, text: step.prompt}, paragraph(""), labelled("Returns", step.returns))
	if step.next != "" {
		blocks = append(blocks, labelled("Next", step.next))
	}
	return blocks
}
func (m model) workflowGuideLines() []string { return contentLines(m.workflowGuideBlocks()) }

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

func (m model) workflowRender(blocks []contentBlock, width int) []string {
	return m.renderContent(blocks, width, "Workflow").rows
}

func (m model) workflowGuideHeight(width, height int) int {
	height -= len(m.workflowStatusRows(width, height))
	if height >= 4 {
		height-- // Separate status only when both guide panes still fit.
	}
	return height
}

// workflowStatusRows reserves two rows for the guide's list and preview. When
// per-agent status would displace either pane, show one installation summary.
func (m model) workflowStatusRows(width, height int) []string {
	if height < 3 {
		return nil
	}
	rows := m.workflowActionRows(width)
	if len(rows) <= height-2 {
		return rows
	}
	ids := m.installedProviders()
	text := "Set up an agent first."
	if len(ids) > 0 {
		missing := 0
		for _, id := range ids {
			for _, name := range m.workflowSkills() {
				if !slices.Contains(m.status.Observed[id], name) {
					missing++
				}
			}
		}
		text = "All skills installed"
		if missing > 0 {
			text = fmt.Sprintf("%d skills missing", missing)
			if missing == 1 {
				text = "1 skill missing"
			}
		}
		if len(ids) > 1 && missing > 0 {
			text = fmt.Sprintf("%d missing · %d agents", missing, len(ids))
		}
	}
	return []string{m.style(ansi.Truncate(text, width, "…"), "muted")}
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
		return m.workflowRender([]contentBlock{paragraph("Set up an agent from Home › Set up to install workflow skills.")}, width)
	}
	if len(m.installedProviders()) == 0 {
		lines = append([]string{"No agents installed. Open Home › Skills to set up an agent first.", ""}, lines...)
	}
	blocks := make([]contentBlock, 0, len(lines))
	for _, line := range lines {
		blocks = append(blocks, paragraph(line))
	}
	return m.workflowRender(blocks, width)
}

func (m model) workflowRows(width int) []string {
	_, height := m.viewportSize()
	if !m.workflowOpen {
		rendered := m.renderContent(m.workflowNavigationBlocks(), width, "Workflow")
		rows := rendered.rows
		start := min(max(0, len(rows)-height), rendered.selectionOffset(height))
		return rows[start:min(len(rows), start+height)]
	}

	bodyHeight := m.workflowGuideHeight(width, height)
	body := m.workflowCompactRows(width, bodyHeight)
	status := m.workflowStatusRows(width, height)
	if bodyHeight+len(status) < height {
		body = append(body, "")
	}
	return append(body, status...)
}

func (m model) workflowVisible() bool {
	return m.loaded && m.page == workflowsPage && m.overlay == noOverlay
}

// workflowPreviewOverflows uses the same allocation as rendering and scrolling.
func (m model) workflowPreviewOverflows() bool {
	if !m.workflowOpen {
		return false
	}
	width, height := m.viewportSize()
	width, height = m.workflowPreviewSize(width, m.workflowGuideHeight(width, height))
	return height > 0 && len(m.workflowRender(m.workflowGuideBlocks(), width)) > height
}
