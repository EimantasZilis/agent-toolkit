package keymap

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Footer compacts the complete list before dropping secondary commands.
// Quit (or restoring an editor before quitting) remains visible when it fits.
func (bindings Bindings) Footer(width int, includeQuit bool) string {
	actions := bindings.Available(true)
	if !includeQuit {
		actions = slices.DeleteFunc(actions, func(a Binding) bool { return a.ID == Quit })
	}
	// Keep the exit control at the same end of the footer at every width.
	var exit []Binding
	actions = slices.DeleteFunc(actions, func(a Binding) bool {
		if a.ID == Quit || a.ID == RestoreInput {
			exit = append(exit, a)
			return true
		}
		return false
	})
	actions = append(actions, exit...)

	labels := func(compact bool) []string {
		var out []string
		for _, a := range actions {
			label := a.Label
			if compact {
				label = a.Compact
			}
			if label != "" {
				out = append(out, label)
			}
		}
		return out
	}
	for _, compact := range []bool{false, true} {
		text := strings.Join(labels(compact), " · ")
		if ansi.StringWidth(text) <= width {
			return text
		}
	}
	anchor := ""
	for _, a := range actions {
		if a.ID == Quit || a.ID == RestoreInput {
			anchor = a.Compact
		}
	}
	if ansi.StringWidth(anchor) > width {
		return ""
	}
	room := width
	if anchor != "" {
		room -= ansi.StringWidth(anchor) + 3
	}
	var selected []string
	for _, a := range actions {
		if a.ID == Quit || a.ID == RestoreInput {
			continue
		}
		label := a.Compact
		next := strings.Join(append(append([]string{}, selected...), label), " · ")
		if label != "" && ansi.StringWidth(next) <= room {
			selected = append(selected, label)
		}
	}
	if anchor != "" {
		selected = append(selected, anchor)
	}
	return strings.Join(selected, " · ")
}

// WithExit fits whole shortcuts alongside a persistent exit control.
func WithExit(text, quit string, width int) string {
	if width < ansi.StringWidth(quit)+3 {
		return ansi.Truncate(quit, width, "")
	}
	text = fitActions(strings.Split(text, " · "), width-ansi.StringWidth(quit)-3)
	if text == "" {
		return quit
	}
	return text + " · " + quit
}

// fitActions drops whole secondary actions instead of cutting a shortcut in half.
func fitActions(actions []string, width int) string {
	var visible []string
	seen := map[string]bool{}
	for _, action := range actions {
		if seen[action] {
			continue
		}
		seen[action] = true
		next := strings.Join(append(append([]string{}, visible...), action), " · ")
		if ansi.StringWidth(next) <= width {
			visible = append(visible, action)
		}
	}
	return strings.Join(visible, " · ")
}
