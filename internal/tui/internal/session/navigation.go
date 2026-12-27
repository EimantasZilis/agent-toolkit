package session

func (m *State) ResetDraft() {
	m.Draft = NewDraft(m.Saved)
	m.Initial = nil
	m.Removed, m.RemovedProviders = nil, nil
	m.LoadProvider()
	m.SyncOutput()
}

func (m *State) BeginInstallation() {
	action := "Set up"
	if m.Page == WorkflowsPage {
		action = "Set up required skills"
	}
	m.Session = EditSession{Kind: setupSession}
	m.CatalogOnly = false
	m.OpenPage(AgentsSetupPage, action)
	m.ResetDraft()
	m.SkillScope = nil
	m.SettingsGroup = ""
	m.Wizard = len(m.Saved.Providers) == 0
	if m.Wizard {
		m.GlobalOutput = true
		m.Draft.Output = m.OutputPath
		initial := m.DesiredSettings()
		m.Initial = &initial
	}
	m.ReplacePage(AgentsSetupPage, 0)
	if len(m.EnabledProviders()) == 1 {
		m.ReplacePage(SkillsPage, 0)
	}
}

func (m State) HomeLabel(action AreaAction) string {
	if len(m.Saved.Providers) == 0 {
		switch action {
		case WorkflowsAction:
			return "Explore workflows"
		case SkillsAction:
			return "Browse skills"
		}
	}
	return map[AreaAction]string{WorkflowsAction: "Workflows", SkillsAction: "Skills", SettingsAction: "Settings", SetupAction: "Set up"}[action]
}
