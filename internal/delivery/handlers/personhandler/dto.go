package personhandler

import (
	"my_tree_research/internal/domain"
	"time"

	"github.com/google/uuid"
)

type PersonRequest struct {
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	MiddleName  *string `json:"middle_name"`
	MaidenName  *string `json:"maiden_name"`
	Gender      string  `json:"gender"`
	BirthYear   *int    `json:"birth_year"`
	BirthPlace  *string `json:"birth_place"`
	DeathYear   *int    `json:"death_year"`
	DeathCause  *string `json:"death_cause"`
	DeathPlace  *string `json:"death_place"`
	BurialPlace *string `json:"burial_place"`
	Occupation  *string `json:"occupation"`
	SpouseInfo  *string `json:"spouse_info"`
	IsAlive     string  `json:"is_alive"`
	SearchInfo  *string `json:"search_info"`
	FatherID    *string `json:"father_id"`
	MotherID    *string `json:"mother_id"`
}

type PersonResponse struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	MiddleName  *string    `json:"middle_name"`
	MaidenName  *string    `json:"maiden_name"`
	Gender      string     `json:"gender"`
	BirthYear   *int       `json:"birth_year"`
	BirthPlace  *string    `json:"birth_place"`
	DeathYear   *int       `json:"death_year"`
	DeathCause  *string    `json:"death_cause"`
	DeathPlace  *string    `json:"death_place"`
	BurialPlace *string    `json:"burial_place"`
	Occupation  *string    `json:"occupation"`
	SpouseInfo  *string    `json:"spouse_info"`
	IsAlive     string     `json:"is_alive"`
	PhotoPath   *string    `json:"photo_path"`
	SearchInfo  *string    `json:"search_info"`
	FatherID    *uuid.UUID `json:"father_id"`
	MotherID    *uuid.UUID `json:"mother_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Age         *int       `json:"age"`
}

type PersonWithEventsResponse struct {
	PersonResponse
	LifeEvents []domain.LifeEvent `json:"life_events"`
}
