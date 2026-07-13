package models

import "errors"

var (
	ErrAccountNotFound = errors.New("account not found")
)

type AccountID StringID[Account]

type Account struct {
	ID            AccountID
	Username      string
	Phone         string
	TGAPIID       int32
	TGAPIHash     string
	Company       *Company
	IsUserAccount bool
}
