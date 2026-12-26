package app

import (
	"context"
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
)

// StartSave prepares a preview for the current draft.
func (m Model) StartSave() (Model, tea.Cmd) { return m.StartAction(install.Configure) }

// StartAction validates the requested operation and returns a preview command.
func (m Model) StartAction(intent install.Intent) (Model, tea.Cmd) {
	m.SetNotice("", session.FeedbackInfo)
	m.ReviewAction = ""
	if intent == install.Uninstall {
		m.ReviewAction = "Uninstall"
	}
	if m.Page == session.AgentPage {
		actions := m.AgentActions()
		if m.Cursor >= 0 && m.Cursor < len(actions) && actions[m.Cursor] == session.RemoveAgentAction {
			m.ReviewAction = session.AgentActionLabels[session.RemoveAgentAction]
		}
	}
	if intent == install.Refresh && m.Dirty() {
		m.RefreshPending = true
		m.SetOverlayFlag(session.UnsavedOverlayKind, true)
		return m, nil
	}
	missing := false
	var err error
	checked := m
	if intent == install.Refresh {
		checked.Draft = session.NewDraft(m.Saved)
		checked.SyncOutput()
	}
	if intent != install.Uninstall {
		missing, err = checked.validate()
	}
	if err != nil {
		m.Err = err.Error()
		m.Depart = false
		return m, nil
	}
	m.Err = ""
	m.Operation = session.PreviewingOperation
	m.SetNotice("Preparing preview…", session.FeedbackInfo)
	m.Preview = install.Preview{}
	m.ReviewIndex, m.ReviewScroll = 0, 0
	m.CreateOutput = missing
	m.OutputPathsToCreate = nil
	if missing {
		m.OutputPathsToCreate, err = checked.MissingOutputs()
		if err != nil {
			m.Operation = session.IdleOperation
			m.Err = err.Error()
			return m, nil
		}
	}
	m.ApplyRequest = install.Request{Intent: intent}
	if intent == install.Configure {
		m.ApplyRequest.Desired = m.DesiredSettings()
		m.ApplyRequest.RemovedByProvider = make(map[string][]string)
		for _, id := range m.Draft.Providers {
			removed := m.RemovedProviders[id]
			if id == m.Provider() {
				removed = m.Removed
			}
			if len(removed) > 0 {
				m.ApplyRequest.RemovedByProvider[id] = slices.Clone(removed)
			}
		}
	}
	request := m.ApplyRequest
	return m, func() tea.Msg {
		p, err := m.Backend.Preview(context.Background(), request)
		return Result{Action: "preview", Preview: p, Err: err}
	}
}

// Result updates the model after a preview or apply command finishes.
func (m Model) Result(msg Result) (Model, tea.Cmd) {
	m.Operation = session.IdleOperation
	if m.QuitAfter {
		if msg.Err != nil {
			m.Err = msg.Err.Error()
		}
		return m, tea.Quit
	}
	if msg.Err != nil {
		m.Err = msg.Err.Error()
		m.Depart = false
		m.SetNotice("Draft preserved. Choose Save to preview again and retry.", session.FeedbackInfo)
		if m.ApplyRequest.Intent == install.Refresh {
			m.SetNotice("Refresh did not complete. Choose Save to preview again.", session.FeedbackInfo)
		}
		if m.ApplyRequest.Intent == install.Uninstall && m.Page == session.SettingsMenuPage {
			m.SetNotice("Uninstall did not complete. Select Uninstall to preview again.", session.FeedbackInfo)
		}
		return m, nil
	}
	if msg.Action == "preview" {
		m.Preview = msg.Preview
		if m.WorkflowSetup {
			for _, op := range m.Preview.Operations {
				if op.Action == "remove" {
					m.Err = "Workflow setup cannot remove skills. Open Home › Skills to review these changes."
					m.SetReviewDialogs(nil)
					m.Depart = false
					return m, nil
				}
			}
		}
		m.ReviewIndex, m.ReviewScroll = 0, 0
		m.SetNotice("Review the proposed changes before accepting.", session.FeedbackInfo)
		if len(m.Preview.Conflicts) > 0 {
			m.Err = "Resolve ownership conflicts before applying:"
			m.SetReviewDialogs(nil)
			m.SetOverlayFlag(session.ConflictOverlay, true)
			m.Scroll, m.ManualScroll = 0, true
			for _, conflict := range m.Preview.Conflicts {
				m.Err += "\n\n" + render.TerminalText(labels.Provider(conflict.Provider)+" / "+conflict.Name) + "\n" + render.TerminalText(conflict.Path) + "\nCause: " + render.TerminalText(conflict.Reason) + "\nRecovery: " + render.TerminalText(conflict.Recovery)
			}
			m.Depart = false
			return m, nil
		}
		m.SetReviewDialogs(m.Confirmations())
		return m, nil
	}
	intent := m.ApplyRequest.Intent
	firstInstallation := len(m.Saved.Providers) == 0
	m.Saved = session.CloneSettings(msg.Status.Desired)
	m.Draft = session.NewDraft(m.Saved)
	m.Initial = nil
	m.RemovedProviders = nil
	m.LoadProvider()
	m.SyncOutput()
	m.Status = msg.Status
	m.Removed, m.Preview, m.ApplyRequest = nil, install.Preview{}, install.Request{}
	m.SetNotice("Applied. Start a new agent session.", session.FeedbackSuccess)
	if intent == install.Refresh {
		m.SetNotice("Installation refreshed. Start a new agent session to load the changes.", session.FeedbackSuccess)
	}
	if intent == install.Uninstall {
		m.Wizard, m.WorkflowSetup = false, false
		m.CatalogOnly = false
		m.ResetNavigation(session.HomePage)
		m.SetNotice("Managed installation removed. Start a new agent session.", session.FeedbackSuccess)
		return m, nil
	}

	if m.WorkflowSetup {
		m.WorkflowSetup, m.Wizard = false, false
		m.GoToPage(session.WorkflowsPage)
		m.WorkflowOpen = true
		return m, nil
	}
	if m.Wizard {
		m.Wizard = false
		if firstInstallation {
			m.ResetNavigation(session.HomePage)
		} else if m.Session.Kind == session.AddAgentSession {
			m.ReturnPage()
		} else {
			m.GoToPage(session.ManagementPage)
		}
		m.Notice += " Customize settings in Settings."
	}

	if m.Depart {
		return m.leave()
	}
	if m.Session.Kind == session.InstructionsSession && intent == install.Configure {
		m.GoToPage(session.AgentPage)
	}
	return m, nil
}

// Apply returns the command that commits the reviewed plan.
func (m Model) Apply() (Model, tea.Cmd) {
	m.Operation = session.ApplyingOperation
	m.SetNotice("Applying changes… Please wait for completion or rollback.", session.FeedbackInfo)
	plan := m.Preview
	confirmed := install.Confirmations{Removals: m.Preview.Confirmation, CreateOutput: m.CreateOutput}
	return m, func() tea.Msg {
		if plan.Request.Intent != install.Uninstall {
			checked := m
			checked.Draft = session.NewDraft(plan.Desired)
			checked.SyncOutput()
			paths, err := checked.MissingOutputs()
			if err != nil {
				return Result{Action: "apply", Err: err}
			}
			for _, path := range paths {
				if !slices.Contains(m.OutputPathsToCreate, path) {
					return Result{Action: "apply", Err: fmt.Errorf("output directory disappeared; preview again to confirm creation")}
				}
			}
		}
		status, err := m.Backend.Apply(context.Background(), plan, confirmed)
		return Result{Action: "apply", Status: status, Err: err}
	}
}

// Confirmations returns the acceptance prompt for the reviewed changes.
func (m Model) Confirmations() []session.Dialog {
	return []session.Dialog{{Text: "Apply the reviewed changes? [y/N]"}}
}

func (m Model) validate() (bool, error) {
	if m.Wizard && len(m.Draft.Providers) == 0 {
		return false, fmt.Errorf("select at least one agent on Page 1")
	}
	paths, err := m.MissingOutputs()
	return len(paths) > 0, err
}
