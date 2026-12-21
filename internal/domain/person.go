package domain

import (
	"github.com/google/uuid"
	"time"
)

type Gender string

const (
	GenderMale    Gender = "male"
	GenderFemale  Gender = "female"
	GenderUnknown Gender = "unknown"
)

func (g Gender) Valid() bool {
	switch g {
	case GenderMale, GenderFemale, GenderUnknown:
		return true
	}
	return false
}

type AliveStatus string

const (
	AliveAlive   AliveStatus = "alive"
	AliveDead    AliveStatus = "dead"
	AliveUnknown AliveStatus = "unknown"
)

func (s AliveStatus) Valid() bool {
	switch s {
	case AliveAlive, AliveDead, AliveUnknown:
		return true
	}
	return false
}

type Person struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	FirstName   string
	LastName    string
	MiddleName  *string
	MaidenName  *string
	Gender      Gender
	BirthYear   *int
	BirthPlace  *string
	DeathYear   *int
	DeathCause  *string
	DeathPlace  *string
	BurialPlace *string
	Occupation  *string
	SpouseInfo  *string
	IsAlive     AliveStatus
	PhotoPath   *string
	SearchInfo  *string
	FatherID    *uuid.UUID
	MotherID    *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PersonWithEvents struct {
	Person
	LifeEvents []LifeEvent
}

func (p Person) Age(currentYear int) *int {
	if p.BirthYear == nil {
		return nil
	}
	switch p.IsAlive {
	case AliveUnknown:
		return nil
	case AliveAlive:
		age := currentYear - *p.BirthYear
		return &age
	case AliveDead:
		if p.DeathYear == nil {
			return nil
		}
		age := *p.DeathYear - *p.BirthYear
		return &age
	}
	return nil
}
