package session

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
)

func (m *State) SyncOutput() {
	m.GlobalOutput = m.Draft.Output != ""
	m.OutputPath = m.Draft.Output
	if m.OutputPath == "" {
		if home, err := os.UserHomeDir(); err == nil {
			m.OutputPath = filepath.Join(home, "agent-toolkit-output")
		}
	}
	m.EditingPath = false
}

// validateOutput only inspects the filesystem. Creation belongs to the installation transaction.
func (m State) ValidateOutput() (bool, error) {
	if !m.GlobalOutput {
		return false, nil
	}
	path := m.Draft.Output
	if strings.TrimSpace(path) == "" || !filepath.IsAbs(path) || strings.ContainsFunc(path, unicode.IsControl) {
		return false, fmt.Errorf("Markdown storage: enter an absolute, single-line global output path")
	}

	missing := false
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Stat(current)
		if os.IsNotExist(err) {
			// A dangling symlink is not a directory we can create.
			if _, linkErr := os.Lstat(current); linkErr == nil {
				return false, fmt.Errorf("Markdown storage: output path contains a dangling link: %s", current)
			}
			missing = true
			continue
		}
		if err != nil {
			return false, fmt.Errorf("Markdown storage: inspect output path: %w", err)
		}
		if !info.IsDir() {
			return false, fmt.Errorf("Markdown storage: output path is not a directory: %s", current)
		}
		// Access checks write and search permissions without creating a probe file.
		// Supported release targets are macOS and Linux.
		if err := syscall.Access(current, 3); err != nil {
			return false, fmt.Errorf("Markdown storage: output directory is not writable/searchable: %w", err)
		}
		return missing, nil
	}
}

func (m *State) InsertPath(text string) {
	if strings.ContainsFunc(text, unicode.IsControl) {
		m.Err = "The output path must be a single line without control characters."
		return
	}
	runes := []rune(m.OutputPath)
	position := min(m.PathCursor, len(runes))
	m.OutputPath = string(runes[:position]) + text + string(runes[position:])
	m.PathCursor = position + len([]rune(text))
	m.Draft.Output = m.OutputPath
	m.Err = ""
}

func (m *State) EditSettings(key string) {
	if m.Page != SettingsPage {
		return
	}
	rows := m.GlobalSettingsRows()
	if len(rows) == 0 {
		return
	}
	m.Cursor = min(m.Cursor, len(rows)-1)
	switch key {
	case "up", "k":
		m.Cursor = max(0, m.Cursor-1)
	case "down", "j":
		m.Cursor = min(len(rows)-1, m.Cursor+1)
	case "enter":
		m.SetNotice("", FeedbackInfo)
		r := rows[m.Cursor]

		switch r.Kind {
		case "guidance":
			m.FocusProvider(r.Provider)
			m.Draft.FullTemplate = !m.Draft.FullTemplate
		case "documentation":
			m.FocusProvider(r.Provider)
			m.Draft.Documentation = !m.Draft.Documentation
		case "concise":
			m.FocusProvider(r.Provider)
			m.Draft.Concise = !m.Draft.Concise

		case "path":
			m.EditingPath = true
			m.OriginalPath = m.OutputPath
			m.PathCursor = len([]rune(m.OutputPath))
		case "local", "external":
			m.GlobalOutput = r.Kind == "external"
			m.Draft.Output = ""
			if m.GlobalOutput {
				m.Draft.Output = m.OutputPath
			}
			m.Err = ""
		}
	}

}

func (m State) GuidanceEnabled() bool {
	return m.Draft.Concise || m.Draft.FullTemplate || m.Draft.Documentation
}

func (m State) FocusedSetting(kind string) bool {
	rows := m.GlobalSettingsRows()
	return m.Cursor >= 0 && m.Cursor < len(rows) && rows[m.Cursor].Kind == kind
}

func (m State) GlobalSettingsRows() []storageRow {
	rows := m.StorageRows()
	if !m.Wizard && m.SettingsGroup == "guidance" {
		rows = nil
	}
	if !m.Wizard && m.SettingsGroup == "storage" {
		return rows
	}
	for _, id := range m.GuidanceProviders() {
		rows = append(rows, storageRow{id, "guidance"}, storageRow{id, "documentation"}, storageRow{id, "concise"})
	}
	return rows
}

type storageRow struct{ Provider, Kind string }

func (m State) StorageRows() []storageRow {
	rows := []storageRow{{"", "local"}, {"", "external"}}
	if m.GlobalOutput {
		rows = append(rows, storageRow{"", "path"})
	}
	return rows
}

// MissingOutputs reports the shared directory that needs creation before save.
func (m State) MissingOutputs() ([]string, error) {
	missing, err := m.ValidateOutput()
	if err != nil || !missing {
		return nil, err
	}
	return []string{m.Draft.Output}, nil
}

// guidanceProviders limits agent-specific editing without narrowing installation drafts.
func (m State) GuidanceProviders() []string {
	if !m.Wizard && m.Session.Kind == InstructionsSession {
		return []string{m.ManagedAgent}
	}
	return m.EnabledProviders()
}
