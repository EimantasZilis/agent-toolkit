package screen

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/keymap"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/layout"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/charmbracelet/x/ansi"
)

// inputActive identifies free-text entry, never confirmation choices.
func (m Screen) InputActive() bool {
	return !m.Working() && m.Overlay == session.NoOverlay && (m.EditingSearch || m.EditingPath)
}

// filterProviders includes only agents visible in this Skills view.
func (m Screen) filterProviders() []string {
	if m.Page != session.SkillsPage || m.Working() || m.Overlay != session.NoOverlay {
		return nil
	}
	var ids []string
	for _, id := range m.EnabledProviders() {
		if m.WorkflowSetup && !slices.Contains(m.WorkflowTargets, id) {
			continue
		}
		if strings.TrimSpace(m.Searches[id]) != "" || (m.EditingSearch && m.SearchProvider == id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m Screen) FocusedSearchProvider() string {
	return m.Provider()
}

func (m Screen) FieldVisible() bool { return m.InputActive() || len(m.filterProviders()) > 0 }

func (m Screen) inputHeight() int {
	if m.InputActive() && m.EditingPath {
		return 2
	}
	if count := len(m.filterProviders()); count > 0 {
		return count + 1
	}
	return 0
}

func (m Screen) FilterRows(width int) []string {
	if m.EditingPath {
		return []string{m.InputRow(width)}
	}
	var rows []string
	for _, id := range m.filterProviders() {
		if m.EditingSearch && id == m.SearchProvider {
			rows = append(rows, m.InputRow(width))
			continue
		}
		label := labels.Provider(id) + " filter: "
		if id == m.FocusedSearchProvider() {
			label = labels.Provider(id) + " filter (focused): "
		}
		label = ansi.Truncate(label, max(0, width-2), "")
		value := ansi.Truncate(render.TerminalText(m.Searches[id]), max(1, width-ansi.StringWidth(label)), "…")
		rows = append(rows, render.Style(label, "muted")+render.Style(value, "value"))
	}
	return rows
}

// inputRow scrolls the value horizontally around its cursor rather than wrapping.
func (m Screen) InputRow(width int) string {
	label, value, position := "Search skills: "+labels.Provider(m.SearchProvider)+": ", m.Searches[m.SearchProvider], 0
	position = len([]rune(value))
	if m.EditingPath {
		label, value, position = "Output path: ", m.OutputPath, m.PathCursor
	}
	runes := []rune(value)
	position = min(max(0, position), len(runes))
	label = ansi.Truncate(label, max(0, width-2), "")
	room := max(1, width-ansi.StringWidth(label))
	before := render.TerminalText(string(runes[:position]))
	after := render.TerminalText(string(runes[position:]))
	for ansi.StringWidth(before) >= room {
		_, size := utf8.DecodeRuneInString(before)
		before = before[size:]
	}
	field := before + "│" + ansi.Truncate(after, max(0, room-ansi.StringWidth(before)-1), "")
	return render.Style(label, "value") + render.Style(field, "selected")
}

func (m Screen) compactView(g screenLayout) string {
	rows := []string{}
	if g.header {
		rows = append(rows, m.NavigationHeader(g.BodyWidth))
	}
	rendered := m.bodyContent(g.BodyWidth)
	start := m.contentOffset(rendered, g.bodyHeight)
	if m.WorkflowVisible() || m.SkillsPreviewVisible() || m.ReviewVisible() {
		start = 0
	}
	rows = append(rows, layout.Window(rendered.Rows, start, g.bodyHeight)...)
	if g.fields > 0 {
		fields := m.FilterRows(g.BodyWidth)
		ids := m.filterProviders()
		preferred := m.FocusedSearchProvider()
		if m.EditingSearch {
			preferred = m.SearchProvider
		}
		if index := slices.Index(ids, preferred); index > 0 {
			fields[0], fields[index] = fields[index], fields[0]
		}
		rows = append(rows, fields[:min(g.fields, len(fields))]...)
	}
	if g.Status {
		status := m.StatusLine(g.BodyWidth)
		if m.Overlay == session.ReviewOverlay {
			status = render.Style("[y/N]", "accent")
		}
		rows = append(rows, status)
	}
	if g.help {
		shortcuts := m.Shortcuts()
		if m.Overlay == session.ReviewOverlay && len(m.ReviewItems()) > 0 && !g.Status {
			shortcuts = "[y/N]"
			if g.BodyWidth >= 15 {
				shortcuts = keymap.WithExit(shortcuts+" · "+m.PageShortcuts(), "q Quit", g.BodyWidth)
			}
		}
		rows = append(rows, render.Style(shortcuts, "muted"))
	}
	for i := range rows {
		rows[i] = render.PadLine(rows[i], g.BodyWidth)
	}
	return strings.Join(rows, "\n")
}

func (m Screen) InputShortcuts(width int) string { return m.ContextActions().Footer(width, true) }
