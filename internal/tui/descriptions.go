package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// textRows applies explicit layout indentation after escaping source text.
func (m model) textRows(text string, width, indent int, role string) []string {
	indent = min(max(0, indent), max(0, width-1))
	prefix := strings.Repeat(" ", indent)
	available := max(1, width-indent)
	wrapped := ansi.Hardwrap(ansi.Wrap(terminalText(text), available, ""), available, true)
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

func installationDescription(action agentAction) string {
	switch action {
	case migrateAction:
		return "Convert verified linked skills into managed copies."
	case addAgentAction:
		return "Choose skills, then review before applying."
	case instructionsAction:
		return "Configure coding guidance, documentation guidance, and concise replies across repositories."
	case manageSkillsAction:
		return "Add or remove skills for this agent."
	case removeAgentAction:
		return "Remove toolkit-managed skills and guidance; keep the agent application."
	}
	return ""
}
