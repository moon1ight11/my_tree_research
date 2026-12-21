package positionrepo

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type PositionRepository interface {
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.PersonPosition, error)
	Upsert(ctx context.Context, userID uuid.UUID, pos domain.PersonPosition) error
	DeleteByUser(ctx context.Context, userID uuid.UUID) error
}
