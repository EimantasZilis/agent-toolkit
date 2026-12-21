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
		base := max(0, anchor-height+2)
		step := max(1, height-1)
		if key == "pgup" {
			step = -step
		}
		m.reviewScroll = min(max(0, len(rows)-height-base), max(0, m.reviewScroll+step))
	case "y", "Y":
		if len(items) > 0 {
			m.dialogs = nil
			return m.apply()
		}
	case "n", "enter", "backspace":
		m.dialogs = nil
		m.depart = false
		m.scroll, m.manualScroll = 0, false
		m.notice = "Review canceled; draft preserved."
		if len(items) == 0 {
			m.notice = "No changes to apply."
		}
		if m.applyRequest.Intent == install.Migrate {
			m.notice = "Migration canceled; linked installations unchanged."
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
		rows = append(rows, m.indentedRows("    "+line, width, "muted")...)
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
	return workflowWindow(rows, max(0, anchor-height+2)+m.reviewScroll, height)
}

func (m model) reviewTableRows(items []reviewItem, width int) ([]string, int) {
	var lines []string
	for _, line := range promptWrap("Review changes", width) {
		lines = append(lines, m.sectionHeading(line, width))
	}
	for _, line := range promptWrap("Review the pending installation and configuration changes.", width) {
		lines = append(lines, m.style(line, "muted"))
	}
	lines = append(lines, "")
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
		if i == m.reviewIndex && i > 0 {
			anchor = len(lines)
		}
		agent := "All agents"
		if item.provider != "" {
			agent = providerName(item.provider)
		}
		if stacked {
			lines = append(lines, m.tableRecordRows(row(i == m.reviewIndex, item.name), "Change: "+item.group+" · Agent: "+agent, width, itemWidth, true)...)
			if item.destination != "" {
				lines = append(lines, m.indentedRows("    Destination: "+item.destination, width, "muted")...)
			}
		} else {
			record := m.tableRecordRows(row(i == m.reviewIndex, item.name), agent, itemWidth+2+agentWidth, itemWidth, false)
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

func (m model) reviewShortcuts() string {
	items := m.reviewItems()
	if len(items) == 0 {
		return "Enter/Esc back"
	}
	var actions []string
	if len(items) > 1 {
		actions = append(actions, "↑↓ select")
	}
	width, height := m.viewportSize()
	rows, _ := m.reviewTableRows(items, width)
	if len(rows) > height {
		actions = append(actions, "PgUp/PgDn scroll")
	}
	return strings.Join(append(actions, "Esc back"), " · ")
}

func (m model) reviewStatus() string {
	counts := map[string]int{}
	for _, item := range m.reviewItems() {
		counts[item.group]++
	}
	return fmt.Sprintf("%d to install · %d to remove · %d to change", counts["Install"], counts["Remove"], counts["Change"])
}
