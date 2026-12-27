package app

import (
	tea "charm.land/bubbletea/v2"
)

func (m Model) searchKey(key string) Model {
	switch key {
	case "enter":
		m.EditingSearch = false
	case "esc", "ctrl+c":
		m.Searches[m.SearchProvider] = m.OriginalSearch
		m.EditingSearch = false
	case "backspace":
		text := []rune(m.Searches[m.SearchProvider])
		if len(text) > 0 {
			m.Searches[m.SearchProvider] = string(text[:len(text)-1])
		}
	default:
		if key == "space" {
			key = " "
		}
		if len([]rune(key)) == 1 {
			m.AppendSearch(key)
		}
	}
	m.FocusDiscovery(m.SearchProvider)
	return m
}

func (m Model) editPath(key string) (Model, tea.Cmd) {
	runes := []rune(m.OutputPath)
	switch key {
	case "enter", "tab":
		m.EditingPath = false
	case "esc", "ctrl+c":
		m.OutputPath, m.Draft.Output = m.OriginalPath, m.OriginalPath
		m.EditingPath = false
		m.Err = ""
	case "left":
		m.PathCursor = max(0, m.PathCursor-1)
	case "right":
		m.PathCursor = min(len(runes), m.PathCursor+1)
	case "home", "ctrl+a":
		m.PathCursor = 0
	case "end", "ctrl+e":
		m.PathCursor = len(runes)
	case "ctrl+u":
		m.OutputPath, m.Draft.Output, m.PathCursor = "", "", 0
	case "backspace":
		if m.PathCursor > 0 {
			m.OutputPath = string(runes[:m.PathCursor-1]) + string(runes[m.PathCursor:])
			m.PathCursor--
		}
	case "delete":
		if m.PathCursor < len(runes) {
			m.OutputPath = string(runes[:m.PathCursor]) + string(runes[m.PathCursor+1:])
		}
	default:
		// Printable input is handled via KeyPressMsg.Text and PasteMsg.
	}
	m.Draft.Output = m.OutputPath
	return m, nil
}
