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
	return step.Description
}
