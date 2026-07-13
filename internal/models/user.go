package models

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserID NumericID[User]

type User struct {
	ID   UserID
	Name string
}
