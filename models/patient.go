package models

import (
	"time"

	"gorm.io/gorm"
)

type Patient struct {
	gorm.Model

	Hospital string `gorm:"not null"`

	HN string `gorm:"unique"`

	NationalID string
	PassportID string

	FirstNameTH string
	MiddleNameTH string
	LastNameTH string

	FirstNameEN string
	MiddleNameEN string
	LastNameEN string

	DateOfBirth time.Time

	Phone string
	Email string

	Gender string
}