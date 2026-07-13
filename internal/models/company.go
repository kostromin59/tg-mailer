package models

import "errors"

var (
	ErrCompanyNotFound = errors.New("company not found")
)

type CompanyID NumericID[Company]

type Company struct {
	ID          CompanyID
	Name        string
	IsActivated bool
}

type CompanyWithUsers struct {
	Company
	Users []User
}
