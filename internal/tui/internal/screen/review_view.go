package screen

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/layout"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/review"
)

func (m Screen) ReviewRows(width int) []string {
	items := m.ReviewItems()
	if len(items) == 0 {
		var rows []string
		for _, line := range render.WrapParagraphs("No changes to apply", width) {
			rows = append(rows, render.SectionHeading(line, width))
		}
		return rows
	}
	_, height := m.ViewportSize()
	rows, anchor := m.ReviewTableRows(items, width)
	return layout.Window(rows, ReviewBase(anchor, height)+m.ReviewScroll, height)
}

// Retain the selected label when introductory text would consume the body.
func ReviewBase(anchor, height int) int {
	if anchor >= height {
		return anchor
	}
	return 0
}

func (m Screen) ReviewTableRows(items review.Items, width int) ([]string, int) {
	_, height := m.ViewportSize()
	return items.TableRows(width, height, m.ReviewIndex, m.Preview.Native)
}
