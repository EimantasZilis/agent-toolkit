package tui

func (m *model) setWorking(working bool) {
	if working {
		m.operation = applyingOperation
	} else {
		m.operation = idleOperation
	}
}
