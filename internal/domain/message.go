package domain

import "time"

type Message struct {
	MessageID  int
	SenderID   UserID
	ReceiverID UserID
	Content    string
	IsRead     bool
	CreatedAt  time.Time
}
