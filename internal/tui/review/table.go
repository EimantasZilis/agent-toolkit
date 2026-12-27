package review

import (
	"fmt"
	"slices"
	"strings"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/charmbracelet/x/ansi"
)

func contextRows(item item, native install.NativeOverlap, width int) []string {
	lines := slices.Clone(item.details)
	if item.Group != "Remove" && item.provider != "" && slices.Contains(native.Overlaps, item.name) {
		lines = append(lines, "Native package overlap: "+native.Message)
	}
	var rows []string
	for _, line := range lines {
		rows = append(rows, render.TextRows(line, width, 4, "muted")...)
	}
	return rows
}

// TableRows renders all rows and returns the selected row position.
func (items Items) TableRows(width, height, selected int, native install.NativeOverlap) ([]string, int) {
	var lines []string
	if height > 8 {
		for _, line := range render.WrapParagraphs("Review changes", width) {
			lines = append(lines, render.SectionHeading(line, width))
		}
		for _, line := range render.WrapParagraphs("Review the pending installation and configuration changes.", width) {
			lines = append(lines, render.Style(line, "muted"))
		}
		lines = append(lines, "")
	}
	stacked := width < 64
	changeWidth, agentWidth := 8, 13
	itemWidth := 9
	for _, item := range items {
		itemWidth = max(itemWidth, ansi.StringWidth(render.TerminalText(item.name))+5)
	}
	itemWidth = min(itemWidth, 32, max(1, width/3))
	destinationWidth := max(1, width-changeWidth-itemWidth-agentWidth-4)
	header := "Change / Item / Agent / Destination"
	if !stacked {
		header = render.PadLine("Change", changeWidth) + render.PadLine("  Item", itemWidth) + "  " + render.PadLine("Agent", agentWidth) + "  Destination"
	}
	for _, line := range render.WrapParagraphs(header, width) {
		lines = append(lines, render.Style(line, "muted"))
	}
	lines = append(lines, render.Style(strings.Repeat("─", width), "muted"))
	anchor := 0
	for i, item := range items {
		if i == selected {
			anchor = len(lines)
		}
		agent := "All agents"
		if item.provider != "" {
			agent = labels.Provider(item.provider)
		}
		if stacked {
			lines = append(lines, render.RecordRows(render.Entry{ID: item.provider + "/" + item.name, Label: item.name, Description: "Change: " + item.Group + " · Agent: " + agent, Selected: i == selected}, width, itemWidth, true)...)
			if item.destination != "" {
				lines = append(lines, render.TextRows("Destination: "+item.destination, width, 4, "muted")...)
			}
		} else {
			record := render.RecordRows(render.Entry{ID: item.provider + "/" + item.name, Label: item.name, Description: agent, Selected: i == selected}, itemWidth+2+agentWidth, itemWidth, false)
			destination := render.WrapParagraphs(render.TerminalText(item.destination), destinationWidth)
			for j := 0; j < max(len(record), len(destination)); j++ {
				change, left, right := "", "", ""
				if j == 0 {
					change = item.Group
				}
				if j < len(record) {
					left = record[j]
				}
				if j < len(destination) {
					right = destination[j]
				}
				lines = append(lines, render.Style(render.PadLine(change, changeWidth), "muted")+render.PadLine(left, itemWidth+2+agentWidth)+"  "+render.Style(right, "muted"))
			}
		}
		lines = append(lines, contextRows(item, native, width)...)
	}
	return lines, anchor
}

// Status summarizes the number of changes in each group.
func (items Items) Status() string {
	counts := map[string]int{}
	for _, item := range items {
		counts[item.Group]++
	}
	return fmt.Sprintf("%d to install · %d to remove · %d to change", counts["Install"], counts["Remove"], counts["Change"])
}
