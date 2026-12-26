package testkit

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/app"
	"github.com/charmbracelet/x/ansi"
)

func AssertBreadcrumb(t *testing.T, m app.Model, want string) {
	t.Helper()
	if got := m.Breadcrumb(); got != want {
		t.Fatalf("breadcrumb = %q, want %q", got, want)
	}
	parts := strings.Split(want, " › ")
	current := parts[len(parts)-1]
	for _, width := range []int{20, 40, 80, 200} {
		header := ansi.Strip(m.NavigationHeader(width))
		if !strings.Contains(header, current) || ansi.StringWidth(header) > width {
			t.Fatalf("width %d: current page missing or header too wide: %q", width, header)
		}
	}
}
