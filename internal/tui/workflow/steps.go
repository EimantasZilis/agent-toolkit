package workflow

import "fmt"

// Entry identifies one numbered step and its optional alternative path.
type Entry struct {
	Step   Step
	Group  string
	Number int
}

// Entries returns steps in display order, numbering each path independently.
func (g Guide) Entries() []Entry {
	var entries []Entry
	var visit func([]Step, string)
	visit = func(steps []Step, group string) {
		for i, step := range steps {
			if step.Skill != "" {
				entries = append(entries, Entry{step, group, i + 1})
			}
			for j, path := range step.Alternatives {
				visit(path.Steps, fmt.Sprintf("Path %c: %s", 'A'+j, path.Name))
			}
		}
	}
	visit(g.Steps, "")
	return entries
}

// Summary provides the short description used in step tables.
func (step Step) Summary() string {
	switch step.Skill {
	case "quick-plan":
		return "Investigate feasibility before deciding to build."
	case "requirements-to-tickets":
		return "Split a feature brief into focused tickets."
	case "plan-review":
		return "Check whether a plan is ready to implement."
	case "pr-comment":
		return "Draft a focused review comment."
	case "to-clipboard":
		return "Copy the preceding response as Markdown."
	case "ticket-context":
		return "Understand the ticket and repository."
	case "ticket-to-plan":
		return "Create an implementation plan."
	case "next-commit":
		return "Implement one unit; commit separately."
	case "commit-message":
		return "Draft a message for staged changes."
	case "next-phase":
		return "Implement and commit an entire phase."
	case "review-branch":
		return "Find issues before merging."
	case "test-cases":
		return "Prepare manual tests to run separately."
	case "pr-description":
		return "Draft the pull request description."
	}
	return step.Returns
}
