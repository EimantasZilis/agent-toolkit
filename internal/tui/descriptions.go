package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// descriptionRows keeps supporting text muted and indented through wrapping.
// Checkbox rows and editable paths remain interactive content.
func (m model) descriptionRows(line string, width int) ([]string, bool) {
	if !strings.HasPrefix(line, "    ") {
		return nil, false
	}

	text := strings.TrimLeft(line, " ")
	for _, prefix := range []string{"[x]", "[ ]", "[-]", "Path:"} {
		if strings.HasPrefix(text, prefix) {
			return nil, false
		}
	}
	return m.indentedRows(line, width, "muted"), true
}

func (m model) indentedRows(line string, width int, role string) []string {
	text := strings.TrimLeft(line, " ")
	indent := min(len(line)-len(text), max(0, width-1))
	prefix := strings.Repeat(" ", indent)
	wrapped := ansi.Hardwrap(ansi.Wrap(terminalText(text), max(1, width-indent), ""), max(1, width-indent), true)
	rows := strings.Split(wrapped, "\n")
	for i, row := range rows {
		rows[i] = m.style(prefix+row, role)
	}
	return rows
}

func providerDescription(id string) string {
	if id == "codex" {
		return "Install skills and AGENTS.md guidance for Codex."
	}
	return "Install skills and CLAUDE.md guidance for Claude Code."
}

func installationDescription(action string) string {
	switch action {
	case "Set up installation":
		return "Choose agents and skills for your first installation."
	case "Change agents and skills":
		return "Add or remove agents and choose their skills."
	case "Migrate linked installation":
		return "Convert verified linked skills into managed copies."
	case "Add agent":
		return "Choose skills, then review before applying."
	case "Global settings":
		return "Configure coding guidance, documentation guidance, and concise replies across repositories."
	case "Manage skills":
		return "Add or remove skills for this agent."
	case "Remove toolkit from this agent":
		return "Remove toolkit-managed skills and guidance; keep the agent application."
	case "Uninstall":
		return "Remove managed skills, guidance, and saved settings."
	}
	return ""
}
