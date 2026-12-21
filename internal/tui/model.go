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

type route int

const managementPage = -3
const (
	agentsSetupPage route = iota
	skillsPage
	settingsPage
	setupReviewPage
)
const agentPage = -8
const homePage = -4
const settingsMenuPage = -5
const workflowsPage = 4

const unsavedPrompt = "There are unsaved changes in the configuration."

var pageNames = []string{"Agents", "Skills", "Global settings", "Review setup", "Workflows"}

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
	reviewState
	settingsViewState
	setupState
	skillBrowserState
	session               editSession
	managedAgent          string
	catalogOnly           bool
	backend               backend
	root                  string
	loaded, wizard, busy  bool
	page                  route
	cursor, width, height int
	saved, draft          settings
	catalog               response
	status                response
	removed               []string
	removedProviders      map[string][]string
	quitAfter             bool
	unsaved               bool
	refreshPending        bool
	target                route // -1 menu, -2 quit; other values are wizard pages.
	depart                bool
	err                   string
	notice                string
	scroll                int
	manualScroll          bool
	help                  bool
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
	setupBreadcrumb string
	setupOrigin     route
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
	preview        response
	applyRequest   install.Request
	dialogs        []dialog
	reviewIndex    int
	reviewScroll   int
	conflictReview bool
	errorReview    bool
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
	return model{backend: b, root: root, page: -1, width: 80, height: 24, skillBrowserState: skillBrowserState{expanded: map[string]bool{}}}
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
		if m.busy {
			m.quitAfter = true
			return m, nil
		}
		return m, tea.Quit
	case loadedMsg:
		m.busy = false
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
		m.page, m.wizard = homePage, false
		m.cursor = 0
		return m, nil
	case resultMsg:
		return m.result(msg)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if m.editingSearch && !m.busy && msg.Text != "" {
			m.appendSearch(msg.Text)
			return m, nil
		}
		if m.editingPath && !m.busy && msg.Text != "" {
			m.insertPath(msg.Text)
			return m, nil
		}
		return m.key(msg.String())
	case tea.PasteMsg:
		if m.editingSearch && !m.busy {
			m.appendSearch(msg.Content)
			return m, nil
		}
		if m.editingPath && !m.busy {
			m.insertPath(msg.Content)
		}
	}
	return m, nil
}

func (m model) key(key string) (tea.Model, tea.Cmd) {
	if m.editingSearch && !m.busy {
		return m.searchKey(key), nil
	}
	if m.busy {
		if key == "q" || key == "ctrl+c" {
			m.quitAfter = true
		}
		return m, nil
	}
	if m.editingPath {
		return m.editPath(key)
	}
	if key == "q" || key == "ctrl+c" {
		m.help, m.conflictReview, m.errorReview, m.refreshPending = false, false, false, false
		m.dialogs = nil
		return m.navigate(-2)
	}
	if m.workflowVisible() && !m.unsaved {
		if m.workflowKey(key) {
			return m, nil
		}
	}
	if key == "esc" && m.unsaved {
		m.unsaved, m.refreshPending, m.depart = false, false, false
		return m, nil
	}
	if key == "esc" {
		key = "backspace"
	}
	if m.conflictReview || m.errorReview {
		switch key {
		case "up", "k", "down", "j":
			step := 1
			if key == "up" || key == "k" {
				step = -1
			}
			m.scroll = max(0, m.viewOffset()+step)
			m.manualScroll = true
			return m, nil
		case "backspace", "enter", "q", "ctrl+c":
			m.conflictReview, m.errorReview = false, false
			m.err, m.notice = "", "Nothing applied; draft preserved."
			m.scroll, m.manualScroll = 0, false
			if key == "q" || key == "ctrl+c" {
				return m.navigate(-2)
			}
			return m, nil
		default:
			if key != "pgup" && key != "pgdown" {
				return m, nil
			}
		}
	}
	if m.reviewVisible() {
		return m.reviewKey(key)
	}
	if key == "pgdown" || key == "pgup" {
		if m.unsaved {
			return m, nil
		}
		if m.skillsPreviewVisible() && !m.help {
			m.scrollSkillDescription(key)
			return m, nil
		}
		m.scroll = m.viewOffset()
		_, height := m.viewportSize()
		step := max(1, height-1)
		if key == "pgup" {
			step = -step
		}
		m.scroll = max(0, m.scroll+step)
		m.manualScroll = true
		return m, nil
	}
	if key == "p" && m.loaded && m.page == skillsPage && !m.help && !m.unsaved && len(m.dialogs) == 0 {
		m.switchSkillAgent()
		return m, nil
	}
	m.manualScroll = false
	if !m.loaded {
		if key == "q" || key == "ctrl+c" {
			return m, tea.Quit
		}
		if key == "r" {
			m.err = ""
			m.busy = true
			return m, m.Init()
		}
		return m, nil
	}
	if m.refreshPending {
		if key == "d" || key == "D" {
			m.refreshPending, m.unsaved = false, false
			m.draft = clone(m.saved)
			m.removed, m.removedProviders = nil, nil
			m.outputPaths, m.outputModes = nil, nil
			m.loadProvider()
			return m.startAction(install.Refresh)
		}
		return m, nil
	}
	if m.unsaved {
		switch key {
		case "s", "S":
			m.unsaved = false
			if m.wizard {
				m.page, m.cursor, m.depart = 3, 0, false
				return m, nil
			}
			return m.startSave()
		case "d", "D":
			m.unsaved = false
			m.draft = clone(m.originalSettings())
			m.removed = nil
			m.removedProviders = nil
			m.outputPaths = nil
			m.outputModes = nil
			m.loadProvider()
			m.syncOutput()
			return m.leave()
		}
		return m, nil
	}
	if key == "?" {
		m.help = !m.help
		return m, nil
	}
	if m.help {
		if key == "backspace" {
			m.help = false
		}
		return m, nil
	}
	if m.page == skillsPage && key == "c" {
		id := m.focusedSearchProvider()
		if id != "" && m.searches[id] != "" {
			m.searches[id] = ""
			m.focusDiscovery(id)
		}
		return m, nil
	}
	if m.page == skillsPage && key == "/" {
		m.startSearch()
		return m, nil
	}
	if key == "e" && m.err != "" {
		m.errorReview = true
		m.scroll, m.manualScroll = 0, true
		return m, nil
	}
	if m.catalogOnly && m.page == skillsPage {
		if key == "s" || key == "a" || key == "space" || key == " " {
			return m, nil
		}
		if key == "enter" && len(m.skillRows()) > 0 && m.skillRows()[m.cursor].category == "" {
			return m, nil
		}
	}
	if key == "s" && m.page >= 0 && m.page != workflowsPage {
		m.depart = false
		return m.startSave()
	}
	if key == "tab" || key == "shift+tab" {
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
					m.page, m.cursor = agentsSetupPage, m.positions[0]
					m.scroll, m.manualScroll = 0, false
				}
				return m, nil
			}
			if m.page == agentsSetupPage && len(m.enabledProviders()) == 0 {
				m.err = "Choose at least one agent before continuing."
				return m, nil
			}
			m.positions[m.page] = m.cursor
			m.page, m.cursor = next, m.positions[next]
			if next == 1 && m.skillScope != nil {
				m.cursor = max(0, min(m.cursor, len(m.skillRows())-1))
			}
			m.scroll, m.manualScroll = 0, false
		}
		return m, nil
	}
	if m.page == homePage {
		switch key {
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(len(m.homeActions())-1, m.cursor+1)
		case "enter":
			return m.openArea(m.cursor)
		case "q", "ctrl+c", "backspace":
			return m.navigate(-2)
		}
		return m, nil
	}
	if m.page == settingsMenuPage {
		switch key {
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(2, m.cursor+1)
		case "enter":
			if m.cursor == 0 {
				return m.navigate(managementPage)
			}
			if m.cursor == 2 {
				return m.startAction(install.Uninstall)
			}
			m.session = editSession{settingsSession, homePage}
			m.settingsGroup = "storage"
			m.page, m.cursor = settingsPage, 0
		case "s":
			return m.startSave()
		case "backspace":
			return m.navigate(homePage)
		case "q", "ctrl+c":
			return m.navigate(-2)
		}
		return m, nil
	}
	if (m.page == managementPage || m.page == settingsPage && (m.wizard || m.settingsGroup != "storage")) && key == "v" {
		m.settingsDetails = !m.settingsDetails
		return m, nil
	}
	if (key == "space" || key == " ") && m.page != skillsPage {
		key = "enter"
	}
	if key == "ctrl+c" || key == "q" {
		return m.navigate(-2)
	}
	if key == "backspace" {
		if m.page == managementPage {
			return m.navigate(settingsMenuPage)
		}
		if m.page == agentPage {
			return m.navigate(managementPage)
		}
		if m.page == workflowsPage {
			m.page, m.cursor = homePage, 0
			return m, nil
		}
		if m.workflowSetup {
			return m.navigate(workflowsPage)
		}
		if m.page == skillsPage && m.wizard && m.session.kind != addAgentSession {
			m.page, m.cursor = agentsSetupPage, m.positions[0]
			return m, nil
		}
		if m.page == setupReviewPage || (m.wizard && m.page == settingsPage) {
			m.page, m.cursor = skillsPage, m.positions[1]
			return m, nil
		}
		if m.page == settingsPage && !m.wizard && m.session.kind == skillsSession {
			m.page, m.cursor = skillsPage, 0
			return m, nil
		}
		if m.page == settingsPage && !m.wizard && m.session.kind == instructionsSession {
			return m.navigate(agentPage)
		}
		if m.page == settingsPage && !m.wizard {
			m.page, m.cursor = settingsMenuPage, 0
			return m, nil
		}
		if m.page == agentsSetupPage || m.page == skillsPage {
			if m.session.kind == skillsSession || m.session.kind == addAgentSession || m.session.kind == setupSession {
				return m.navigate(m.session.origin)
			}
			return m.navigate(managementPage)
		}
		return m.navigate(homePage)
	}
	if m.page == managementPage || m.page == agentPage {
		return m.agentKey(key)
	}

	if m.page == -1 {
		switch key {
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(2, m.cursor+1)
		case "enter":
			m.page, m.cursor = route(m.cursor), 0
		}
		return m, nil
	}
	return m.edit(key)
}

func (m model) navigate(target route) (tea.Model, tea.Cmd) {
	m.err = ""
	m.target, m.depart = target, true
	if m.dirty() {
		m.unsaved = true
		return m, nil
	}
	return m.leave()
}

func (m model) leave() (tea.Model, tea.Cmd) {
	m.depart = false
	if m.target == -2 {
		return m, tea.Quit
	}
	m.page, m.cursor = m.target, 0
	m.wizard = false
	m.initial = nil
	m.catalogOnly = false
	m.resetDraft()
	if m.target == skillsPage && len(m.saved.Providers) == 0 {
		m.openSkills(homePage)
	}
	if m.workflowSetup && m.target == workflowsPage {
		m.workflowSetup = false
		m.workflowOpen = true
	}
	return m, nil
}

func (m model) startSave() (tea.Model, tea.Cmd) { return m.startAction(install.Configure) }

func (m model) startAction(intent install.Intent) (tea.Model, tea.Cmd) {
	if intent == install.Refresh && m.dirty() {
		m.refreshPending, m.unsaved = true, true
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
			m.page, m.cursor, m.settingsGroup = settingsPage, 0, "storage"
			m.err = "Choose one shared storage location before reviewing these changes."
			return m, nil
		}
		m.storeProvider()
	}
	m.err, m.notice, m.busy = "", "Preparing preview…", true
	m.preview = response{}
	m.reviewIndex, m.reviewScroll = 0, 0
	m.createOutput = missing
	m.outputPathsToCreate = nil
	if missing {
		m.outputPathsToCreate, err = checked.missingOutputs()
		if err != nil {
			m.busy = false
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
	m.busy = false
	if m.quitAfter {
		if msg.err != nil {
			m.err = msg.err.Error()
		}
		return m, tea.Quit
	}
	if msg.err != nil {
		m.err = msg.err.Error()
		m.depart = false
		m.notice = "Draft preserved. Choose Save to preview again and retry."
		if m.applyRequest.Intent == install.Refresh {
			m.notice = "Refresh did not complete. Choose Save to preview again."
		}
		if m.applyRequest.Intent == install.Uninstall && m.page == settingsMenuPage {
			m.notice = "Uninstall did not complete. Select Uninstall to preview again."
		}
		if m.applyRequest.Intent == install.Migrate {
			m.notice = "Migration did not complete. Select Migrate linked installation to preview again."
		}
		return m, nil
	}
	if msg.action == "preview" {
		m.preview = msg.response
		if m.workflowSetup {
			for _, op := range m.preview.Operations {
				if op.Action == "remove" {
					m.err = "Workflow setup cannot remove skills. Open Home › Skills to review these changes."
					m.dialogs = nil
					m.depart = false
					return m, nil
				}
			}
		}
		m.reviewIndex, m.reviewScroll = 0, 0
		m.notice = "Review the proposed changes before accepting."
		if len(m.preview.Conflicts) > 0 {
			m.err = "Resolve ownership conflicts before applying:"
			m.dialogs = nil
			m.conflictReview = true
			m.scroll, m.manualScroll = 0, true
			for _, conflict := range m.preview.Conflicts {
				m.err += "\n\n" + terminalText(providerName(conflict.Provider)+" / "+conflict.Name) + "\n" + terminalText(conflict.Path) + "\nCause: " + terminalText(conflict.Reason) + "\nRecovery: " + terminalText(conflict.Recovery)
			}
			m.depart = false
			return m, nil
		}
		m.dialogs = m.confirmations()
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
	m.notice = "Changes applied. Start a new agent session to load the changes."
	if intent == install.Refresh {
		m.notice = "Installation refreshed. Start a new agent session to load the changes."
	}
	if intent == install.Migrate {
		m.page, m.cursor = managementPage, 0
		m.notice = "Linked installation migrated to owned copies. Start a new agent session to load the changes."
	}
	if intent == install.Uninstall {
		m.wizard, m.workflowSetup = false, false
		m.catalogOnly = false
		m.page, m.cursor = homePage, 0
		m.notice = "Managed installation removed. Start a new agent session."
		return m, nil
	}

	if m.workflowSetup {
		m.workflowSetup, m.wizard = false, false
		m.page, m.workflowOpen = workflowsPage, true
		return m, nil
	}
	if m.wizard {
		m.wizard = false
		m.page, m.cursor = managementPage, 0
		if firstInstallation {
			m.page, m.cursor = homePage, 0
		} else if m.setupOrigin == workflowsPage {
			m.page, m.workflowOpen = workflowsPage, true
		}
		m.notice += " Customize settings in Settings."
	}
	if m.depart {
		return m.leave()
	}
	if m.session.kind == instructionsSession && intent == install.Configure {
		m.page, m.cursor = agentPage, 0
	}
	return m, nil
}

func (m model) apply() (tea.Model, tea.Cmd) {
	m.busy, m.notice = true, "Applying changes… Please wait for completion or rollback."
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
	if m.errorReview {
		return []string{"Operation error", "", m.err, "", m.notice}
	}
	if m.conflictReview {
		lines := []string{"Installation blocked. Nothing applied.", ""}
		if m.status.Linked && m.applyRequest.Intent != install.Migrate {
			lines = append(lines, "Legacy linked skills require migration before configure, refresh, or uninstall.", "Return to the management menu and choose Migrate linked installation.", "")
		}
		return append(lines, m.err)
	}
	if len(m.dialogs) > 0 {
		return m.reviewLines()
	}
	lines := []string{}
	if !m.loaded {
		lines = append(lines, "Loading backend…", m.err)
	} else {
		if m.page == settingsMenuPage {
			return []string{"Settings", "", row(m.cursor == 0, "Agents") + "\tConfigure global settings and skills for each agent.", row(m.cursor == 1, "Markdown storage") + "\tChoose where plans and reviews are saved so agents can find them later.", row(m.cursor == 2, "Uninstall") + "\tRemove managed skills, guidance, and saved settings from all agents."}
		}
		if m.page == homePage {
			return m.homeLines()
		}
		if m.page == managementPage || m.page == agentPage {
			return m.overviewLines()
		} else if m.page < 0 {
			for i, name := range pageNames[:3] {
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
		lines := []string{"Choose an installed agent", ""}
		ids := m.installedProviders()
		if len(ids) == 0 {
			return append(lines, "No agents installed. Open Home › Skills to set up an agent first.")
		}
		for i, id := range ids {
			lines = append(lines, row(i == m.cursor, providerName(id))+"\tReview required workflow skills.")
		}
		return lines
	}

	if m.page == workflowsPage {
		return m.workflowLines()
	}
	if m.page < 2 {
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
