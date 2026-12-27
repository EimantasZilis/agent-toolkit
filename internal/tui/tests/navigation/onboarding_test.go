package navigation_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestOverviewOffersWorkflowsBeforeDetails(t *testing.T) {
	m, b := testkit.Ready(t, false)
	m.Page = session.HomePage
	m.Saved.Providers = []string{"codex", "claude"}
	m.Status.Observed = map[string][]string{"codex": {"commit-message"}, "claude": {"commit-message", "ticket-to-plan"}}
	lines := strings.Join(m.HomeLines(), "\n")
	if !strings.Contains(lines, "Claude Code: 2 skills") {
		t.Fatal("skill counts conflate identities and installations")
	}
	if strings.Index(lines, "Workflows") > strings.Index(lines, "Configured agents") {
		t.Fatal("paths precede useful actions")
	}
	for _, size := range [][2]int{{40, 12}, {80, 24}, {120, 40}} {
		m.Width, m.Height = size[0], size[1]
		content := m.View().Content
		if !strings.Contains(content, "Workflows") {
			t.Fatal("workflow entry hidden", size)
		}
		for _, line := range strings.Split(content, "\n") {
			if ansi.StringWidth(line) > m.Width {
				t.Fatal("overview overflow")
			}
		}
	}
	m, cmd := testkit.Press(m, "enter")
	if cmd != nil || m.Page != session.WorkflowsPage || len(b.Calls) != 0 {
		t.Fatal("overview did not open workflows without writes")
	}
}

func TestAgentsSetupUsesColumnsWithoutStarter(t *testing.T) {
	m, _ := testkit.Ready(t, true)
	text := strings.Join(m.SelectionLines(), "\n")
	for _, want := range []string{"Agent\tDescription", "Codex\tInstall skills", "Claude Code\tInstall skills"} {
		if !strings.Contains(text, want) {
			t.Fatal("missing agent column", want)
		}
	}
	for _, unwanted := range []string{"Starter selection", "Adjust the selection", "staged changes"} {
		if strings.Contains(text, unwanted) {
			t.Fatal("obsolete setup guidance", unwanted)
		}
	}
}

func freshModel(t *testing.T) (app.Model, *testkit.FakeBackend) {
	t.Helper()
	b := &testkit.FakeBackend{}
	m := app.New(b, t.TempDir())
	next, _ := m.Update(app.Loaded{Content: testkit.FixtureContent(), Catalog: testkit.SelectionCatalog()})
	return next.(app.Model), b
}

func TestFreshHomeOnlyOffersApplicableAreas(t *testing.T) {
	m, b := freshModel(t)
	if m.Page != session.HomePage || m.Wizard || m.Dirty() || m.Cursor != 0 {
		t.Fatal("startup did not open clean Home")
	}
	want := []session.AreaAction{session.SetupAction, session.SkillsAction, session.WorkflowsAction}
	if !slices.Equal(m.HomeActions(), want) || len(b.Calls) != 0 {
		t.Fatal("fresh Home exposes management or performed I/O")
	}
	m, _ = testkit.Press(m, "enter")
	if m.Page != session.AgentsSetupPage || !m.Wizard || m.Dirty() {
		t.Fatal("Set up did not open clean setup")
	}
	m, cmd := testkit.Press(m, "esc")
	if cmd != nil || m.Page != session.HomePage || m.Wizard || m.Dirty() {
		t.Fatal("clean setup did not return to Home")
	}
}

func TestFreshCatalogDoesNotOfferSetup(t *testing.T) {
	m, b := freshModel(t)
	m.OpenSkills(session.HomePage)
	if strings.Contains(m.Shortcuts(), "Set up") {
		t.Fatal("catalog advertises setup")
	}
	m, _ = testkit.Press(m, "i")
	if m.Page != session.SkillsPage || !m.CatalogOnly || m.Wizard || m.Dirty() || len(b.Calls) != 0 {
		t.Fatal("setup shortcut changed read-only catalog browsing")
	}
}

func TestFirstInstallationOpensFullHome(t *testing.T) {
	for _, origin := range []session.Route{session.HomePage, session.SkillsPage, session.WorkflowsPage} {
		m, _ := freshModel(t)
		m, _ = testkit.Press(m, "enter")
		m.Parents = []session.NavigationFrame{{Page: origin, Label: "Origin"}}
		m, _ = m.Result(app.Result{Action: "apply", Status: install.Status{Desired: install.Settings{Providers: []string{"codex"}, ByProvider: map[string]install.ProviderSettings{"codex": {}}}}})
		if m.Page != session.HomePage || m.Wizard || len(m.HomeActions()) != 3 || !strings.Contains(m.Notice, "Start a new agent session") {
			t.Fatal("first install did not reveal full Home")
		}
	}
}

func TestSavedAgentsSkipOnboardingEvenWithMissingFiles(t *testing.T) {
	m := app.New(&testkit.FakeBackend{}, t.TempDir())
	next, _ := m.Update(app.Loaded{Status: install.Status{Desired: install.Settings{Providers: []string{"claude"}, ByProvider: map[string]install.ProviderSettings{"claude": {}}}}})
	m = next.(app.Model)
	if m.Page != session.HomePage || m.Wizard || m.Dirty() {
		t.Fatal("saved configuration entered onboarding")
	}
}

func TestFreshWorkflowGuidesCannotStartSetup(t *testing.T) {
	for index := range testkit.FixtureContent().Guides {
		m, b := freshModel(t)
		m.Page, m.Cursor = session.WorkflowsPage, index
		m, _ = testkit.Press(m, "enter")
		before := m.Draft.Clone()
		for _, key := range []string{"enter", "space", " "} {
			var cmd tea.Cmd
			m, cmd = testkit.Press(m, key)
			if cmd != nil || m.Page != session.WorkflowsPage || !m.WorkflowOpen || m.Wizard || m.WorkflowSetup || !reflect.DeepEqual(before, m.Draft) || len(b.Calls) != 0 {
				t.Fatal("fresh workflow guide started setup or changed preferences", key)
			}
		}
		for _, width := range []int{40, 80, 120} {
			m.Width = width
			if strings.Contains(m.Shortcuts(), "setup") || strings.Contains(m.Shortcuts(), "set up") {
				t.Fatal("unavailable setup shortcut visible")
			}
		}
		m.SetOverlayFlag(session.HelpOverlay, true)
		help := strings.Join(m.BodyRows(100), "\n")
		if strings.Contains(help, "sets up skills") || strings.Contains(help, "Workflow setup:") {
			t.Fatal("help advertises unavailable workflow setup")
		}
		m.SetOverlayFlag(session.HelpOverlay, false)
		m, _ = testkit.Press(m, "esc")
		if m.WorkflowOpen || m.Cursor != index {
			t.Fatal("guide did not return to workflow list")
		}
	}
}

func TestHomeLabelsMatchInstallationState(t *testing.T) {
	m, _ := freshModel(t)
	for _, configured := range []bool{false, true} {
		if configured {
			m.Saved.Providers = []string{"codex"}
		}
		want := []string{"Explore workflows", "Browse skills"}
		if configured {
			want = []string{"Workflows", "Skills"}
		}
		for i, action := range []session.AreaAction{session.WorkflowsAction, session.SkillsAction} {
			if m.HomeLabel(action) != want[i] || !strings.Contains(strings.Join(m.HomeLines(), "\n"), want[i]) {
				t.Fatal("wrong Home label", configured, action)
			}
		}
		if !configured {
			m.Page = session.WorkflowsPage
			if m.PageBreadcrumb() != "Home › Explore workflows" {
				t.Fatal("workflow breadcrumb lost entry label")
			}
			m.OpenSkills(session.HomePage)
			if m.PageBreadcrumb() != "Home › Browse skills" {
				t.Fatal("catalog breadcrumb lost entry label")
			}
		}
	}
}
