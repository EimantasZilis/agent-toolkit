package tui

func (m model) overviewBlocks() []contentBlock {
	blocks := m.agentBlocks()
	if m.settingsDetails {
		blocks = append(blocks, paragraph(""), heading("Storage"))
		if m.saved.SharedStorage {
			blocks = append(blocks, labelled("Shared Markdown output", outputDescription(m.saved.Output)), labelled("Layout", storageLayout(m.saved)))
		} else {
			blocks = append(blocks, labelled("Markdown output", "Configured per LLM"))
		}
		blocks = append(blocks, paragraph(""), heading("Source"), contentBlock{kind: valueBlock, text: "Development checkout"}, paragraph(m.root), paragraph(""), paragraph("Refresh reads the current Development working tree, including uncommitted edits."))
	}
	for _, b := range []contentBlock{paragraph(m.status.Native.Message), {text: m.notice, role: m.projectStatus().role}, {text: m.err, role: "error"}} {
		if b.text != "" {
			blocks = append(blocks, paragraph(""), b)
		}
	}
	return blocks
}
func (m model) overviewLines() []string { return contentLines(m.overviewBlocks()) }
