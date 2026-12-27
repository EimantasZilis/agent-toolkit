package navigation_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestPageBreadcrumbHierarchy(t *testing.T) {
	cases := []struct {
		name, want string
		page       int
		configure  func(*app.Model)
	}{
		{name: "home", page: session.HomePage, want: "Home"},
		{name: "installation", page: session.ManagementPage, want: "Home › Settings › Agents"},
		{name: "agents", page: 0, want: "Home › Set up › Agents"},
		{name: "skills", page: 1, want: "Home › Set up › Skills"},
		{name: "settings", page: session.SettingsMenuPage, want: "Home › Settings"},
		{name: "global settings", page: 2, want: "Home › Settings"},
		{name: "guidance", page: 2, configure: func(m *app.Model) { m.SettingsGroup = "guidance"; m.ManagedAgent = "codex" }, want: "Home › Settings › Agents › Codex › Global settings"},
		{name: "storage", page: 2, configure: func(m *app.Model) { m.SettingsGroup = "storage" }, want: "Home › Settings › Markdown storage"},
		{name: "setup settings", page: 2, configure: func(m *app.Model) { m.Wizard = true }, want: "Home › Set up › Customize settings"},
		{name: "setup review", page: 3, want: "Home › Set up › Review installation"},
		{name: "workflows", page: session.WorkflowsPage, want: "Home › Workflows"},
		{name: "workflow", page: session.WorkflowsPage, configure: func(m *app.Model) { m.WorkflowOpen = true }, want: "Home › Workflows › " + testkit.FixtureContent().Guides[0].Name},
		{name: "help", page: 1, configure: func(m *app.Model) { m.SetOverlayFlag(session.HelpOverlay, true) }, want: "Home › Set up › Skills › Keyboard help"},
		{name: "error", page: session.ManagementPage, configure: func(m *app.Model) { m.SetOverlayFlag(session.ErrorOverlay, true) }, want: "Home › Settings › Agents › Operation error"},
		{name: "conflict", page: session.ManagementPage, configure: func(m *app.Model) { m.SetOverlayFlag(session.ConflictOverlay, true) }, want: "Home › Settings › Agents › Installation blocked"},
		{name: "summary", page: session.ManagementPage, configure: func(m *app.Model) { m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}}) }, want: "Home › Settings › Agents › Review changes"},
		{name: "details", page: session.ManagementPage, configure: func(m *app.Model) {
			m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}})
		}, want: "Home › Settings › Agents › Review changes"},
		{name: "loading", page: session.HomePage, configure: func(m *app.Model) { m.Loaded = false }, want: "Home › Loading"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := testkit.Ready(t, false)
			m.Page = session.Route(tc.page)
			if tc.configure != nil {
				tc.configure(&m)
			}
			if got := m.Breadcrumb(); got != tc.want {
				t.Fatalf("breadcrumb = %q, want %q", got, tc.want)
			}
			m.Width, m.Height = 200, 30
			lines := strings.Split(ansi.Strip(m.View().Content), "\n")
			header := lines[1]
			if !strings.HasPrefix(strings.TrimSpace(strings.Trim(header, "│")), "agent-toolkit: ") {
				t.Fatalf("combined header missing: %q", header)
			}
			if !strings.HasPrefix(lines[2], "├─") || !strings.HasSuffix(lines[2], "┤") {
				t.Fatalf("breadcrumb divider missing: %q", lines[2])
			}
			for _, part := range strings.Split(tc.want, " › ") {
				if !strings.Contains(header, part) {
					t.Fatalf("header %q missing %q", header, part)
				}
			}
		})
	}
}

func TestWorkflowBreadcrumbNavigation(t *testing.T) {
	for index, workflow := range testkit.FixtureContent().Guides {
		t.Run(workflow.Name, func(t *testing.T) {
			m, _ := testkit.Workflow(t)
			m.Cursor = index
			m, _ = testkit.Press(m, "enter")
			path := "Home › Workflows › " + workflow.Name
			if got := m.Breadcrumb(); got != path {
				t.Fatalf("opened workflow: %q", got)
			}
			m, _ = testkit.Press(m, "v")
			if got := m.Breadcrumb(); got != path {
				t.Fatalf("guide route changed: %q", got)
			}
			for _, size := range [][2]int{{20, 8}, {40, 12}, {80, 24}, {160, 40}} {
				m.Width, m.Height = size[0], size[1]
				m, _ = testkit.Press(m, "pgdown")
				headerIndex := 1
				if m.Height < 10 {
					headerIndex = 0
				}
				header := ansi.Strip(strings.Split(m.View().Content, "\n")[headerIndex])
				if !strings.Contains(header, workflow.Name[max(0, len(workflow.Name)-12):]) {
					t.Fatalf("%dx%d: current page missing from %q", m.Width, m.Height, header)
				}
			}
			m, _ = testkit.Press(m, "enter")
			for page, label := range []string{"Agents", "Skills", "Customize settings", "Review installation"} {
				m.Page = session.Route(page)
				if got, want := m.Breadcrumb(), path+" › Set up required skills › "+label; got != want {
					t.Fatalf("workflow setup page %d: %q, want %q", page, got, want)
				}
			}
		})
	}
}

func TestReviewBreadcrumbKeepsCurrentPageVisible(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.Page = 1
	m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}})
	for _, width := range []int{16, 20, 40, 80, 160} {
		header := ansi.Strip(m.NavigationHeader(width))
		if !strings.Contains(header, "Review changes") || strings.Contains(header, "[Summary]") || ansi.StringWidth(header) > width {
			t.Fatalf("width %d: invalid header %q", width, header)
		}
	}
}

func TestNarrowHeaderPrioritizesCurrentPageOverAppTitle(t *testing.T) {
	m, _ := testkit.Ready(t, true)
	for _, page := range []session.Route{session.SettingsPage, session.SetupReviewPage} {
		m.Page = page
		for _, width := range []int{20, 31, 32, 33, 34, 40, 80} {
			header := ansi.Strip(m.NavigationHeader(width))
			if !strings.Contains(header, m.RouteLabel()) || ansi.StringWidth(header) > width {
				t.Fatalf("width %d: page %q missing or header too wide: %q", width, m.RouteLabel(), header)
			}
		}
	}
}

func TestSkillsBreadcrumbPreservesEntryRoute(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.OpenSkills(session.HomePage)
	testkit.AssertBreadcrumb(t, m, "Home › Skills")
	m.ManagedAgent = "codex"
	m.OpenSkills(session.AgentPage)
	testkit.AssertBreadcrumb(t, m, "Home › Settings › Agents › Codex › Manage skills › Skills")
	m, _ = testkit.Press(m, "esc")
	testkit.AssertBreadcrumb(t, m, "Home › Settings › Agents › Codex")
}

func TestSetupReviewBreadcrumbPreservesEntryRoute(t *testing.T) {
	m, _ := testkit.Workflow(t)
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	m, _ = testkit.Press(m, "enter")
	path := "Home › Workflows › Plan a change › Set up required skills › Skills"
	m.SetReviewDialogs([]session.Dialog{{Text: "Apply? [y/N]"}})
	testkit.AssertBreadcrumb(t, m, path+" › Review changes")
	m, _ = testkit.Press(m, "v")
	testkit.AssertBreadcrumb(t, m, path+" › Review changes")
	m, _ = testkit.Press(m, "esc")
	testkit.AssertBreadcrumb(t, m, path)
}
