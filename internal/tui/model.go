package tui

import (
	"context"
	"fmt"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/charmbracelet/x/term"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"

	tea "charm.land/bubbletea/v2"
)

const unsavedPrompt = "There are unsaved changes in the configuration."

type loadedMsg struct {
	catalog, status response
	installed       bool
	err             error
}
type resultMsg struct {
	action   string
	response response
	err      error
}
type dialog struct{ text string }

type model struct {
	navigationState
	reviewState
	settingsViewState
	setupState
	skillBrowserState
	session               editSession
	managedAgent          string
	catalogOnly           bool
	backend               backend
	root                  string
	loaded, wizard        bool
	cursor, width, height int
	saved, draft          settings
	catalog               response
	status                response
	removed               []string
	removedProviders      map[string][]string
	quitAfter             bool
	overlay               overlayKind
	overlayReturn         overlayReturn
	operation             operationKind
	refreshPending        bool
	depart                bool
	err                   string
	notice                string
	noticeKind            feedbackKind
	scroll                int
	manualScroll          bool
	positions             [5]int
	workflowIndex         int
	workflowOpen          bool
	workflowScroll        int
	workflowStepIndex     int
}

type skillBrowserState struct {
	skillScope                     []string // nil exposes the full catalog; otherwise limits selection and bulk actions.
	activeProvider                 string
	skillPositions                 map[string][3]int
	expanded                       map[string]bool
	descriptionScroll              int
	searches                       map[string]string
	editingSearch                  bool
	searchProvider, originalSearch string
}

type setupState struct {
	workflowTargets []string
	workflowSetup   bool
	initial         *settings
}

type settingsViewState struct {
	settingsGroup            string
	settingsDetails          bool
	globalOutput             bool
	outputPath, originalPath string
	outputPaths              map[string]string
	outputModes              map[string]bool
	outputPathsToCreate      []string
	editingPath              bool
	pathCursor               int
	createOutput             bool
}

type reviewState struct {
	reviewAction string
	preview      response
	applyRequest install.Request
	dialogs      []dialog
	reviewIndex  int
	reviewScroll int
}

type uiTheme struct {
	accent, heading, selectedFG, selectedBG string
	error, notice, warning, muted, promptBG string
}

var defaultTheme = uiTheme{
	accent: "#89DDFF", heading: "#89DDFF",
	selectedFG: "#F8F8F2", selectedBG: "#34495E", error: "#FF6B6B",
	notice: "#A6E3A1", warning: "#F9C74F", muted: "#7F849C", promptBG: "#3A4050",
}

// Run starts the source TUI with real terminal descriptors. Mutations finish
// or roll back before shutdown, including handled signals and terminal loss.
func Run(root string) error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return fmt.Errorf("the TUI requires an interactive terminal; run make run from a terminal")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve source root: %w", err)
	}
	homes, err := install.EnvironmentHomes()
	if err != nil {
		return err
	}
	service, err := install.New(abs, homes)
	if err != nil {
		return err
	}
	tracked := &trackedBackend{backend: service}
	defer tracked.close()
	program := tea.NewProgram(newModel(tracked, abs), tea.WithoutSignalHandler())
	signals, done := make(chan os.Signal, 1), make(chan struct{})
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	defer close(done)
	go func() {
		for {
			select {
			case <-signals:
				program.Send(shutdownMsg{})
			case <-done:
				return
			}
		}
	}()
	final, err := program.Run()
	if err == nil {
		if m, ok := final.(model); ok && m.quitAfter && m.err != "" {
			return fmt.Errorf("%s", m.err)
		}
	}
	return err
}

type shutdownMsg struct{}

func newModel(b backend, root string) model {
	return model{backend: b, root: root, navigationState: navigationState{page: configurePage}, operation: loadingOperation, width: 80, height: 24, skillBrowserState: skillBrowserState{expanded: map[string]bool{}}}
}

func (m model) Init() tea.Cmd {
	return func() tea.Msg {
		catalog, err := m.backend.Catalog()
		if err != nil {
			return loadedMsg{err: err}
		}
		status, err := m.backend.Status(context.Background())
		return loadedMsg{catalogResponse(catalog), statusResponse(status), status.Installed, err}
	}
}

func clone(s settings) settings {
	if s.ByProvider != nil {
		profiles := map[string]install.ProviderSettings{}
		for id := range s.ByProvider {
			profiles[id] = s.ProviderPreferences(id)
		}
		s.ByProvider = profiles
	}
	s.Providers = append([]string(nil), s.Providers...)
	s.Requested = append([]string(nil), s.Requested...)
	s.Retained = append([]string(nil), s.Retained...)
	return s
}

func (m model) dirty() bool {
	if m.catalogOnly {
		return false
	}
	for id, removed := range m.removedProviders {
		if id == m.provider() {
			removed = m.removed
		}
		for _, name := range removed {
			if slices.Contains(m.status.Applied[id], name) || slices.Contains(m.status.Observed[id], name) {
				return true
			}
		}
	}
	baseline := m.originalSettings()
	if m.draft.SharedStorage {
		for _, id := range m.draft.Providers {
			if baseline.ForProvider(id).Output != m.draft.Output {
				return true
			}
		}
		if m.globalOutput != (m.draft.Output != "") {
			return true
		}
	}
	if baseline.SeparateByProvider != m.draft.SeparateByProvider {
		return true
	}
	for id, mode := range m.outputModes {
		if m.draft.SharedStorage {
			continue
		}
		if id == m.provider() || id == "" {
			mode = m.globalOutput
		}
		if mode != (baseline.ForProvider(id).Output != "") {
			return true
		}
	}
	if m.draft.ByProvider != nil {
		current := clone(m.draft)
		current.ByProvider[m.provider()] = install.ProviderSettings{Requested: current.Requested, Retained: current.Retained, Concise: current.Concise, FullTemplate: current.FullTemplate, Documentation: current.Documentation, Output: current.Output}
		for _, id := range providerIDs {
			a, b := baseline.ForProvider(id), current.ForProvider(id)
			if !sameNames(a.Requested, b.Requested) || !sameNames(a.Retained, b.Retained) || a.Concise != b.Concise || a.FullTemplate != b.FullTemplate || a.DocumentationEnabled() != b.DocumentationEnabled() || (!m.draft.SharedStorage && a.Output != b.Output) {
				return true
			}
		}
		baseline.Requested, baseline.Retained = m.draft.Requested, m.draft.Retained
		baseline.Concise, baseline.FullTemplate = m.draft.Concise, m.draft.FullTemplate
		baseline.Output = m.draft.Output
		baseline.Documentation = m.draft.Documentation
	}
	if !sameNames(baseline.Providers, m.draft.Providers) ||
		!sameNames(baseline.Requested, m.draft.Requested) ||
		!sameNames(baseline.Retained, m.draft.Retained) ||
		baseline.Output != m.draft.Output || baseline.Concise != m.draft.Concise ||
		baseline.FullTemplate != m.draft.FullTemplate || baseline.DocumentationEnabled() != m.draft.DocumentationEnabled() || m.globalOutput != (baseline.Output != "") {
		return true
	}
	for _, inventory := range []map[string][]string{m.status.Observed, m.status.Applied} {
		for _, names := range inventory {
			for _, name := range m.removed {
				if slices.Contains(names, name) {
					return true
				}
			}
		}
	}
	return false
}

func (m model) originalSettings() settings {
	if m.wizard && m.initial != nil {
		return *m.initial
	}
	return m.saved
}

func sameNames(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(slices.Compact(a), slices.Compact(b))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case shutdownMsg:
		if m.working() {
			m.quitAfter = true
			return m, nil
		}
		return m, tea.Quit
	case loadedMsg:
		m.operation = idleOperation
		if m.quitAfter {
			return m, tea.Quit
		}
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.loaded, m.catalog, m.status = true, msg.catalog, msg.status
		m.saved, m.draft = clone(msg.status.Desired), clone(msg.status.Desired)
		m.loadProvider()
		m.shareStorage()
		m.includeUnavailableSkills()
		m.resetDraft()
		m.wizard = false
		m.resetNavigation(homePage)
		return m, nil
	case resultMsg:
		next, cmd := m.result(msg)
		updated := next.(model)
		updated.clampCursor()
		return updated, cmd
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampLayoutScroll()
	case tea.KeyPressMsg:
		if m.inputActive() && m.editingSearch && msg.Text != "" {
			m.appendSearch(msg.Text)
			return m, nil
		}
		if m.inputActive() && m.editingPath && msg.Text != "" {
			m.insertPath(msg.Text)
			return m, nil
		}
		return m.key(msg.String())
	case tea.PasteMsg:
		if m.inputActive() && m.editingSearch {
			m.appendSearch(msg.Content)
			return m, nil
		}
		if m.inputActive() && m.editingPath {
			m.insertPath(msg.Content)
		}
	}
	return m, nil
}

func (m model) key(key string) (tea.Model, tea.Cmd) {
	beforePage, beforeCursor, beforeProvider := m.page, m.cursor, m.provider()
	next, cmd := m.handleKey(key)
	updated := next.(model)
	updated.clampCursor()
	if updated.noticeKind == feedbackAttention && (updated.page != beforePage || updated.cursor != beforeCursor || updated.provider() != beforeProvider) {
		updated.setNotice("", feedbackInfo)
	}
	if updated.noticeKind == feedbackSelection && !updated.dirty() {
		updated.setNotice("", feedbackInfo)
	}
	return updated, cmd
}

func (m model) handleKey(key string) (tea.Model, tea.Cmd) {
	if action, ok := m.actionForKey(key); ok {
		return m.dispatchAction(action.id, key)
	}
	// Printable editor content is handled before commands in Update. Preserve the
	// same rule for direct key messages used by terminal adapters and tests.
	if m.inputActive() && m.editingSearch {
		return m.searchKey(key), nil
	}
	return m, nil
}

func (m model) changeSetupPage(key string) (tea.Model, tea.Cmd) {
	if (m.page == agentsSetupPage || m.page == skillsPage || (m.wizard && (m.page == settingsPage || m.page == setupReviewPage))) && (m.wizard || m.workflowSetup) {
		pages := []route{agentsSetupPage, skillsPage}
		if m.wizard {
			pages = []route{agentsSetupPage, skillsPage, setupReviewPage}
			if m.session.kind == addAgentSession {
				pages = []route{skillsPage, setupReviewPage}
			}
		}
		index := slices.Index(pages, m.page)
		step := 1
		if key == "shift+tab" {
			step = len(pages) - 1
		}
		next := pages[(index+step)%len(pages)]
		if m.wizard && m.page == settingsPage {
			if _, err := m.missingOutputs(); err != nil {
				m.err = err.Error()
				return m, nil
			}
		}
		if m.workflowSetup {
			if m.page == skillsPage && !m.skipWorkflowAgentPicker() {
				m.replacePage(agentsSetupPage, m.positions[agentsSetupPage])
				m.scroll, m.manualScroll = 0, false
			}
			return m, nil
		}
		if m.page == agentsSetupPage && len(m.enabledProviders()) == 0 {
			m.err = "Choose at least one agent before continuing."
			return m, nil
		}
		m.positions[m.page] = m.cursor
		m.replacePage(next, m.positions[next])
		if next == skillsPage && m.skillScope != nil {
			m.cursor = max(0, min(m.cursor, len(m.skillRows())-1))
		}
		m.scroll, m.manualScroll = 0, false
	}
	return m, nil
}

func (m model) backAction() (tea.Model, tea.Cmd) {
	if m.overlay == conflictOverlay || m.overlay == errorOverlay {
		m.closeOverlay()
		m.err = ""
		m.setNotice("Nothing applied; draft preserved.", feedbackInfo)
		return m, nil
	}
	if m.page == workflowsPage && m.workflowOpen {
		m.workflowKey("backspace")
		return m, nil
	}
	if m.page == skillsPage && m.wizard && m.session.kind != addAgentSession {
		m.replacePage(agentsSetupPage, m.positions[agentsSetupPage])
		return m, nil
	}
	if m.page == setupReviewPage || (m.wizard && m.page == settingsPage) {
		m.replacePage(skillsPage, m.positions[skillsPage])
		return m, nil
	}
	if m.page == settingsPage && !m.wizard && (m.session.kind == settingsSession || m.session.kind == skillsSession || len(m.parents) > 0 && m.parents[len(m.parents)-1].page == settingsPage) {
		m.returnPage()
		return m, nil
	}
	return m.requestBack()
}

func (m model) navigate(page route) (tea.Model, tea.Cmd) {
	return m.requestDeparture(navigationDestination{page: page})
}
func (m model) requestBack() (tea.Model, tea.Cmd) {
	return m.requestDeparture(navigationDestination{back: true})
}
func (m model) requestQuit() (tea.Model, tea.Cmd) {
	return m.requestDeparture(navigationDestination{quit: true})
}
func (m model) requestDeparture(target navigationDestination) (tea.Model, tea.Cmd) {
	m.err = ""
	m.target, m.depart = target, true
	if m.dirty() {
		m.showOverlay(unsavedOverlayKind)
		return m, nil
	}
	return m.leave()
}
func (m model) leave() (tea.Model, tea.Cmd) {
	m.depart = false
	if m.target.quit {
		return m, tea.Quit
	}
	if m.target.back {
		m.returnPage()
	} else {
		m.goToPage(m.target.page)
	}
	m.wizard = false
	m.initial = nil
	m.catalogOnly = false
	m.resetDraft()
	if m.page == skillsPage && len(m.saved.Providers) == 0 {
		m.openSkills(homePage)
	}
	if m.workflowSetup && m.page == workflowsPage {
		m.workflowSetup = false
		m.workflowOpen = true
	}
	return m, nil
}

func (m model) startSave() (tea.Model, tea.Cmd) { return m.startAction(install.Configure) }

func (m model) startAction(intent install.Intent) (tea.Model, tea.Cmd) {
	m.setNotice("", feedbackInfo)
	m.reviewAction = ""
	if intent == install.Uninstall {
		m.reviewAction = "Uninstall"
	}
	if intent == install.Migrate {
		m.reviewAction = agentActionLabels[migrateAction]
	}
	if m.page == agentPage && m.cursor < len(m.agentActions()) && m.agentActions()[m.cursor] == removeAgentAction {
		m.reviewAction = agentActionLabels[removeAgentAction]
	}
	if intent == install.Refresh && m.dirty() {
		m.refreshPending = true
		m.setOverlayFlag(unsavedOverlayKind, true)
		return m, nil
	}
	missing := false
	var err error
	checked := m
	if intent == install.Refresh {
		checked.draft = clone(m.saved)
		checked.outputModes, checked.outputPaths = nil, nil
		checked.loadProvider()
	}
	if intent != install.Uninstall && intent != install.Migrate {
		missing, err = checked.validate()
	}
	if err != nil {
		m.err = err.Error()
		m.depart = false
		return m, nil
	}
	if intent == install.Configure {
		if !m.shareStorage() {
			m.openSettings("storage")
			m.err = "Choose one shared storage location before reviewing these changes."
			return m, nil
		}
		m.storeProvider()
	}
	m.err = ""
	m.operation = previewingOperation
	m.setNotice("Preparing preview…", feedbackInfo)
	m.preview = response{}
	m.reviewIndex, m.reviewScroll = 0, 0
	m.createOutput = missing
	m.outputPathsToCreate = nil
	if missing {
		m.outputPathsToCreate, err = checked.missingOutputs()
		if err != nil {
			m.operation = idleOperation
			m.err = err.Error()
			return m, nil
		}
	}
	m.applyRequest = install.Request{Intent: intent, Desired: clone(m.draft), RemovedByProvider: m.removedProviders}
	if intent == install.Refresh {
		m.applyRequest.Desired = clone(m.saved)
	}
	if intent == install.Migrate {
		m.applyRequest = install.Request{Intent: intent}
	}
	request := m.applyRequest
	return m, func() tea.Msg {
		p, err := m.backend.Preview(context.Background(), request)
		return resultMsg{"preview", previewResponse(p), err}
	}
}

func (m model) result(msg resultMsg) (tea.Model, tea.Cmd) {
	m.operation = idleOperation
	if m.quitAfter {
		if msg.err != nil {
			m.err = msg.err.Error()
		}
		return m, tea.Quit
	}
	if msg.err != nil {
		m.err = msg.err.Error()
		m.depart = false
		m.setNotice("Draft preserved. Choose Save to preview again and retry.", feedbackInfo)
		if m.applyRequest.Intent == install.Refresh {
			m.setNotice("Refresh did not complete. Choose Save to preview again.", feedbackInfo)
		}
		if m.applyRequest.Intent == install.Uninstall && m.page == settingsMenuPage {
			m.setNotice("Uninstall did not complete. Select Uninstall to preview again.", feedbackInfo)
		}
		if m.applyRequest.Intent == install.Migrate {
			m.setNotice("Migration did not complete. Select Migrate linked installation to preview again.", feedbackInfo)
		}
		return m, nil
	}
	if msg.action == "preview" {
		m.preview = msg.response
		if m.workflowSetup {
			for _, op := range m.preview.Operations {
				if op.Action == "remove" {
					m.err = "Workflow setup cannot remove skills. Open Home › Skills to review these changes."
					m.setReviewDialogs(nil)
					m.depart = false
					return m, nil
				}
			}
		}
		m.reviewIndex, m.reviewScroll = 0, 0
		m.setNotice("Review the proposed changes before accepting.", feedbackInfo)
		if len(m.preview.Conflicts) > 0 {
			m.err = "Resolve ownership conflicts before applying:"
			m.setReviewDialogs(nil)
			m.setOverlayFlag(conflictOverlay, true)
			m.scroll, m.manualScroll = 0, true
			for _, conflict := range m.preview.Conflicts {
				m.err += "\n\n" + terminalText(providerName(conflict.Provider)+" / "+conflict.Name) + "\n" + terminalText(conflict.Path) + "\nCause: " + terminalText(conflict.Reason) + "\nRecovery: " + terminalText(conflict.Recovery)
			}
			m.depart = false
			return m, nil
		}
		m.setReviewDialogs(m.confirmations())
		return m, nil
	}
	intent := m.applyRequest.Intent
	firstInstallation := len(m.saved.Providers) == 0
	m.saved, m.draft = clone(msg.response.Desired), clone(msg.response.Desired)
	m.initial = nil
	m.outputPaths = nil
	m.outputModes = nil
	m.removedProviders = nil
	m.loadProvider()
	m.syncOutput()
	m.status = msg.response
	m.removed, m.preview, m.applyRequest = nil, response{}, install.Request{}
	m.setNotice("Applied. Start a new agent session.", feedbackSuccess)
	if intent == install.Refresh {
		m.setNotice("Installation refreshed. Start a new agent session to load the changes.", feedbackSuccess)
	}
	if intent == install.Migrate {
		m.goToPage(managementPage)
		m.setNotice("Linked installation migrated to owned copies. Start a new agent session to load the changes.", feedbackSuccess)
	}
	if intent == install.Uninstall {
		m.wizard, m.workflowSetup = false, false
		m.catalogOnly = false
		m.resetNavigation(homePage)
		m.setNotice("Managed installation removed. Start a new agent session.", feedbackSuccess)
		return m, nil
	}

	if m.workflowSetup {
		m.workflowSetup, m.wizard = false, false
		m.goToPage(workflowsPage)
		m.workflowOpen = true
		return m, nil
	}
	if m.wizard {
		m.wizard = false
		if firstInstallation {
			m.resetNavigation(homePage)
		} else if m.session.kind == addAgentSession {
			m.returnPage()
		} else {
			m.goToPage(managementPage)
		}
		m.notice += " Customize settings in Settings."
	}

	if m.depart {
		return m.leave()
	}
	if m.session.kind == instructionsSession && intent == install.Configure {
		m.goToPage(agentPage)
	}
	return m, nil
}

func (m model) apply() (tea.Model, tea.Cmd) {
	m.operation = applyingOperation
	m.setNotice("Applying changes… Please wait for completion or rollback.", feedbackInfo)
	plan := m.preview.Plan
	confirmed := install.Confirmations{Removals: m.preview.Confirmation, CreateOutput: m.createOutput}
	return m, func() tea.Msg {
		if plan.Request.Intent != install.Uninstall && plan.Request.Intent != install.Migrate {
			checked := m
			checked.draft = clone(plan.Desired)
			checked.outputModes, checked.outputPaths = nil, nil
			checked.loadProvider()
			paths, err := checked.missingOutputs()
			if err != nil {
				return resultMsg{action: "apply", err: err}
			}
			for _, path := range paths {
				if !slices.Contains(m.outputPathsToCreate, path) {
					return resultMsg{action: "apply", err: fmt.Errorf("output directory disappeared; preview again to confirm creation")}
				}
			}
		}
		status, err := m.backend.Apply(context.Background(), plan, confirmed)
		return resultMsg{"apply", statusResponse(status), err}
	}
}

func (m model) confirmations() []dialog {
	return []dialog{{"Apply the reviewed changes? [y/N]"}}
}

func (m model) validate() (bool, error) {
	if m.wizard && len(m.draft.Providers) == 0 {
		return false, fmt.Errorf("select at least one agent on Page 1")
	}
	paths, err := m.missingOutputs()
	return len(paths) > 0, err
}

func (m model) edit(key string) (tea.Model, tea.Cmd) {
	if m.page == workflowsPage {
		return m, nil
	}
	if m.workflowSetup && m.page == agentsSetupPage {
		ids := m.installedProviders()
		if len(ids) == 0 {
			return m, nil
		}
		switch key {
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(len(ids)-1, m.cursor+1)
		case "enter":
			m.cursor = min(m.cursor, len(ids)-1)
			m.openWorkflowSkills(ids[m.cursor])
		}
		return m, nil
	}
	m.editSelection(key)
	m.editSettings(key)
	return m, nil
}

func (m model) viewLines() []string {
	if m.overlay == errorOverlay {
		return []string{"Operation error", "", m.err, "", m.notice}
	}
	if m.overlay == conflictOverlay {
		lines := []string{"Installation blocked. Nothing applied.", ""}
		if m.status.Linked && m.applyRequest.Intent != install.Migrate {
			lines = append(lines, "Legacy linked skills require migration before configure, refresh, or uninstall.", "Return to the management menu and choose Migrate linked installation.", "")
		}
		return append(lines, m.err)
	}
	if m.overlay == reviewOverlay {
		return m.reviewLines()
	}
	lines := []string{}
	if !m.loaded {
		lines = append(lines, "Loading backend…", m.err)
	} else {
		if m.page == settingsMenuPage {
			return contentLines(m.settingsMenuBlocks())
		}
		if m.page == homePage {
			return m.homeLines()
		}
		if m.page == managementPage || m.page == agentPage {
			return m.overviewLines()
		} else if m.page == configurePage {
			for i, page := range []route{agentsSetupPage, skillsPage, settingsPage} {
				name := pageNames[page]
				lines = append(lines, row(i == m.cursor, name))
			}
		} else {
			title := pageNames[m.page]
			if m.page == settingsPage && !m.wizard && m.settingsGroup == "storage" {
				title = "Markdown storage"
			}
			lines = append(lines, title, "")
			lines = append(lines, m.pageLines()...)
		}
		for _, message := range []string{m.status.Native.Message, m.err} {
			if message != "" {
				lines = append(lines, "", message)
			}
		}
	}
	return lines
}

func guidanceStatus(enabled bool) string {
	if enabled {
		return "Enabled"
	}
	return "Disabled"
}

func row(focused bool, text string) string {
	if focused {
		return "> " + text
	}
	return "  " + text
}

func outputDescription(path string) string {
	if path == "" {
		return "Repository output"
	}
	return path
}

func (m model) pageLines() []string {
	if m.workflowSetup && m.page == agentsSetupPage {
		return contentLines(m.workflowAgentBlocks())
	}

	if m.page == workflowsPage {
		return m.workflowLines()
	}
	if m.page == agentsSetupPage || m.page == skillsPage {
		return m.selectionLines()
	}
	if m.page == setupReviewPage {
		draft := clone(m.draft)
		if draft.ByProvider != nil {
			draft.ByProvider[m.provider()] = install.ProviderSettings{Requested: draft.Requested, Retained: draft.Retained, Concise: draft.Concise, FullTemplate: draft.FullTemplate, Documentation: draft.Documentation, Output: draft.Output}
		}
		return m.providerSummary(draft)
	}
	return m.settingsLines()
}

// includeUnavailableSkills lets setup explicitly forget names removed from source.
// Existing owned directories still require independent ownership verification.
func (m *model) includeUnavailableSkills() {
	known := map[string]bool{}
	for _, s := range m.catalog.Skills {
		known[s.Name] = true
	}
	var names []string
	for _, id := range providerIDs {
		p := m.saved.ForProvider(id)
		names = append(names, p.Requested...)
		names = append(names, p.Retained...)
	}
	for _, name := range names {
		if !known[name] {
			m.catalog.Skills = append(m.catalog.Skills, skill{Name: name, Category: "unavailable"})
			known[name] = true
		}
	}
}
