package domain

import "github.com/google/uuid"

// PersonPosition — сохранённая вручную позиция узла на карте дерева.
type PersonPosition struct {
	PersonID uuid.UUID
	X        float64
	Y        float64
}
