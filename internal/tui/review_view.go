package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/charmbracelet/x/ansi"
)

func (m model) reviewKey(key string) (tea.Model, tea.Cmd) {
	items := m.reviewItems()
	switch key {
	case "up", "k":
		m.reviewIndex = max(0, m.reviewIndex-1)
		m.reviewScroll = 0
	case "down", "j":
		m.reviewIndex = min(max(0, len(items)-1), m.reviewIndex+1)
		m.reviewScroll = 0
	case "pgup", "pgdown":
		width, height := m.viewportSize()
		rows, anchor := m.reviewTableRows(items, width)
		base := reviewBase(anchor, height)
		step := max(1, height-1)
		if key == "pgup" {
			step = -step
		}
		m.reviewScroll = min(max(0, len(rows)-height-base), max(0, m.reviewScroll+step))
	case "y", "Y":
		if len(items) > 0 {
			m.setReviewDialogs(nil)
			return m.apply()
		}
	case "n", "enter", "backspace":
		m.setReviewDialogs(nil)
		m.depart = false
		m.setNotice("Review canceled; draft preserved.", feedbackInfo)
		if len(items) == 0 {
			m.setNotice("No changes to apply.", feedbackInfo)
		}
		if m.applyRequest.Intent == install.Migrate {
			m.setNotice("Migration canceled; linked installations unchanged.", feedbackInfo)
		}
	}
	return m, nil
}

func (m model) reviewContextRows(item reviewItem, width int) []string {
	lines := slices.Clone(item.details)
	if item.group != "Remove" && item.provider != "" && slices.Contains(m.preview.Native.Overlaps, item.name) {
		lines = append(lines, "Native package overlap: "+m.preview.Native.Message)
	}
	var rows []string
	for _, line := range lines {
		rows = append(rows, m.textRows(line, width, 4, "muted")...)
	}
	return rows
}

func (m model) reviewRows(width int) []string {
	items := m.reviewItems()
	if len(items) == 0 {
		var rows []string
		for _, line := range promptWrap("No changes to apply", width) {
			rows = append(rows, m.sectionHeading(line, width))
		}
		return rows
	}
	_, height := m.viewportSize()
	rows, anchor := m.reviewTableRows(items, width)
	return workflowWindow(rows, reviewBase(anchor, height)+m.reviewScroll, height)
}

func (m model) reviewTableRows(items []reviewItem, width int) ([]string, int) {
	var lines []string
	_, height := m.viewportSize()
	if height > 8 {
		for _, line := range promptWrap("Review changes", width) {
			lines = append(lines, m.sectionHeading(line, width))
		}
		for _, line := range promptWrap("Review the pending installation and configuration changes.", width) {
			lines = append(lines, m.style(line, "muted"))
		}
		lines = append(lines, "")
	}
	stacked := width < 64
	changeWidth, agentWidth := 8, 13
	itemWidth := 9
	for _, item := range items {
		itemWidth = max(itemWidth, ansi.StringWidth(terminalText(item.name))+5)
	}
	itemWidth = min(itemWidth, 32, max(1, width/3))
	destinationWidth := max(1, width-changeWidth-itemWidth-agentWidth-4)
	header := "Change / Item / Agent / Destination"
	if !stacked {
		header = padLine("Change", changeWidth) + padLine("  Item", itemWidth) + "  " + padLine("Agent", agentWidth) + "  Destination"
	}
	for _, line := range promptWrap(header, width) {
		lines = append(lines, m.style(line, "muted"))
	}
	lines = append(lines, m.style(strings.Repeat("─", width), "muted"))
	anchor := 0
	for i, item := range items {
		if i == m.reviewIndex {
			anchor = len(lines)
		}
		agent := "All agents"
		if item.provider != "" {
			agent = providerName(item.provider)
		}
		if stacked {
			lines = append(lines, m.tableRecordRows(menuEntry{id: item.provider + "/" + item.name, label: item.name, description: "Change: " + item.group + " · Agent: " + agent, selected: i == m.reviewIndex}, width, itemWidth, true)...)
			if item.destination != "" {
				lines = append(lines, m.textRows("Destination: "+item.destination, width, 4, "muted")...)
			}
		} else {
			record := m.tableRecordRows(menuEntry{id: item.provider + "/" + item.name, label: item.name, description: agent, selected: i == m.reviewIndex}, itemWidth+2+agentWidth, itemWidth, false)
			destination := promptWrap(terminalText(item.destination), destinationWidth)
			for j := 0; j < max(len(record), len(destination)); j++ {
				change, left, right := "", "", ""
				if j == 0 {
					change = item.group
				}
				if j < len(record) {
					left = record[j]
				}
				if j < len(destination) {
					right = destination[j]
				}
				lines = append(lines, m.style(padLine(change, changeWidth), "muted")+padLine(left, itemWidth+2+agentWidth)+"  "+m.style(right, "muted"))
			}
		}
		lines = append(lines, m.reviewContextRows(item, width)...)
	}
	return lines, anchor
}

func (m model) reviewStatus() string {
	counts := map[string]int{}
	for _, item := range m.reviewItems() {
		counts[item.group]++
	}
	return fmt.Sprintf("%d to install · %d to remove · %d to change", counts["Install"], counts["Remove"], counts["Change"])
}

// Retain the selected label when introductory text would consume the body.
func reviewBase(anchor, height int) int {
	if anchor >= height {
		return anchor
	}
	return 0
}
