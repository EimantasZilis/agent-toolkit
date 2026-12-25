package tui

type overlayKind uint8

const (
	noOverlay overlayKind = iota
	helpOverlay
	unsavedOverlayKind
	reviewOverlay
	conflictOverlay
	errorOverlay
)

type operationKind uint8

const (
	idleOperation operationKind = iota
	loadingOperation
	previewingOperation
	applyingOperation
)

type overlayReturn struct {
	cursor, scroll int
	manualScroll   bool
}

func (m model) working() bool { return m.operation != idleOperation }

// showOverlay replaces the modal kind without adding navigation history. Its
// return viewport always belongs to the underlying page, even on replacement.
func (m *model) showOverlay(kind overlayKind) {
	if m.overlay == noOverlay {
		m.overlayReturn = overlayReturn{m.cursor, m.scroll, m.manualScroll}
	}
	m.overlay = kind
	if kind != reviewOverlay {
		m.dialogs = nil
	}
}
func (m *model) closeOverlay() {
	if m.overlay == noOverlay {
		return
	}
	m.overlay = noOverlay
	m.cursor, m.scroll, m.manualScroll = m.overlayReturn.cursor, m.overlayReturn.scroll, m.overlayReturn.manualScroll
	m.dialogs = nil
}
func (m *model) setOverlayFlag(kind overlayKind, enabled bool) {
	if enabled {
		m.showOverlay(kind)
	} else if m.overlay == kind {
		m.closeOverlay()
	}
}
func (m *model) setReviewDialogs(dialogs []dialog) {
	if len(dialogs) == 0 {
		m.setOverlayFlag(reviewOverlay, false)
		return
	}
	m.showOverlay(reviewOverlay)
	m.dialogs = dialogs
}
