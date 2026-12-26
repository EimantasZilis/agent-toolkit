package testkit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
)

func FinishDialogs(t *testing.T, m app.Model) app.Model {
	t.Helper()
	for len(m.Dialogs) > 0 {
		key := "y"
		if len(m.ReviewItems()) == 0 {
			key = "enter"
		}
		next, cmd := Press(m, key)
		m = next
		if cmd != nil {
			m, _ = Complete(m, cmd)
		}
	}
	if m.Err != "" {
		t.Fatal(m.Err)
	}
	return m
}

func SelectionCatalog() skills.Catalog {
	return skills.Catalog{
		{Name: "ticket-to-plan", Category: "scoping", Helpers: []string{"plan-review"}},
		{Name: "plan-review", Category: "review"},
		{Name: "commit-message", Category: "productivity"},
		{Name: "concise-output", Category: "productivity"},
	}
}

func Installation(t *testing.T) (app.Model, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := SourceRoot(t)
	toolkit := filepath.Join(root, "toolkit")
	if err := os.Mkdir(toolkit, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(toolkit, ".agents"), os.DirFS(filepath.Join(source, ".agents"))); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"MARKDOWN_OUTPUT_PATH", "AGENT_TOOLKIT_FAIL_STATE", "AGENT_TOOLKIT_FAIL_PROVIDER", "AGENT_TOOLKIT_INTERRUPT_PROVIDER"} {
		t.Setenv(key, "")
	}
	t.Setenv("AGENT_TOOLKIT_HOME", toolkit)
	t.Setenv("HOME", root)
	t.Setenv("AGENTS_HOME", filepath.Join(root, "agents"))
	t.Setenv("CODEX_HOME", filepath.Join(root, "codex"))
	t.Setenv("CLAUDE_HOME", filepath.Join(root, "claude"))
	service, err := install.New(toolkit, install.Homes{Agents: filepath.Join(root, "agents"), Codex: filepath.Join(root, "codex"), Claude: filepath.Join(root, "claude")})
	if err != nil {
		t.Fatal(err)
	}
	m := app.New(service, toolkit)
	next, _ := m.Update(m.Init()())
	m = next.(app.Model)
	if m.Err != "" {
		t.Fatal(m.Err)
	}
	m.BeginInstallation()
	// Selection integration uses repo-local output; output creation has its own tests.
	m.GlobalOutput, m.Draft.Output = false, ""
	return m, root
}

func SaveFixture(t *testing.T, m app.Model) app.Model {
	t.Helper()
	m, cmd := m.StartSave()
	if cmd == nil {
		t.Fatalf("save did not start: %s", m.Err)
	}
	m, _ = Complete(m, cmd)
	if m.Err != "" {
		t.Fatal(m.Err)
	}
	m = FinishDialogs(t, m)
	if m.Err != "" || m.Working() {
		t.Fatalf("apply: %s", m.Err)
	}
	return m
}

func AssertFile(t *testing.T, path string, exists bool) {
	t.Helper()
	_, err := os.Stat(path)
	if exists && err != nil {
		t.Fatal(err)
	}
	if !exists && !os.IsNotExist(err) {
		t.Fatalf("path still exists or is inaccessible: %s: %v", path, err)
	}
}
