package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestOverviewOffersWorkflowsBeforeDetails(t *testing.T) {
	m, b := readyModel(t, false)
	m.page = homePage
	m.saved.Providers = []string{"codex", "claude"}
	m.status.Observed = map[string][]string{"codex": {"commit-message"}, "claude": {"commit-message", "ticket-to-plan"}}
	lines := strings.Join(m.homeLines(), "\n")
	if !strings.Contains(lines, "Claude Code: 2 skills") {
		t.Fatal("skill counts conflate identities and installations")
	}
	if strings.Index(lines, "Workflows") > strings.Index(lines, "Configured agents") {
		t.Fatal("paths precede useful actions")
	}
	for _, size := range [][2]int{{40, 12}, {80, 24}, {120, 40}} {
		m.width, m.height = size[0], size[1]
		content := m.View().Content
		if !strings.Contains(content, "Workflows") {
			t.Fatal("workflow entry hidden", size)
		}
		for _, line := range strings.Split(content, "\n") {
			if ansi.StringWidth(line) > m.width {
				t.Fatal("overview overflow")
			}
		}
	}
	m, cmd := press(m, "enter")
	if cmd != nil || m.page != workflowsPage || len(b.calls) != 0 {
		t.Fatal("overview did not open workflows without writes")
	}
}

func TestAgentsSetupUsesColumnsWithoutStarter(t *testing.T) {
	m, _ := readyModel(t, true)
	text := strings.Join(m.selectionLines(), "\n")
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

func freshModel(t *testing.T) (model, *fakeBackend) {
	t.Helper()
	b := &fakeBackend{}
	m := newModel(b, t.TempDir())
	next, _ := m.Update(loadedMsg{catalog: selectionCatalog()})
	return next.(model), b
}

func TestFreshHomeOnlyOffersApplicableAreas(t *testing.T) {
	m, b := freshModel(t)
	if m.page != homePage || m.wizard || m.dirty() || m.cursor != 0 {
		t.Fatal("startup did not open clean Home")
	}
	want := []areaAction{setupAction, skillsAction, workflowsAction}
	if !slices.Equal(m.homeActions(), want) || len(b.calls) != 0 {
		t.Fatal("fresh Home exposes management or performed I/O")
	}
	m, _ = press(m, "enter")
	if m.page != agentsSetupPage || !m.wizard || m.dirty() {
		t.Fatal("Set up did not open clean setup")
	}
	m, cmd := press(m, "esc")
	if cmd != nil || m.page != homePage || m.wizard || m.dirty() {
		t.Fatal("clean setup did not return to Home")
	}
}

func TestFreshCatalogDoesNotOfferSetup(t *testing.T) {
	m, b := freshModel(t)
	m.openSkills(homePage)
	if strings.Contains(m.shortcuts(), "Set up") {
		t.Fatal("catalog advertises setup")
	}
	m, _ = press(m, "i")
	if m.page != skillsPage || !m.catalogOnly || m.wizard || m.dirty() || len(b.calls) != 0 {
		t.Fatal("setup shortcut changed read-only catalog browsing")
	}
}

func TestFirstInstallationOpensFullHome(t *testing.T) {
	for _, origin := range []route{homePage, skillsPage, workflowsPage} {
		m, _ := freshModel(t)
		m, _ = press(m, "enter")
		m.parents = []navigationFrame{{page: origin, label: "Origin"}}
		next, _ := m.result(resultMsg{action: "apply", response: response{Desired: settings{Providers: []string{"codex"}}}})
		m = next.(model)
		if m.page != homePage || m.wizard || len(m.homeActions()) != 3 || !strings.Contains(m.notice, "Start a new agent session") {
			t.Fatal("first install did not reveal full Home")
		}
	}
}

func TestSavedAgentsSkipOnboardingEvenWithMissingFiles(t *testing.T) {
	m := newModel(&fakeBackend{}, t.TempDir())
	next, _ := m.Update(loadedMsg{status: response{Desired: settings{Providers: []string{"claude"}}}})
	m = next.(model)
	if m.page != homePage || m.wizard || m.dirty() {
		t.Fatal("saved configuration entered onboarding")
	}
}

func TestFreshWorkflowGuidesCannotStartSetup(t *testing.T) {
	for index := range workflows {
		m, b := freshModel(t)
		m.page, m.cursor = workflowsPage, index
		m, _ = press(m, "enter")
		before := clone(m.draft)
		for _, key := range []string{"enter", "space", " "} {
			var cmd tea.Cmd
			m, cmd = press(m, key)
			if cmd != nil || m.page != workflowsPage || !m.workflowOpen || m.wizard || m.workflowSetup || !reflect.DeepEqual(before, m.draft) || len(b.calls) != 0 {
				t.Fatal("fresh workflow guide started setup or changed preferences", key)
			}
		}
		for _, width := range []int{40, 80, 120} {
			m.width = width
			if strings.Contains(m.shortcuts(), "setup") || strings.Contains(m.shortcuts(), "set up") {
				t.Fatal("unavailable setup shortcut visible")
			}
		}
		m.setOverlayFlag(helpOverlay, true)
		help := strings.Join(m.bodyRows(100), "\n")
		if strings.Contains(help, "sets up skills") || strings.Contains(help, "Workflow setup:") {
			t.Fatal("help advertises unavailable workflow setup")
		}
		m.setOverlayFlag(helpOverlay, false)
		m, _ = press(m, "esc")
		if m.workflowOpen || m.cursor != index {
			t.Fatal("guide did not return to workflow list")
		}
	}
}

func TestHomeLabelsMatchInstallationState(t *testing.T) {
	m, _ := freshModel(t)
	for _, configured := range []bool{false, true} {
		if configured {
			m.saved.Providers = []string{"codex"}
		}
		want := []string{"Explore workflows", "Browse skills"}
		if configured {
			want = []string{"Workflows", "Skills"}
		}
		for i, action := range []areaAction{workflowsAction, skillsAction} {
			if m.homeLabel(action) != want[i] || !strings.Contains(strings.Join(m.homeLines(), "\n"), want[i]) {
				t.Fatal("wrong Home label", configured, action)
			}
		}
		if !configured {
			m.page = workflowsPage
			if m.pageBreadcrumb() != "Home › Explore workflows" {
				t.Fatal("workflow breadcrumb lost entry label")
			}
			m.openSkills(homePage)
			if m.pageBreadcrumb() != "Home › Browse skills" {
				t.Fatal("catalog breadcrumb lost entry label")
			}
		}
	}
}
