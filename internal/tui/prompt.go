package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// prompt supplies content independently of the view and its input handling.
// Text is escaped before rendering; shortcuts appear only in the bottom banner.
type prompt struct {
	title, body      string
	shortcuts        string
	compactShortcuts string
	offset           int
}

func (m model) unsavedOverlay(background string) string {
	p := prompt{
		title:            "Unsaved changes",
		body:             unsavedPrompt,
		shortcuts:        "q Quit · s Save · d Discard changes · Esc Cancel",
		compactShortcuts: "q Quit · s save · d discard · Esc Cancel",
	}
	if m.refreshPending {
		p = prompt{
			title:            "Unsaved configuration",
			body:             "Refresh uses saved settings. Discard your draft to continue.",
			shortcuts:        "q Quit · d Discard draft and refresh · Esc Cancel",
			compactShortcuts: "q Quit · d refresh · Esc Cancel",
		}
	}
	return m.promptOverlay(background, p)
}

func promptWrap(text string, width int) []string {
	var rows []string
	for _, line := range strings.Split(text, "\n") {
		rows = append(rows, strings.Split(ansi.Hardwrap(ansi.Wrap(terminalText(line), width, ""), width, true), "\n")...)
	}
	return rows
}

func (m model) promptRows(p prompt, width, height int) []string {
	if width < 10 || height < 5 {
		text := p.compactShortcuts
		if text == "" {
			text = p.shortcuts
		}
		if text == "" {
			text = p.title + "\n" + p.body
		}
		rows := promptWrap(text, width)
		return rows[:min(len(rows), height)]
	}

	// Keep horizontal padding even when vertical space is scarce.
	inner := width - 6
	rule := func(left, right string) string {
		return m.style(left+strings.Repeat("─", width-2)+right, "muted")
	}
	line := func(text string) string {
		return m.style("│", "muted") + "  " + padLine(text, inner) + "  " + m.style("│", "muted")
	}
	var footer []string
	if p.shortcuts != "" {
		footer = promptWrap(p.shortcuts, inner)
		if len(footer)+4 > height && p.compactShortcuts != "" {
			footer = promptWrap(p.compactShortcuts, inner)
		}
		footer = clippedRows(footer, min(len(footer), height-4), inner)
	}

	var body []string
	titleHeight := 0
	if p.title != "" {
		for _, row := range promptWrap(p.title, inner) {
			body = append(body, m.sectionHeading(row, inner))
		}
	}
	if p.body != "" {
		if len(body) > 0 {
			body = append(body, "")
		}
		titleHeight = len(body)
		body = append(body, promptWrap(p.body, inner)...)
	}
	available := height - 2
	if len(footer) > 0 {
		available -= len(footer) + 1
	}
	if p.offset > 0 && titleHeight < available {
		content := body[titleHeight:]
		offset := min(p.offset, max(0, len(content)-(available-titleHeight)))
		body = append(body[:titleHeight:titleHeight], content[offset:]...)
	}
	// Use a blank row above and below the content whenever it fits.
	if len(body)+2 <= available {
		body = append([]string{""}, append(body, "")...)
	}
	body = clippedRows(body, available, inner)
	box := []string{rule("┌", "┐")}
	for _, row := range body {
		box = append(box, line(row))
	}
	if len(footer) > 0 {
		box = append(box, rule("├", "┤"))
		for _, row := range footer {
			box = append(box, line(m.style(row, "muted")))
		}
	}
	return append(box, rule("└", "┘"))
}

func (m model) promptOverlay(background string, p prompt) string {
	width, height := max(1, m.width), max(1, m.height)
	boxWidth := min(72, width)
	box := m.promptRows(p, boxWidth, height)
	left, top := (width-boxWidth)/2, (height-len(box))/2
	canvas := strings.Split(background, "\n")
	for len(canvas) < height {
		canvas = append(canvas, "")
	}
	for i := range canvas {
		canvas[i] = padLine(canvas[i], width)
	}
	for i, row := range box {
		base := canvas[top+i]
		canvas[top+i] = ansi.Cut(base, 0, left) + padLine(row, boxWidth) + ansi.Cut(base, left+boxWidth, width)
	}
	return strings.Join(canvas[:height], "\n")
}
