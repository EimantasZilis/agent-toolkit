package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestExamplePromptWrapping(t *testing.T) {
	for _, indent := range []string{"   ", "     "} {
		for _, width := range []int{1, 2, 3, 12, 24, 80} {
			rows := exampleQuoteRows("Use ticket-context for <ticket>.", len(indent), width)
			var content strings.Builder
			for _, row := range rows {
				plain := ansi.Strip(row)
				if ansi.StringWidth(row) > width {
					t.Fatalf("prompt exceeds width %d: %q", width, row)
				}
				if width < 3 {
					if plain == "│" {
						continue
					}
					if row != Style(plain, "example-prompt") {
						t.Fatalf("compact prompt lost italic styling: %q", row)
					}
					content.WriteString(strings.TrimRight(plain, " "))
					continue
				}
				left, right := 1, 0
				if width >= 6 {
					left, right = 2, 1
					first := strings.TrimSpace(strings.ReplaceAll(ansi.Strip(rows[0]), "│", ""))
					last := strings.TrimSpace(strings.ReplaceAll(ansi.Strip(rows[len(rows)-1]), "│", ""))
					if first == "" || last == "" {
						t.Fatal("prompt must have no extra blank rows above or below its text")
					}
				}
				padding := strings.Repeat(" ", min(len(indent), width-left-right-2))
				rule := "│" + strings.Repeat(" ", left)
				text, found := strings.CutPrefix(plain, padding+rule)
				if !found {
					t.Fatalf("wrapped prompt lost its quote rule or inset: %q", row)
				}
				want := padding + Style(rule, "example-prompt-rule") + Style(text, "example-prompt")
				if row != want {
					t.Fatalf("wrapped prompt lost its styling: %q", row)
				}
				content.WriteString(strings.ReplaceAll(text, " ", ""))
			}
			if strings.ReplaceAll(content.String(), " ", "") != "Useticket-contextfor<ticket>." {
				t.Fatalf("prompt text lost during wrapping at width %d: %q", width, content.String())
			}
		}
	}
}
