// Package labels supplies shared display names for installation settings.
package labels

// Provider returns the display name for an agent ID.
func Provider(id string) string {
	if id == "codex" {
		return "Codex"
	}
	if id == "claude" {
		return "Claude Code"
	}
	return id
}

// StorageLayout describes the configured artifact directory pattern.
func StorageLayout(output string) string {
	path := "<repo-root>/<skill>/<branch>/"
	if output != "" {
		path = output + "/<repo>/<skill>/<branch>/"
	}
	return path
}

// Output describes a configured Markdown output location.
func Output(path string) string {
	if path == "" {
		return "Repository output"
	}
	return path
}
