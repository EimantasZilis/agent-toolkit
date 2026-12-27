package review

import (
	"strings"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
	"github.com/charmbracelet/x/ansi"
)

func TestReviewDetailsDoNotRepeatTableFields(t *testing.T) {

	items := Items{{Group: "Install", name: "fixture", provider: "codex", details: []string{"Required by another selected skill."}}}
	details := ansi.Strip(strings.Join(contextRows(items[0], install.NativeOverlap{}, 100), "\n"))
	if strings.TrimSpace(details) != "Required by another selected skill." {
		t.Fatalf("unexpected details: %q", details)
	}
	items[0].details = nil
	if details := contextRows(items[0], install.NativeOverlap{}, 100); len(details) != 0 {
		t.Fatalf("table-only item has details: %v", details)
	}
}
