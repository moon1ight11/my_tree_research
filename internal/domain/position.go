package domain

import "github.com/google/uuid"

type PersonPosition struct {
	PersonID uuid.UUID
	X        float64
	Y        float64
}
