package screen

import (
	"fmt"

	"github.com/EimantasZilis/agent-toolkit/internal/tui/internal/session"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/labels"
	"github.com/EimantasZilis/agent-toolkit/internal/tui/render"
	"github.com/charmbracelet/x/ansi"
)

// statusProjection separates semantic priority from terminal width and styling.
type statusProjection struct {
	skillSummary              bool
	Primary, Supporting, Role string
	Pending                   bool
	Confirmation              string
}

func (m Screen) ProjectStatus() statusProjection {
	s := statusProjection{Primary: "Saved configuration", Role: "muted", Pending: m.Dirty()}
	if m.Wizard {
		s.Primary = "Setup · Agents → Skills → Review"
	}
	if m.Page == session.SkillsPage {
		s.Primary = m.SkillStatus()
		s.skillSummary = true
	}
	if m.Notice != "" && (m.NoticeKind != session.FeedbackSelection || s.Pending) {
		s.skillSummary = false
		s.Primary = render.TerminalText(m.Notice)
		switch m.NoticeKind {
		case session.FeedbackAttention:
			s.Role = "accent"
		case session.FeedbackSuccess:
			s.Role = "notice"
		default:
			s.Role = "muted"
		}
		if m.Page == session.SkillsPage {
			s.Supporting = m.SkillStatus()
		}
	}
	if m.Err != "" {
		s.skillSummary = false
		s.Primary = "e: full error · " + render.TerminalText(m.Err)
		s.Role = "error"
		s.Supporting = ""
	}
	if m.Working() {
		s.skillSummary = false
		s.Primary = "Working… Please wait for the operation to finish."
		s.Role = "accent"
		s.Supporting = ""
	}
	if m.Overlay == session.ReviewOverlay {
		s.skillSummary = false
		s.Primary, s.Supporting, s.Role = "Nothing applied", "", "accent"
		if len(m.ReviewItems()) > 0 {
			s.Primary = m.ReviewItems().Status()
			s.Confirmation = "Apply? [y/N]"
		}
	}
	return s
}

func (m Screen) StatusLine(width int) string {
	s := m.ProjectStatus()
	prefix := ""
	if s.Pending {
		prefix = "Unsaved configuration · "
		if ansi.StringWidth(prefix+s.Primary+s.Confirmation) > width {
			prefix = "Unsaved · "
		}
	}
	room := max(0, width-ansi.StringWidth(prefix))
	if s.Confirmation != "" {
		// Confirmation stays complete before allocating space to pending state or totals.
		if ansi.StringWidth(prefix+s.Confirmation) > width {
			prefix = ""
			room = width
		}
		if ansi.StringWidth(s.Primary+" · "+s.Confirmation) > room {
			s.Primary = ansi.Truncate(s.Primary, max(0, room-ansi.StringWidth(s.Confirmation)-3), "…")
		}
		if s.Primary != "" {
			s.Primary += " · "
		}
		s.Primary += s.Confirmation
	} else {
		if s.skillSummary && ansi.StringWidth(s.Primary) > room {
			added, removed := m.SkillChanges()
			s.Primary = fmt.Sprintf("%s: %d installed · +%d / −%d", labels.Provider(m.Provider()), len(m.Status.Observed[m.Provider()]), added, removed)
		}
		if s.Supporting != "" && ansi.StringWidth(s.Primary+" · "+s.Supporting) <= room {
			s.Primary += " · " + s.Supporting
		}
	}
	return render.Style(ansi.Truncate(prefix, width, ""), "accent") + render.Style(ansi.Truncate(s.Primary, room, "…"), s.Role)
}
