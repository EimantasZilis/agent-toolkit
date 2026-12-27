// Package app dispatches TUI events and installation commands.
package app

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/backend"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/screen"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
)

// Model handles Bubble Tea events and installation commands.
type Model struct {
	screen.Screen
	Backend backend.Service
}

type Loaded struct {
	Content workflow.Content
	Catalog skills.Catalog
	Status  install.Status
	err     error
}

type Result struct {
	Action  string
	Preview install.Preview
	Status  install.Status
	Err     error
}

type Shutdown struct{}

// New initializes the interactive model for a source checkout.
func New(b backend.Service, root string) Model {
	return Model{Screen: screen.Screen{State: session.New(root)}, Backend: b}
}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		catalog, err := m.Backend.Catalog()
		if err != nil {
			return Loaded{err: err}
		}
		content, err := workflow.Load(catalog)
		if err != nil {
			return Loaded{err: err}
		}
		status, err := m.Backend.Status(context.Background())
		return Loaded{Content: content, Catalog: skills.FromCatalog(catalog), Status: status, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case Shutdown:
		if m.Working() {
			m.QuitAfter = true
			return m, nil
		}
		return m, tea.Quit
	case Loaded:
		m.Operation = session.IdleOperation
		if m.QuitAfter {
			return m, tea.Quit
		}
		if msg.err != nil {
			m.Err = msg.err.Error()
			return m, nil
		}
		m.Loaded, m.Catalog, m.Status = true, msg.Catalog, msg.Status
		m.Content = msg.Content
		m.Saved = session.CloneSettings(msg.Status.Desired)
		m.IncludeUnavailableSkills()
		m.ResetDraft()
		m.Wizard = false
		m.ResetNavigation(session.HomePage)
		return m, nil
	case Result:
		updated, cmd := m.Result(msg)
		updated.ClampCursor()
		return updated, cmd
	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
		m.ClampLayoutScroll()
	case tea.KeyPressMsg:
		if m.InputActive() && m.EditingSearch && msg.Text != "" {
			m.AppendSearch(msg.Text)
			return m, nil
		}
		if m.InputActive() && m.EditingPath && msg.Text != "" {
			m.InsertPath(msg.Text)
			return m, nil
		}
		return m.HandleKey(msg.String())
	case tea.PasteMsg:
		if m.InputActive() && m.EditingSearch {
			m.AppendSearch(msg.Content)
			return m, nil
		}
		if m.InputActive() && m.EditingPath {
			m.InsertPath(msg.Content)
		}
	}
	return m, nil
}

// HandleKey dispatches a key in the current view and reconciles navigation feedback.
func (m Model) HandleKey(key string) (Model, tea.Cmd) {
	beforePage, beforeCursor, beforeProvider := m.Page, m.Cursor, m.Provider()
	updated, cmd := m.handleKey(key)
	updated.ClampCursor()
	if updated.NoticeKind == session.FeedbackAttention && (updated.Page != beforePage || updated.Cursor != beforeCursor || updated.Provider() != beforeProvider) {
		updated.SetNotice("", session.FeedbackInfo)
	}
	if updated.NoticeKind == session.FeedbackSelection && !updated.Dirty() {
		updated.SetNotice("", session.FeedbackInfo)
	}
	return updated, cmd
}

func (m Model) handleKey(key string) (Model, tea.Cmd) {
	if action, ok := m.ContextActions().ForKey(key); ok {
		return m.dispatchAction(action.ID, key)
	}
	// Printable editor content is handled before commands in Update. Preserve the
	// same rule for direct key messages used by terminal adapters and tests.
	if m.InputActive() && m.EditingSearch {
		return m.searchKey(key), nil
	}
	return m, nil
}

func (m Model) edit(key string) (Model, tea.Cmd) {
	if m.Page == session.WorkflowsPage {
		return m, nil
	}
	if m.WorkflowSetup && m.Page == session.AgentsSetupPage {
		ids := m.InstalledProviders()
		if len(ids) == 0 {
			return m, nil
		}
		switch key {
		case "up", "k":
			m.Cursor = max(0, m.Cursor-1)
		case "down", "j":
			m.Cursor = min(len(ids)-1, m.Cursor+1)
		case "enter":
			m.Cursor = min(m.Cursor, len(ids)-1)
			m.OpenWorkflowSkills(ids[m.Cursor])
		}
		return m, nil
	}
	m.EditSelection(key)
	m.EditSettings(key)
	return m, nil
}
