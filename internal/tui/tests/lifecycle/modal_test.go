package lifecycle_test

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/tests/internal/testkit"
	"github.com/charmbracelet/x/ansi"
)

func TestRefreshPromptKeepsItsOwnActionsInCompactLayout(t *testing.T) {
	m, _ := testkit.Ready(t, false)
	m.RefreshPending = true
	for _, size := range [][2]int{{72, 24}, {30, 8}, {12, 6}, {5, 6}} {
		m.Width, m.Height = size[0], size[1]
		view := ansi.Strip(m.UnsavedOverlay(""))
		if strings.Contains(view, "s save ·") || strings.Contains(view, "s Save ·") {
			t.Fatalf("refresh shows an unavailable save action at %v", size)
		}
	}
}
