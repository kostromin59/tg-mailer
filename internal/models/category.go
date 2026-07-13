package models

import "errors"

var (
	ErrCategoryNotFound = errors.New("category not found")
)

type CategoryID NumericID[Category]

type Category struct {
	ID           CategoryID
	Name         string
	Notification bool
}

type CategoryWithKeys struct {
	Category
	Keys []Key
}

type CategoryWithKeysAndChannelCategoryID struct {
	CategoryWithKeys
	ChannelCategoryID int64
}

type CategoryWithCompany struct {
	Category
	Company Company
}

type CreateCategoryDTO struct {
	Name         string
	CompanyID    int64
	Notification bool
}

type CreateFullCategoryDTO struct {
	CreateCategoryDTO
	AccountID AccountID
	Replies   []CreateReplyDTO
	Channels  []CreateChannelDTO
	Keys      []CreateKeyDTO
}
