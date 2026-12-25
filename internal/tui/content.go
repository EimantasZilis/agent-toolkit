package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type blockKind uint8

const (
	paragraphBlock blockKind = iota
	headingBlock
	valueBlock
	labelledBlock
	promptBlock
	menuBlock
	fieldBlock
	fieldHeaderBlock
	skillBlock
)

type menuEntry struct {
	id, label, description string
	selected               bool
}

type contentBlock struct {
	kind              blockKind
	text, label, role string
	indent            int
	entry             menuEntry
}

type renderedContent struct {
	rows                       []string
	selectedID                 string
	selectedStart, selectedEnd int // half-open bounds; no selection when ID is empty
}

func heading(text string) contentBlock   { return contentBlock{kind: headingBlock, text: text} }
func paragraph(text string) contentBlock { return contentBlock{text: text} }
func labelled(label, text string) contentBlock {
	return contentBlock{kind: labelledBlock, label: label, text: text}
}
func menuItem(id, label, description string, selected bool) contentBlock {
	return contentBlock{kind: menuBlock, entry: menuEntry{id, label, description, selected}}
}

// contentLines is an unstyled projection for summaries and diagnostics. Rendering
// consumes the blocks directly; this projection is never parsed back into layout.
func contentLines(blocks []contentBlock) []string {
	var lines []string
	for _, b := range blocks {
		switch b.kind {
		case menuBlock, fieldBlock:
			lines = append(lines, row(b.entry.selected, b.entry.label)+"\t"+b.entry.description)
		case fieldHeaderBlock:
			lines = append(lines, "    "+b.label+"\t"+b.text)
		case labelledBlock:
			lines = append(lines, strings.Repeat(" ", b.indent)+b.label+": "+b.text)
		case promptBlock:
			lines = append(lines, "Example prompt", "> "+b.text)
		default:
			lines = append(lines, strings.Repeat(" ", b.indent)+b.text)
		}
	}
	return lines
}

// renderContent returns selection metadata at the same time as wrapped rows.
// Neither record identity nor scrolling depends on visible focus characters.
func (m model) renderContent(blocks []contentBlock, width int, menuHeading string) renderedContent {
	width = max(1, width)
	menuHeading = terminalText(menuHeading)
	result := renderedContent{}
	labelWidth := ansi.StringWidth(menuHeading) + 2
	descriptions := false
	for _, b := range blocks {
		if b.kind == menuBlock {
			descriptions = descriptions || b.entry.description != ""
			labelWidth = max(labelWidth, 2+ansi.StringWidth(terminalText(b.entry.label)))
		}
	}
	labelWidth = min(labelWidth+menuLabelPadding, width/2)
	headerShown := false
	for _, b := range blocks {
		var rows []string
		switch b.kind {
		case menuBlock:
			if !headerShown {
				text := "  " + menuHeading
				if descriptions {
					if width < 54 {
						text += " / Description"
					} else {
						text = padLine(text, labelWidth) + "  Description"
					}
				}
				result.rows = append(result.rows, m.style(ansi.Truncate(text, width, ""), "muted"), m.style(strings.Repeat("─", width), "muted"))
				headerShown = true
			}
			rows = m.tableRecordRows(b.entry, width, labelWidth, width < 54 || !descriptions)
		case fieldHeaderBlock:
			rows = m.guidanceHeaderRows(b.label, b.text, width)
		case fieldBlock:
			rows = m.guidanceTableRows(b.entry, width)
		case promptBlock:
			rows = m.textRows("Example prompt", width, 0, "muted")
			rows = append(rows, m.exampleQuoteRows(b.text, b.indent, width)...)
		case labelledBlock:
			rows = m.textRows(b.label+": "+b.text, width, b.indent, "muted")
		case skillBlock:
			// Skill table layout remains specialized; focus is explicit metadata.
			role := b.role
			if b.entry.selected {
				role = "selected"
			}
			rows = strings.Split(ansi.Hardwrap(m.style(terminalText(b.text), role), width, true), "\n")
		default:
			role := b.role
			if role == "" {
				role = "muted"
			}
			if b.kind == headingBlock {
				for _, line := range wrapContent(b.text, width) {
					rows = append(rows, m.sectionHeading(line, width))
				}
			} else {
				if b.kind == valueBlock {
					role = "value"
				}
				rows = m.textRows(b.text, width, b.indent, role)
			}
		}
		if b.entry.selected {
			result.selectedID = b.entry.id
			result.selectedStart = len(result.rows)
			result.selectedEnd = len(result.rows) + len(rows)
		}
		result.rows = append(result.rows, rows...)
	}
	return result
}

func wrapContent(text string, width int) []string {
	return strings.Split(ansi.Hardwrap(ansi.Wrap(terminalText(text), max(1, width), ""), max(1, width), true), "\n")
}

// selectionOffset shows the entire record when it fits. Oversized records start
// at their label so users can identify them before scrolling their remainder.
func (r renderedContent) selectionOffset(height int) int {
	if r.selectedID == "" || height <= 0 {
		return 0
	}
	if r.selectedEnd-r.selectedStart > height {
		return r.selectedStart
	}
	margin := min(1, height-(r.selectedEnd-r.selectedStart))
	return max(0, r.selectedEnd-height+margin)
}
