// Package workflow defines the curated skill guides used by the TUI.
package workflow

import "slices"

// Step invokes a skill or offers alternative paths. Skill steps describe
// when to use them independently of whether they are optional.
type Step struct {
	Description, Skill, When, Prompt, Requires, Returns, Next string
	Optional                                                  bool
	Alternatives                                              []Path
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
