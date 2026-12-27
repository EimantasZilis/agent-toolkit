package session

import (
	"github.com/EimantasZilis/agent-toolkit/internal/tui/review"
)

func (m State) ReviewVisible() bool {
	return m.Loaded && m.Overlay == ReviewOverlay
}

func (m State) ReviewItems() review.Items {
	return review.Build(m.Saved, m.Preview, m.OutputPathsToCreate)
}
