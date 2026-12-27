// Package session manages editable preferences and navigation state.
package session

import (
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/skills"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/workflow"
)

const UnsavedPrompt = "There are unsaved changes in the configuration."

type Dialog struct{ Text string }

type State struct {
	workflow.Content
	NavigationState
	reviewState
	settingsViewState
	setupState
	SkillBrowserState
	Session      EditSession
	ManagedAgent string
	CatalogOnly  bool

	Root                  string
	Loaded, Wizard        bool
	Cursor, Width, Height int
	Saved                 install.Settings
	Draft                 Draft
	Catalog               skills.Catalog
	Status                install.Status
	Removed               []string
	RemovedProviders      map[string][]string
	QuitAfter             bool
	Overlay               overlayKind
	overlayReturn         overlayReturn
	Operation             OperationKind
	RefreshPending        bool
	Depart                bool
	Err                   string
	Notice                string
	NoticeKind            feedbackKind
	Scroll                int
	ManualScroll          bool
	Positions             [5]int
	WorkflowIndex         int
	WorkflowOpen          bool
	WorkflowScroll        int
	WorkflowStepIndex     int
}

type SkillBrowserState struct {
	SkillScope                     []string // nil exposes the full catalog; otherwise limits selection and bulk actions.
	ActiveProvider                 string
	skillPositions                 map[string]skillPosition
	Expanded                       map[string]bool
	DescriptionScroll              int
	Searches                       map[string]string
	EditingSearch                  bool
	SearchProvider, OriginalSearch string
}

type setupState struct {
	WorkflowTargets []string
	WorkflowSetup   bool
	Initial         *install.Settings
}

type settingsViewState struct {
	SettingsGroup            string
	SettingsDetails          bool
	GlobalOutput             bool
	OutputPath, OriginalPath string
	OutputPathsToCreate      []string
	EditingPath              bool
	PathCursor               int
	CreateOutput             bool
}

type reviewState struct {
	ReviewAction string
	Preview      install.Preview
	ApplyRequest install.Request
	Dialogs      []Dialog
	ReviewIndex  int
	ReviewScroll int
}

// New sets the initial loading, navigation, and browser state.
func New(root string) State {
	return State{Root: root, NavigationState: NavigationState{Page: ConfigurePage}, Operation: LoadingOperation, Width: 80, Height: 24, SkillBrowserState: SkillBrowserState{Expanded: map[string]bool{}}}
}
