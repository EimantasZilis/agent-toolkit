package render

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Prompt supplies content independently of the view and its input handling.
// Text is escaped before rendering; shortcuts appear only in the bottom banner.
type Prompt struct {
	Title, Body      string
	Shortcuts        string
	CompactShortcuts string
	Offset           int
}

// WrapParagraphs escapes and wraps each line while preserving paragraph breaks.
func WrapParagraphs(text string, width int) []string {
	var rows []string
	for _, line := range strings.Split(text, "\n") {
		rows = append(rows, strings.Split(ansi.Hardwrap(ansi.Wrap(TerminalText(line), width, ""), width, true), "\n")...)
	}
	return rows
}

func (p Prompt) rows(width, height int) []string {
	if width < 10 || height < 5 {
		text := p.CompactShortcuts
		if text == "" {
			text = p.Shortcuts
		}
		if text == "" {
			text = p.Title + "\n" + p.Body
		}
		rows := WrapParagraphs(text, width)
		return rows[:min(len(rows), height)]
	}

	// Keep horizontal padding even when vertical space is scarce.
	inner := width - 6
	rule := func(left, right string) string {
		return Style(left+strings.Repeat("─", width-2)+right, "muted")
	}
	line := func(text string) string {
		return Style("│", "muted") + "  " + PadLine(text, inner) + "  " + Style("│", "muted")
	}
	var footer []string
	if p.Shortcuts != "" {
		footer = WrapParagraphs(p.Shortcuts, inner)
		if len(footer)+4 > height && p.CompactShortcuts != "" {
			footer = WrapParagraphs(p.CompactShortcuts, inner)
		}
		footer = ClippedRows(footer, min(len(footer), height-4), inner)
	}

	var body []string
	titleHeight := 0
	if p.Title != "" {
		for _, row := range WrapParagraphs(p.Title, inner) {
			body = append(body, SectionHeading(row, inner))
		}
	}
	if p.Body != "" {
		if len(body) > 0 {
			body = append(body, "")
		}
		titleHeight = len(body)
		body = append(body, WrapParagraphs(p.Body, inner)...)
	}
	available := height - 2
	if len(footer) > 0 {
		available -= len(footer) + 1
	}
	if p.Offset > 0 && titleHeight < available {
		content := body[titleHeight:]
		offset := min(p.Offset, max(0, len(content)-(available-titleHeight)))
		body = append(body[:titleHeight:titleHeight], content[offset:]...)
	}
	// Use a blank row above and below the content whenever it fits.
	if len(body)+2 <= available {
		body = append([]string{""}, append(body, "")...)
	}
	body = ClippedRows(body, available, inner)
	box := []string{rule("┌", "┐")}
	for _, row := range body {
		box = append(box, line(row))
	}
	if len(footer) > 0 {
		box = append(box, rule("├", "┤"))
		for _, row := range footer {
			box = append(box, line(Style(row, "muted")))
		}
	}
	return append(box, rule("└", "┘"))
}

// Overlay centers the prompt over the visible background.
func (p Prompt) Overlay(background string, width, height int) string {
	width, height = max(1, width), max(1, height)
	boxWidth := min(72, width)
	box := p.rows(boxWidth, height)
	left, top := (width-boxWidth)/2, (height-len(box))/2
	canvas := strings.Split(background, "\n")
	for len(canvas) < height {
		canvas = append(canvas, "")
	}
	for i := range canvas {
		canvas[i] = PadLine(canvas[i], width)
	}
	for i, row := range box {
		base := canvas[top+i]
		canvas[top+i] = ansi.Cut(base, 0, left) + PadLine(row, boxWidth) + ansi.Cut(base, left+boxWidth, width)
	}
	return strings.Join(canvas[:height], "\n")
}
