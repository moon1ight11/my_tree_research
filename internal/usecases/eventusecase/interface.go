package eventusecase

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type EventUsecase interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.LifeEvent, error)
	Create(ctx context.Context, userID, personID uuid.UUID, e *domain.LifeEvent) (*domain.LifeEvent, error)
	Update(ctx context.Context, userID, eventID uuid.UUID, e *domain.LifeEvent) (*domain.LifeEvent, error)
	Delete(ctx context.Context, userID, eventID uuid.UUID) error
}
