package positionusecase

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type PositionUsecase interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.PersonPosition, error)
	Save(ctx context.Context, userID uuid.UUID, pos domain.PersonPosition) error
	Reset(ctx context.Context, userID uuid.UUID) error
}
