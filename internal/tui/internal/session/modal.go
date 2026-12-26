package session

type overlayKind uint8

const (
	NoOverlay overlayKind = iota
	HelpOverlay
	UnsavedOverlayKind
	ReviewOverlay
	ConflictOverlay
	ErrorOverlay
)

type OperationKind uint8

const (
	IdleOperation OperationKind = iota
	LoadingOperation
	PreviewingOperation
	ApplyingOperation
)

type overlayReturn struct {
	cursor, scroll int
	manualScroll   bool
}

func (m State) Working() bool { return m.Operation != IdleOperation }

// showOverlay replaces the modal kind without adding navigation history. Its
// return viewport always belongs to the underlying page, even on replacement.
func (m *State) ShowOverlay(kind overlayKind) {
	if m.Overlay == NoOverlay {
		m.overlayReturn = overlayReturn{m.Cursor, m.Scroll, m.ManualScroll}
	}
	m.Overlay = kind
	if kind != ReviewOverlay {
		m.Dialogs = nil
	}
}

func (m *State) CloseOverlay() {
	if m.Overlay == NoOverlay {
		return
	}
	m.Overlay = NoOverlay
	m.Cursor, m.Scroll, m.ManualScroll = m.overlayReturn.cursor, m.overlayReturn.scroll, m.overlayReturn.manualScroll
	m.Dialogs = nil
}

func (m *State) SetOverlayFlag(kind overlayKind, enabled bool) {
	if enabled {
		m.ShowOverlay(kind)
	} else if m.Overlay == kind {
		m.CloseOverlay()
	}
}

func (m *State) SetReviewDialogs(dialogs []Dialog) {
	if len(dialogs) == 0 {
		m.SetOverlayFlag(ReviewOverlay, false)
		return
	}
	m.ShowOverlay(ReviewOverlay)
	m.Dialogs = dialogs
}
