package tui

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// inputActive identifies free-text entry, never confirmation choices.
func (m model) inputActive() bool {
	return !m.working() && m.overlay == noOverlay && (m.editingSearch || m.editingPath)
}

// filterProviders includes only agents visible in this Skills view.
func (m model) filterProviders() []string {
	if m.page != skillsPage || m.working() || m.overlay != noOverlay {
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

func (m model) compactView(g screenLayout) string {
	rows := []string{}
	if g.header {
		rows = append(rows, m.navigationHeader(g.bodyWidth))
	}
	rendered := m.bodyContent(g.bodyWidth)
	start := m.contentOffset(rendered, g.bodyHeight)
	if m.workflowVisible() || m.skillsPreviewVisible() || m.reviewVisible() {
		start = 0
	}
	rows = append(rows, workflowWindow(rendered.rows, start, g.bodyHeight)...)
	if g.fields > 0 {
		fields := m.filterRows(g.bodyWidth)
		ids := m.filterProviders()
		preferred := m.focusedSearchProvider()
		if m.editingSearch {
			preferred = m.searchProvider
		}
		if index := slices.Index(ids, preferred); index > 0 {
			fields[0], fields[index] = fields[index], fields[0]
		}
		rows = append(rows, fields[:min(g.fields, len(fields))]...)
	}
	if g.status {
		status := m.statusLine(g.bodyWidth)
		if m.overlay == reviewOverlay {
			status = m.style("[y/N]", "accent")
		}
		rows = append(rows, status)
	}
	if g.help {
		shortcuts := m.shortcuts()
		if m.overlay == reviewOverlay && len(m.reviewItems()) > 0 && !g.status {
			shortcuts = "[y/N]"
			if g.bodyWidth >= 15 {
				shortcuts = quitShortcuts(shortcuts+" · "+m.pageShortcuts(), g.bodyWidth)
			}
		}
		rows = append(rows, m.style(shortcuts, "muted"))
	}
	for i := range rows {
		rows[i] = padLine(rows[i], g.bodyWidth)
	}
	return strings.Join(rows, "\n")
}

func (m model) inputShortcuts(width int) string { return m.actionFooter(width, true) }
