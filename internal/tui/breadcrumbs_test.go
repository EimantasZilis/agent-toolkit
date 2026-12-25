package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPageBreadcrumbHierarchy(t *testing.T) {
	cases := []struct {
		name, want string
		page       int
		configure  func(*model)
	}{
		{name: "home", page: homePage, want: "Home"},
		{name: "installation", page: managementPage, want: "Home › Settings › Agents"},
		{name: "agents", page: 0, want: "Home › Set up › Agents"},
		{name: "skills", page: 1, want: "Home › Set up › Skills"},
		{name: "settings", page: settingsMenuPage, want: "Home › Settings"},
		{name: "global settings", page: 2, want: "Home › Settings"},
		{name: "guidance", page: 2, configure: func(m *model) { m.settingsGroup = "guidance"; m.managedAgent = "codex" }, want: "Home › Settings › Agents › Codex › Global settings"},
		{name: "storage", page: 2, configure: func(m *model) { m.settingsGroup = "storage" }, want: "Home › Settings › Markdown storage"},
		{name: "setup settings", page: 2, configure: func(m *model) { m.wizard = true }, want: "Home › Set up › Customize settings"},
		{name: "setup review", page: 3, want: "Home › Set up › Review installation"},
		{name: "workflows", page: workflowsPage, want: "Home › Workflows"},
		{name: "workflow", page: workflowsPage, configure: func(m *model) { m.workflowOpen = true }, want: "Home › Workflows › " + workflows[0].name},
		{name: "help", page: 1, configure: func(m *model) { m.setOverlayFlag(helpOverlay, true) }, want: "Home › Set up › Skills › Keyboard help"},
		{name: "error", page: managementPage, configure: func(m *model) { m.setOverlayFlag(errorOverlay, true) }, want: "Home › Settings › Agents › Operation error"},
		{name: "conflict", page: managementPage, configure: func(m *model) { m.setOverlayFlag(conflictOverlay, true) }, want: "Home › Settings › Agents › Installation blocked"},
		{name: "summary", page: managementPage, configure: func(m *model) { m.setReviewDialogs([]dialog{{"Apply? [y/N]"}}) }, want: "Home › Settings › Agents › Review changes"},
		{name: "details", page: managementPage, configure: func(m *model) {
			m.setReviewDialogs([]dialog{{"Apply? [y/N]"}})
		}, want: "Home › Settings › Agents › Review changes"},
		{name: "loading", page: homePage, configure: func(m *model) { m.loaded = false }, want: "Home › Loading"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := readyModel(t, false)
			m.page = route(tc.page)
			if tc.configure != nil {
				tc.configure(&m)
			}
			if got := m.breadcrumb(); got != tc.want {
				t.Fatalf("breadcrumb = %q, want %q", got, tc.want)
			}
			m.width, m.height = 200, 30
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
	for index, workflow := range workflows {
		t.Run(workflow.name, func(t *testing.T) {
			m, _ := workflowModel(t)
			m.cursor = index
			m, _ = press(m, "enter")
			path := "Home › Workflows › " + workflow.name
			if got := m.breadcrumb(); got != path {
				t.Fatalf("opened workflow: %q", got)
			}
			m, _ = press(m, "v")
			if got := m.breadcrumb(); got != path {
				t.Fatalf("guide route changed: %q", got)
			}
			for _, size := range [][2]int{{20, 8}, {40, 12}, {80, 24}, {160, 40}} {
				m.width, m.height = size[0], size[1]
				m, _ = press(m, "pgdown")
				headerIndex := 1
				if m.height < 10 {
					headerIndex = 0
				}
				header := ansi.Strip(strings.Split(m.View().Content, "\n")[headerIndex])
				if !strings.Contains(header, workflow.name[max(0, len(workflow.name)-12):]) {
					t.Fatalf("%dx%d: current page missing from %q", m.width, m.height, header)
				}
			}
			m, _ = press(m, "enter")
			for page, label := range []string{"Agents", "Skills", "Customize settings", "Review installation"} {
				m.page = route(page)
				if got, want := m.breadcrumb(), path+" › Set up required skills › "+label; got != want {
					t.Fatalf("workflow setup page %d: %q, want %q", page, got, want)
				}
			}
		})
	}
}

func TestReviewBreadcrumbKeepsCurrentPageVisible(t *testing.T) {
	m, _ := readyModel(t, false)
	m.page = 1
	m.setReviewDialogs([]dialog{{"Apply? [y/N]"}})
	for _, width := range []int{16, 20, 40, 80, 160} {
		header := ansi.Strip(m.navigationHeader(width))
		if !strings.Contains(header, "Review changes") || strings.Contains(header, "[Summary]") || ansi.StringWidth(header) > width {
			t.Fatalf("width %d: invalid header %q", width, header)
		}
	}
}

func TestNarrowHeaderPrioritizesCurrentPageOverAppTitle(t *testing.T) {
	m, _ := readyModel(t, true)
	for _, page := range []route{settingsPage, setupReviewPage} {
		m.page = page
		for _, width := range []int{20, 31, 32, 33, 34, 40, 80} {
			header := ansi.Strip(m.navigationHeader(width))
			if !strings.Contains(header, m.routeLabel()) || ansi.StringWidth(header) > width {
				t.Fatalf("width %d: page %q missing or header too wide: %q", width, m.routeLabel(), header)
			}
		}
	}
}

func TestSkillsBreadcrumbPreservesEntryRoute(t *testing.T) {
	m, _ := readyModel(t, false)
	m.openSkills(homePage)
	assertBreadcrumb(t, m, "Home › Skills")
	m.managedAgent = "codex"
	m.openSkills(agentPage)
	assertBreadcrumb(t, m, "Home › Settings › Agents › Codex › Manage skills › Skills")
	m, _ = press(m, "esc")
	assertBreadcrumb(t, m, "Home › Settings › Agents › Codex")
}

func TestSetupReviewBreadcrumbPreservesEntryRoute(t *testing.T) {
	m, _ := workflowModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	m, _ = press(m, "enter")
	path := "Home › Workflows › Plan a change › Set up required skills › Skills"
	m.setReviewDialogs([]dialog{{"Apply? [y/N]"}})
	assertBreadcrumb(t, m, path+" › Review changes")
	m, _ = press(m, "v")
	assertBreadcrumb(t, m, path+" › Review changes")
	m, _ = press(m, "esc")
	assertBreadcrumb(t, m, path)
}

func assertBreadcrumb(t *testing.T, m model, want string) {
	t.Helper()
	if got := m.breadcrumb(); got != want {
		t.Fatalf("breadcrumb = %q, want %q", got, want)
	}
	parts := strings.Split(want, " › ")
	current := parts[len(parts)-1]
	for _, width := range []int{20, 40, 80, 200} {
		header := ansi.Strip(m.navigationHeader(width))
		if !strings.Contains(header, current) || ansi.StringWidth(header) > width {
			t.Fatalf("width %d: current page missing or header too wide: %q", width, header)
		}
	}
}
