package eventrepo

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type EventRepository interface {
	ListByPerson(ctx context.Context, personID uuid.UUID) ([]domain.LifeEvent, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.LifeEvent, error)
	GetByIDForUser(ctx context.Context, id, userID uuid.UUID) (*domain.LifeEvent, error)
	Create(ctx context.Context, e *domain.LifeEvent) (*domain.LifeEvent, error)
	Update(ctx context.Context, e *domain.LifeEvent) (*domain.LifeEvent, error)
	DeleteForUser(ctx context.Context, id, userID uuid.UUID) error
}
