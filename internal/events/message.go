package events

import "time"

const NewMessage string = "newMessage"

type NewMessageDTO struct {
	EventID     string    `json:"event_id,omitempty"`
	Content     string    `json:"content,omitempty"`
	MessageTime time.Time `json:"message_time,omitempty"`
	MessageID   int64     `json:"message_id,omitempty"`
	ChannelName string    `json:"channel_name,omitempty"`
	ChannelID   int64     `json:"channel_id,omitempty"`
	AccountID   string    `json:"account_id,omitempty"`
	Link        string    `json:"link,omitempty"`
	ThreadID    int64     `json:"thread_id,omitempty"`
}

func (*NewMessageDTO) Event() string {
	return NewMessage
}
