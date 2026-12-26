package session

type feedbackKind uint8

const (
	FeedbackInfo feedbackKind = iota
	FeedbackAttention
	FeedbackSuccess
	FeedbackSelection
)

func (m *State) SetNotice(text string, kind feedbackKind) {
	m.Notice, m.NoticeKind = text, kind
}
