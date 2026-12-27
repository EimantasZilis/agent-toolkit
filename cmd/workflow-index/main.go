// Command workflow-index refreshes the generated table in the workflow guide.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
)

func main() {
	if err := update(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func update() error {
	const path = "docs/usage/workflows.md"
	const start = "<!-- workflow-index:start -->\n"
	const end = "<!-- workflow-index:end -->"
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	before, rest, found := strings.Cut(string(data), start)
	_, after, closed := strings.Cut(rest, end)
	if !found || !closed {
		return fmt.Errorf("%s: missing workflow index markers", path)
	}
	c, err := catalog.Load(".")
	if err != nil {
		return err
	}
	content, err := workflow.Load(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(before+start+workflow.IndexTable(content.Guides)+end+after), 0644)
}
