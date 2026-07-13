package models

import "time"

type HandledMessageID NumericID[HandledMessage]

type HandledMessage struct {
	ID          HandledMessageID
	Channel     Channel
	MessageTime time.Time
}
