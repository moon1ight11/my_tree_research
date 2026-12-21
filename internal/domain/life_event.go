package domain

import (
	"github.com/google/uuid"
	"time"
)

type LifeEvent struct {
    ID          uuid.UUID `json:"id"`
    PersonID    uuid.UUID `json:"person_id"`
    Year        int       `json:"year"`
    Description string    `json:"description"`
    OrderNumber int       `json:"order_number"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
