// Package workflow defines the curated skill guides used by the TUI.
package workflow

import "slices"

// Step invokes a skill or offers alternative paths. Skill steps describe
// when to use them independently of whether they are optional.
type Step struct {
	Skill, When, Prompt, Requires, Returns, Next string
	Optional                                     bool
	Alternatives                                 []Path
}

// Path groups the steps for one alternative.
type Path struct {
	Name  string
	Steps []Step
}

// Guide describes a curated skill workflow.
type Guide struct {
	Name, Purpose string
	Steps         []Step
}

// Guides lists the entry points in menu order, as documented in docs/usage/workflows.md.
func Guides() []Guide {
	return []Guide{
		{
			Name:    "Scope a feature",
			Purpose: "Investigate an uncertain idea and split a build-worthy brief into tickets.",
			Steps: []Step{
				{
					Skill:    "quick-plan",
					When:     "Use when feasibility or a technical unknown blocks a decision to build.",
					Optional: true,
					Prompt:   "Use quick-plan to investigate <question>, excluding <out-of-scope work>.",
					Requires: "A decision to investigate, relevant context, and exclusions.",
					Returns:  "Evidence and one recommendation: proceed, requirements-to-tickets, or abandon.",
					Next:     "Continue only if the evidence supports building; use requirements-to-tickets when ticket boundaries are needed.",
				},
				{
					Skill:    "requirements-to-tickets",
					When:     "Use when a feature brief needs focused ticket boundaries before implementation planning.",
					Prompt:   "Use requirements-to-tickets to split <brief> into focused Markdown tickets.",
					Requires: "The intended outcome, users, constraints, and any feasibility findings.",
					Returns:  "Self-contained tickets with acceptance criteria and dependencies.",
					Next:     "Choose a ticket, then follow Plan a change; add ticket-context when repository context is needed.",
				},
			},
		},
		{
			Name:    "Plan a change",
			Purpose: "Turn a ticket into a reviewed implementation plan.",
			Steps: []Step{
				{
					Skill:    "ticket-context",
					When:     "Use when domain rules or repository code paths need explanation.",
					Optional: true,
					Prompt:   "Use ticket-context for <ticket>.",
					Requires: "A ticket path or link.",
					Returns:  "An explanation of the ticket and how it fits into the repository.",
				},
				{
					Skill:    "ticket-to-plan",
					When:     "Use when a ticket is ready to turn into an implementation plan.",
					Prompt:   "Use ticket-to-plan for <ticket>, using <context> if available.",
					Requires: "A ticket path or link; the context brief if created.",
					Returns:  "After scope confirmation, a planning README and phase files checked with plan-review.",
					Next:     "Resolve review findings and open decisions before implementation.",
				},
				{
					Skill:    "plan-review",
					When:     "Use after revising a plan or when it needs another readiness check. ticket-to-plan already includes the initial review.",
					Optional: true,
					Prompt:   "Use plan-review for <planning-readme>.",
					Requires: "An implementation plan and its linked phase files.",
					Returns:  "Readiness findings covering scope, dependencies, validation, and risks.",
					Next:     "Resolve findings, then choose next-commit or next-phase.",
				},
			},
		},
		{
			Name:    "Implement a plan",
			Purpose: "Implement a plan on a feature branch. When installed, generic-coding-standards helps avoid duplicated rules.",
			Steps: []Step{
				{Alternatives: []Path{
					{
						Name: "Work one unit at a time",
						Steps: []Step{
							{
								Skill:    "next-commit",
								When:     "Use when you want to implement one planned unit and review it before committing.",
								Prompt:   "Use next-commit with <planning-readme>.",
								Requires: "A reviewed planning README and a clean feature branch.",
								Returns:  "The next planned change implemented and checked, ready for you to commit.",
								Next:     "Inspect and stage changes before using commit-message.",
							},
							{
								Skill:    "commit-message",
								When:     "Use after inspecting and staging changes, before creating a commit.",
								Prompt:   "Use commit-message for my staged changes.",
								Requires: "Changes you have inspected and staged.",
								Returns:  "A commit message for your staged changes.",
								Next:     "Commit separately, then repeat for the next unit.",
							},
						},
					},
					{
						Name: "Complete an entire phase",
						Steps: []Step{
							{
								Skill:    "next-phase",
								When:     "Use when you want to implement and commit every remaining unit in the current phase.",
								Prompt:   "Use next-phase with <planning-readme>.",
								Requires: "A reviewed planning README and a clean feature branch.",
								Returns:  "The current phase implemented, checked, and committed locally.",
								Next:     "Repeat for remaining phases; commits remain local.",
							},
						},
					},
				}},
			},
		},
		{
			Name:    "Prepare a pull request",
			Purpose: "Gather evidence for a pull request. When installed, generic-coding-standards checks for gaps in tests.",
			Steps: []Step{
				{
					Skill:    "review-branch",
					When:     "Use when committed work is ready for review before merging.",
					Prompt:   "Use review-branch against main, using <ticket> and <planning-readme>.",
					Requires: "A committed feature branch and a base branch; a ticket or plan if available.",
					Returns:  "Issues to fix before merging with explanations.",
					Next:     "Resolve findings, validate, commit, and repeat review.",
				},
				{
					Skill:    "test-cases",
					When:     "Use when reviewed changes need manual validation before publication.",
					Prompt:   "Use test-cases for this branch against main, using <ticket> and <planning-readme>.",
					Requires: "The changed branch and base branch, plus the ticket or specification.",
					Returns:  "Manual test cases for behavior that's hard to automate, with steps and expected results.",
					Next:     "Run the cases and record results; fix and re-review failures.",
				},
				{
					Skill:    "pr-description",
					When:     "Use when the change is complete and validation results are recorded.",
					Prompt:   "Use pr-description for this change, using the ticket, diff, and recorded validation results.",
					Requires: "The completed changes, ticket or plan, and recorded validation results.",
					Returns:  "A pull request description explaining the changes and checks performed.",
					Next:     "Publish separately.",
				},
			},
		},
		{
			Name:    "Review a pull request",
			Purpose: "Draft review comments. When installed, generic-coding-standards checks for hidden state changes and duplicated rules.",
			Steps: []Step{
				{
					Skill:    "review-branch",
					When:     "Use when a pull request is ready for review.",
					Prompt:   "Use review-branch against <base-branch>, using <ticket> and <pull-request>.",
					Requires: "A pull request, its committed branch and base branch; ticket context if available.",
					Returns:  "Actionable findings backed by evidence, or No issues found.",
					Next:     "Choose a finding to discuss; continue with pr-comment when a reply or reformatted comment is useful.",
				},
				{
					Skill:    "pr-comment",
					When:     "Use when a finding or review discussion needs a concise teammate-facing comment.",
					Prompt:   "Use pr-comment to turn the finding above into a concise review comment.",
					Requires: "A selected finding or review comment, plus supporting code context.",
					Returns:  "A factual Markdown comment ready to paste into the PR.",
					Next:     "Inspect the draft and post it separately.",
				},
			},
		},
	}
}

// Skills includes optional steps and every alternative path.
func Skills(steps []Step) []string {
	var names []string
	for _, step := range steps {
		if step.Skill != "" && !slices.Contains(names, step.Skill) {
			names = append(names, step.Skill)
		}
		for _, path := range step.Alternatives {
			for _, name := range Skills(path.Steps) {
				if !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
	}
	return names
}

// Label names the skill and identifies optional steps.
func (step Step) Label() string {
	if step.Optional {
		return step.Skill + " [Optional]"
	}
	return step.Skill
}
