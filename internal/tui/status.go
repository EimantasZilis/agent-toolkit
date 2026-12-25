package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type feedbackKind uint8

const (
	feedbackInfo feedbackKind = iota
	feedbackAttention
	feedbackSuccess
	feedbackSelection
)

func (m *model) setNotice(text string, kind feedbackKind) {
	m.notice, m.noticeKind = text, kind
}

// statusProjection separates semantic priority from terminal width and styling.
type statusProjection struct {
	skillSummary              bool
	primary, supporting, role string
	pending                   bool
	confirmation              string
}

func (m model) projectStatus() statusProjection {
	s := statusProjection{primary: "Saved configuration", role: "muted", pending: m.dirty()}
	if m.wizard {
		s.primary = "Setup · Agents → Skills → Review"
	}
	if m.page == skillsPage {
		s.primary = m.skillStatus()
		s.skillSummary = true
	}
	if m.notice != "" && (m.noticeKind != feedbackSelection || s.pending) {
		s.skillSummary = false
		s.primary = terminalText(m.notice)
		switch m.noticeKind {
		case feedbackAttention:
			s.role = "accent"
		case feedbackSuccess:
			s.role = "notice"
		default:
			s.role = "muted"
		}
		if m.page == skillsPage {
			s.supporting = m.skillStatus()
		}
	}
	if m.err != "" {
		s.skillSummary = false
		s.primary = "e: full error · " + terminalText(m.err)
		s.role = "error"
		s.supporting = ""
	}
	if m.working() {
		s.skillSummary = false
		s.primary = "Working… Please wait for the operation to finish."
		s.role = "accent"
		s.supporting = ""
	}
	if m.overlay == reviewOverlay {
		s.skillSummary = false
		s.primary, s.supporting, s.role = "Nothing applied", "", "accent"
		if len(m.reviewItems()) > 0 {
			s.primary = m.reviewStatus()
			s.confirmation = "Apply? [y/N]"
		}
	}
	return s
}

func (m model) statusLine(width int) string {
	s := m.projectStatus()
	prefix := ""
	if s.pending {
		prefix = "Unsaved configuration · "
		if ansi.StringWidth(prefix+s.primary+s.confirmation) > width {
			prefix = "Unsaved · "
		}
	}
	room := max(0, width-ansi.StringWidth(prefix))
	if s.confirmation != "" {
		// Confirmation stays complete before allocating space to pending state or totals.
		if ansi.StringWidth(prefix+s.confirmation) > width {
			prefix = ""
			room = width
		}
		if ansi.StringWidth(s.primary+" · "+s.confirmation) > room {
			s.primary = ansi.Truncate(s.primary, max(0, room-ansi.StringWidth(s.confirmation)-3), "…")
		}
		if s.primary != "" {
			s.primary += " · "
		}
		s.primary += s.confirmation
	} else {
		if s.skillSummary && ansi.StringWidth(s.primary) > room {
			added, removed := m.skillChanges()
			s.primary = fmt.Sprintf("%s: %d installed · +%d / −%d", providerName(m.provider()), len(m.status.Observed[m.provider()]), added, removed)
		}
		if s.supporting != "" && ansi.StringWidth(s.primary+" · "+s.supporting) <= room {
			s.primary += " · " + s.supporting
		}
	}
	return m.style(ansi.Truncate(prefix, width, ""), "accent") + m.style(ansi.Truncate(s.primary, room, "…"), s.role)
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
