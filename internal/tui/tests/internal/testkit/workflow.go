package testkit

import (
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
)

// CheckoutContent loads the editable catalog for tests of authored content.
func CheckoutContent(t *testing.T) workflow.Content {
	t.Helper()
	c, err := catalog.Load(SourceRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	content, err := workflow.Load(c)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

// FixtureContent provides linear and alternative paths for navigation tests.
func FixtureContent() workflow.Content {
	step := func(skill string) workflow.Step {
		return workflow.Step{
			Skill: skill, Description: "Run the selected skill with the current task.",
			When: "Use when the task is ready for this step.", Requires: "The current task and its inputs.",
			Prompt: "Use " + skill + " for <task>.", Returns: "Results for the next step.",
		}
	}
	context := step("ticket-context")
	context.Optional = true
	phase := step("next-phase")
	phase.Next = "Repeat for remaining phases; commits remain local."
	return workflow.Content{Guides: []workflow.Guide{
		{Name: "Plan a change", Purpose: "Plan and review a change.", Steps: []workflow.Step{context, step("ticket-to-plan"), step("plan-review")}},
		{Name: "Implement a plan", Purpose: "Choose an implementation path.", Steps: []workflow.Step{{Alternatives: []workflow.Path{
			{Name: "Work one unit at a time", Steps: []workflow.Step{step("next-commit"), step("commit-message")}},
			{Name: "Complete an entire phase", Steps: []workflow.Step{phase}},
		}}}},
	}}
}

func Workflow(t *testing.T) (app.Model, *FakeBackend) {
	t.Helper()
	m, b := Ready(t, false)
	c, err := catalog.Load(SourceRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	m.Catalog, m.Page = skills.FromCatalog(c), session.WorkflowsPage
	m.Status.Observed = map[string][]string{"codex": {"concise-output"}}
	return m, b
}
