package tui

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// inputActive identifies free-text entry, never confirmation choices.
func (m model) inputActive() bool {
	return !m.busy && !m.help && !m.unsaved &&
		!m.conflictReview && !m.errorReview && len(m.dialogs) == 0 &&
		(m.editingSearch || m.editingPath)
}

// filterProviders includes only agents visible in this Skills view.
func (m model) filterProviders() []string {
	if m.page != skillsPage || m.busy || m.help || m.unsaved || m.conflictReview || m.errorReview || len(m.dialogs) > 0 {
		return nil
	}
	var ids []string
	for _, id := range m.enabledProviders() {
		if m.workflowSetup && !slices.Contains(m.workflowTargets, id) {
			continue
		}
		if strings.TrimSpace(m.searches[id]) != "" || (m.editingSearch && m.searchProvider == id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m model) focusedSearchProvider() string {
	return m.provider()
}

func (m model) fieldVisible() bool { return m.inputActive() || len(m.filterProviders()) > 0 }

func (m model) inputHeight() int {
	if m.inputActive() && m.editingPath {
		return 2
	}
	if count := len(m.filterProviders()); count > 0 {
		return count + 1
	}
	return 0
}

func (m model) filterRows(width int) []string {
	if m.editingPath {
		return []string{m.inputRow(width)}
	}
	var rows []string
	for _, id := range m.filterProviders() {
		if m.editingSearch && id == m.searchProvider {
			rows = append(rows, m.inputRow(width))
			continue
		}
		label := providerName(id) + " filter: "
		if id == m.focusedSearchProvider() {
			label = providerName(id) + " filter (focused): "
		}
		label = ansi.Truncate(label, max(0, width-2), "")
		value := ansi.Truncate(terminalText(m.searches[id]), max(1, width-ansi.StringWidth(label)), "…")
		rows = append(rows, m.style(label, "muted")+m.style(value, "value"))
	}
	return rows
}

// inputRow scrolls the value horizontally around its cursor rather than wrapping.
func (m model) inputRow(width int) string {
	label, value, position := "Search skills: "+providerName(m.searchProvider)+": ", m.searches[m.searchProvider], 0
	position = len([]rune(value))
	if m.editingPath {
		label, value, position = "Output path: ", m.outputPath, m.pathCursor
	}
	runes := []rune(value)
	position = min(max(0, position), len(runes))
	label = ansi.Truncate(label, max(0, width-2), "")
	room := max(1, width-ansi.StringWidth(label))
	before := terminalText(string(runes[:position]))
	after := terminalText(string(runes[position:]))
	for ansi.StringWidth(before) >= room {
		_, size := utf8.DecodeRuneInString(before)
		before = before[size:]
	}
	field := before + "│" + ansi.Truncate(after, max(0, room-ansi.StringWidth(before)-1), "")
	return m.style(label, "value") + m.style(field, "selected")
}

func (m model) compactInputView(width, height int) string {
	fields := m.filterRows(width)
	ids := m.filterProviders()
	preferred := m.focusedSearchProvider()
	if m.editingSearch {
		preferred = m.searchProvider
	}
	if index := slices.Index(ids, preferred); index > 0 {
		fields[0], fields[index] = fields[index], fields[0]
	}
	capacity := min(len(fields), max(1, height-3))
	fields = fields[:capacity]
	if len(ids) > capacity {
		suffix := " · +1 filter"
		fields[0] = ansi.Truncate(fields[0], max(0, width-ansi.StringWidth(suffix)), "…") + ansi.Truncate(suffix, width, "")
	}
	rows := []string{}
	if height >= 3 {
		rows = append(rows, m.navigationHeader(width))
	}
	bodyHeight := max(0, height-len(rows)-len(fields)-1)
	body := m.bodyRows(width)
	start := min(m.viewOffset(), max(0, len(body)-bodyHeight))
	for i := 0; i < bodyHeight; i++ {
		row := ""
		if start+i < len(body) {
			row = body[start+i]
		}
		rows = append(rows, row)
	}
	rows = append(rows, fields...)
	if len(rows) < height {
		rows = append(rows, m.style(padLine(m.inputShortcuts(width), width), "muted"))
	}
	return strings.Join(rows, "\n")
}

func (m model) inputShortcuts(width int) string {
	if !m.inputActive() {
		return m.shortcuts()
	}
	if width < 30 {
		return footerShortcuts("↵ OK", "Esc → q Quit", width)
	}
	if width < 65 {
		return footerShortcuts("↵ accept · Esc restore · ^U clear", "Esc → q Quit", width)
	}
	return footerShortcuts(m.pageShortcuts(), "Esc → q Quit", width)
}
