package events

import "time"

const Notify string = "notify"

type NotifyDTO struct {
	EventID            string    `json:"event_id,omitempty"`
	MessageID          int64     `json:"message_id,omitempty"`
	MessageChannelID   int64     `json:"message_channel_id,omitempty"`
	MessageChannelName string    `json:"message_channel_name,omitempty"`
	MessageTime        time.Time `json:"message_time,omitempty"`
	MessageContent     string    `json:"message_content,omitempty"`
	ChannelCategoryID  int64     `json:"channel_category_id,omitempty"`
	CategoryID         int64     `json:"category_id,omitempty"`
	CategoryName       string    `json:"category_name,omitempty"`
	MessageLink        string    `json:"post_link,omitempty"`
	Notification       bool      `json:"notification,omitempty"`
	AccountID          string    `json:"account_id,omitempty"`
	ThreadID           int64     `json:"thread_id,omitempty"`
}

func (*NotifyDTO) Event() string {
	return Notify
}
