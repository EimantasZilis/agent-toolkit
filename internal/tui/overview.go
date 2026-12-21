package tui

func (m model) overviewLines() []string {
	general := m.agentLines()
	if m.settingsDetails {
		general = append(general, "", "Storage")
		if m.saved.SharedStorage {
			general = append(general, "Shared Markdown output: "+outputDescription(m.saved.Output), "Layout: "+storageLayout(m.saved))
		} else {
			general = append(general, "Markdown output: Configured per LLM")
		}
		general = append(general, "", "Source", "Development checkout", m.root)
		general = append(general, "", "Refresh reads the current Development working tree, including uncommitted edits.")
	}
	for _, message := range []string{m.status.Native.Message, m.notice, m.err} {
		if message != "" {
			general = append(general, "", message)
		}
	}

	return general
}

func (m model) overviewRows(width int) []string {
	return m.menuTableRows(m.overviewLines(), width, "Action")
}
