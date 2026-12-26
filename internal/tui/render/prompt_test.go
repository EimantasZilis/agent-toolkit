package render

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPromptSeparatesPaddedContentAndShortcutBanner(t *testing.T) {
	p := Prompt{
		Title:     "Unsaved changes",
		Body:      "Pending edits",
		Shortcuts: "s Save · d Discard changes · Esc Cancel",
	}
	rendered := strings.Join(p.rows(72, 30), "\n")
	if !strings.Contains(rendered, SectionHeading(p.Title, 66)) {
		t.Fatal("prompt title does not use the shared section heading")
	}
	rows := strings.Split(ansi.Strip(rendered), "\n")
	if !strings.HasPrefix(rows[0], "┌") || !strings.HasSuffix(rows[len(rows)-1], "┘") {
		t.Fatal("prompt border needs square corners")
	}
	divider := -1
	for i, row := range rows {
		if strings.HasPrefix(row, "├") {
			divider = i
		}
		if i > 0 && i < len(rows)-1 && !strings.HasPrefix(row, "├") {
			if !strings.HasPrefix(row, "│  ") || !strings.HasSuffix(row, "  │") {
				t.Fatalf("missing content padding: %q", row)
			}
		}
	}
	if divider < 0 || strings.Trim(rows[1], "│ ") != "" || strings.Trim(rows[divider-1], "│ ") != "" {
		t.Fatal("content needs vertical padding and a separate footer divider")
	}
	body, footer := strings.Join(rows[:divider], "\n"), strings.Join(rows[divider+1:], "\n")
	if !strings.Contains(body, "Pending edits") || strings.Contains(body, "s Save") {
		t.Fatal("message and shortcuts are mixed")
	}
	for _, action := range []string{"s Save", "d Discard changes", "Esc Cancel"} {
		if strings.Count(footer, action) != 1 {
			t.Fatalf("footer must show %q exactly once", action)
		}
	}
}

func TestPromptSupportsOtherInformationAndEscapesControls(t *testing.T) {
	p := Prompt{Title: "Installation information", Body: "First line\n日本語 \x1b[31m", Shortcuts: "Enter Close"}
	for _, size := range [][2]int{{72, 24}, {30, 8}, {12, 6}, {5, 6}, {4, 5}, {1, 1}} {
		for _, actions := range []bool{true, false} {
			t.Run(fmt.Sprintf("%v/actions=%t", size, actions), func(t *testing.T) {
				info := p
				if !actions {
					info.Shortcuts = ""
				}
				width, height := size[0], size[1]
				view := info.Overlay("background", width, height)
				if len(strings.Split(view, "\n")) > height {
					t.Fatal("prompt exceeds available height")
				}
				for _, row := range strings.Split(view, "\n") {
					if ansi.StringWidth(row) > width {
						t.Fatalf("prompt exceeds available width: %q", row)
					}
				}
				if width == 72 && !strings.Contains(ansi.Strip(view), `日本語 \x1b[31m`) {
					t.Fatal("information text was hidden or interpreted as a control")
				}
			})
		}
	}
}

func TestPromptWrapPreservesParagraphsAndEscapesControls(t *testing.T) {
	got := WrapParagraphs("Description\n\nFirst paragraph\nSecond paragraph\n\x1b[31m\ttext\r", 72)
	want := []string{"Description", "", "First paragraph", "Second paragraph", `\x1b[31m\ttext\r`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("prompt rows = %q, want %q", got, want)
	}
}
