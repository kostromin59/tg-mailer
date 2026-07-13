package models

import "errors"

var (
	ErrReplyNotFound = errors.New("reply not found")
)

type ReplyID NumericID[Reply]

type Reply struct {
	ID    ReplyID
	Value string
}

type ReplyWithCategory struct {
	Reply
	Category Category
}

type CreateReplyDTO struct {
	Value string
}
