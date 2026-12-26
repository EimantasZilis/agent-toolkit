// Package render lays out and styles terminal content.
package render

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Kind identifies the presentation of a content block.
type Kind uint8

const (
	ParagraphBlock Kind = iota
	HeadingBlock
	ValueBlock
	LabelledBlock
	PromptBlock
	MenuBlock
	FieldBlock
	FieldHeaderBlock
	SkillBlock
)

// Entry describes a selectable table record.
type Entry struct {
	ID, Label, Description string
	Selected               bool
}

// Block describes one piece of page content before layout.
type Block struct {
	Kind              Kind
	Text, Label, Role string
	Indent            int
	Entry             Entry
}

// Content holds wrapped rows and the bounds of the selected record.
type Content struct {
	Rows                       []string
	SelectedID                 string
	SelectedStart, SelectedEnd int // half-open bounds; no selection when ID is empty
}

// Heading creates a section title.
func Heading(text string) Block { return Block{Kind: HeadingBlock, Text: text} }

// Paragraph creates a block of body text.
func Paragraph(text string) Block { return Block{Text: text} }

// Labelled pairs a field label with its value.
func Labelled(label, text string) Block {
	return Block{Kind: LabelledBlock, Label: label, Text: text}
}

// MenuItem creates a selectable menu record.
func MenuItem(id, label, description string, selected bool) Block {
	return Block{Kind: MenuBlock, Entry: Entry{id, label, description, selected}}
}

// Lines is an unstyled projection for summaries and diagnostics. Rendering
// consumes the blocks directly; this projection is never parsed back into layout.
func Lines(blocks []Block) []string {
	var lines []string
	for _, b := range blocks {
		switch b.Kind {
		case MenuBlock, FieldBlock:
			lines = append(lines, MarkedLabel(b.Entry.Selected, b.Entry.Label)+"\t"+b.Entry.Description)
		case FieldHeaderBlock:
			lines = append(lines, "    "+b.Label+"\t"+b.Text)
		case LabelledBlock:
			lines = append(lines, strings.Repeat(" ", b.Indent)+b.Label+": "+b.Text)
		case PromptBlock:
			lines = append(lines, "Example prompt", "> "+b.Text)
		default:
			lines = append(lines, strings.Repeat(" ", b.Indent)+b.Text)
		}
	}
	return lines
}

// Blocks returns selection metadata at the same time as wrapped rows.
// Neither record identity nor scrolling depends on visible focus characters.
func Blocks(blocks []Block, width int, menuHeading string) Content {
	width = max(1, width)
	menuHeading = TerminalText(menuHeading)
	result := Content{}
	labelWidth := ansi.StringWidth(menuHeading) + 2
	descriptions := false
	for _, b := range blocks {
		if b.Kind == MenuBlock {
			descriptions = descriptions || b.Entry.Description != ""
			labelWidth = max(labelWidth, 2+ansi.StringWidth(TerminalText(b.Entry.Label)))
		}
	}
	labelWidth = min(labelWidth+menuLabelPadding, width/2)
	headerShown := false
	for _, b := range blocks {
		var rows []string
		switch b.Kind {
		case MenuBlock:
			if !headerShown {
				text := "  " + menuHeading
				if descriptions {
					if width < 54 {
						text += " / Description"
					} else {
						text = PadLine(text, labelWidth) + "  Description"
					}
				}
				result.Rows = append(result.Rows, Style(ansi.Truncate(text, width, ""), "muted"), Style(strings.Repeat("─", width), "muted"))
				headerShown = true
			}
			rows = RecordRows(b.Entry, width, labelWidth, width < 54 || !descriptions)
		case FieldHeaderBlock:
			rows = guidanceHeaderRows(b.Label, b.Text, width)
		case FieldBlock:
			rows = guidanceTableRows(b.Entry, width)
		case PromptBlock:
			rows = TextRows("Example prompt", width, 0, "muted")
			rows = append(rows, exampleQuoteRows(b.Text, b.Indent, width)...)
		case LabelledBlock:
			rows = TextRows(b.Label+": "+b.Text, width, b.Indent, "muted")
		case SkillBlock:
			// Skill table layout remains specialized; focus is explicit metadata.
			role := b.Role
			if b.Entry.Selected {
				role = "selected"
			}
			rows = strings.Split(ansi.Hardwrap(Style(TerminalText(b.Text), role), width, true), "\n")
		default:
			role := b.Role
			if role == "" {
				role = "muted"
			}
			if b.Kind == HeadingBlock {
				for _, line := range wrap(b.Text, width) {
					rows = append(rows, SectionHeading(line, width))
				}
			} else {
				if b.Kind == ValueBlock {
					role = "value"
				}
				rows = TextRows(b.Text, width, b.Indent, role)
			}
		}
		if b.Entry.Selected {
			result.SelectedID = b.Entry.ID
			result.SelectedStart = len(result.Rows)
			result.SelectedEnd = len(result.Rows) + len(rows)
		}
		result.Rows = append(result.Rows, rows...)
	}
	return result
}

func wrap(text string, width int) []string {
	return strings.Split(ansi.Hardwrap(ansi.Wrap(TerminalText(text), max(1, width), ""), max(1, width), true), "\n")
}

// SelectionOffset shows the entire record when it fits. Oversized records start
// at their label so users can identify them before scrolling their remainder.
func (r Content) SelectionOffset(height int) int {
	if r.SelectedID == "" || height <= 0 {
		return 0
	}
	if r.SelectedEnd-r.SelectedStart > height {
		return r.SelectedStart
	}
	margin := min(1, height-(r.SelectedEnd-r.SelectedStart))
	return max(0, r.SelectedEnd-height+margin)
}
