package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestExamplePromptWrapping(t *testing.T) {
	m, _ := workflowModel(t)
	if _, ok := m.examplePromptRows("> Set up required skills", 80); ok {
		t.Fatal("focused action must remain selectable, not render as a prompt")
	}
	for _, indent := range []string{"   ", "     "} {
		for _, width := range []int{1, 2, 3, 12, 24, 80} {
			rows, ok := m.examplePromptRows(indent+"> Use ticket-context for <ticket>.", width)
			if !ok {
				t.Fatal("example prompt was not recognized")
			}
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
					if row != m.style(plain, "example-prompt") {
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
				want := padding + m.style(rule, "example-prompt-rule") + m.style(text, "example-prompt")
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

func TestWorkflowExamplesUseLabelledQuotes(t *testing.T) {
	m, _ := workflowModel(t)
	m.workflowOpen = true
	for index := range workflows {
		m.workflowIndex = index
		lines := m.workflowGuideLines()
		labels := 0
		for i, line := range lines {
			if strings.TrimSpace(line) != "Example prompt" {
				continue
			}
			labels++
			if i+1 == len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i+1]), "> Use ") {
				t.Fatalf("prompt label has no quoted prompt: %q", line)
			}
			rows := m.workflowRender([]string{line}, 80)
			if len(rows) != 1 || rows[0] != m.style(line, "muted") {
				t.Fatalf("prompt label must match supporting body text: %q", rows)
			}
		}
		if labels == 0 {
			t.Fatalf("workflow %q has no labelled prompts", workflows[index].name)
		}
		for _, width := range []int{12, 24, 80} {
			rows := m.workflowRender(lines, width)
			for _, row := range rows {
				if ansi.StringWidth(row) > width {
					t.Fatalf("workflow example exceeds width %d: %q", width, row)
				}
			}
		}
	}
}
