// Package keymap resolves keyboard bindings and formats the available controls.
package keymap

import "slices"

// ID identifies a semantic keyboard action.
type ID uint8

const (
	Quit ID = iota
	Back
	Help
	CloseHelp
	Error
	Retry
	Move
	Activate
	Expand
	Toggle
	Group
	Explain
	Fold
	Bulk
	Agent
	Search
	ClearFilter
	Paths
	Save
	Tabs
	Scroll
	ScrollLines
	Apply
	CancelReview
	Discard
	CancelDeparture
	AcceptInput
	RestoreInput
	ClearInput
	DeleteInput
	MoveInput
)

// Binding describes the keys, availability, and help text for one action.
type Binding struct {
	ID                   ID
	Keys                 []string
	Label, Compact, Help string
	priority             int
	Available, Hidden    bool
}

// Command defines a binding in the current view.
func Command(id ID, keys []string, label, compact, help string, priority int, available bool) Binding {
	return Binding{ID: id, Keys: keys, Label: label, Compact: compact, Help: help, priority: priority, Available: available}
}

// Bindings contains the controls defined for a view.
type Bindings []Binding

// Available returns active bindings in priority order, optionally omitting hidden controls.
func (bindings Bindings) Available(advertised bool) Bindings {
	result := []Binding{}
	for _, a := range bindings {
		if a.Available && (!advertised || !a.Hidden) {
			result = append(result, a)
		}
	}
	slices.SortStableFunc(result, func(a, b Binding) int { return a.priority - b.priority })
	return result
}

// ForKey resolves an active key alias.
func (bindings Bindings) ForKey(key string) (Binding, bool) {
	for _, a := range bindings.Available(false) {
		if slices.Contains(a.Keys, key) {
			return a, true
		}
	}
	return Binding{}, false
}
