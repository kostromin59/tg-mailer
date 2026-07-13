package models

type ChannelID NumericID[Channel]

type Channel struct {
	ID       ChannelID
	URL      string
	Name     string
	Category Category
}

type CreateChannelDTO struct {
	ID   int64
	URL  string
	Name string
}
