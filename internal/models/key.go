package models

import "errors"

var (
	ErrKeyNotFound = errors.New("key not found")
)

type KeyType string

const (
	IncludeKeyType = "include"
	ExcludeKeyType = "exclude"
)

type KeyID NumericID[Key]

type Key struct {
	ID    KeyID
	Type  KeyType
	Value string
}

type KeyWithCategory struct {
	Key
	Category Category
}

type CreateKeyDTO struct {
	Type  string
	Value string
}
