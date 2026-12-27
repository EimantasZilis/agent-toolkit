package testkit

import (
	"slices"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
)

// Content loads the source checkout's workflow fixtures.
func Content(t *testing.T) workflow.Content {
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

func Workflow(t *testing.T) (app.Model, *FakeBackend) {
	t.Helper()
	m, b := Ready(t, false)
	c, err := catalog.Load(SourceRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	m.Catalog, m.Page = skills.FromCatalog(c), session.WorkflowsPage
	m.Status.Observed = map[string][]string{"codex": {"concise-output"}}
	m.WorkflowIndex = slices.IndexFunc(m.Guides, func(w workflow.Guide) bool { return w.Name == "Plan a change" })
	m.Cursor = m.WorkflowIndex
	return m, b
}
