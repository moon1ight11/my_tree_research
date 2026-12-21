package positionusecase

import (
	"context"

	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

func (u *PositionCases) List(ctx context.Context, userID uuid.UUID) ([]domain.PersonPosition, error) {
	positions, err := u.positions.ListByUser(ctx, userID)
	if err != nil {
		return nil, wrap("List", err)
	}
	return positions, nil
}

func (u *PositionCases) Save(ctx context.Context, userID uuid.UUID, pos domain.PersonPosition) error {
	if err := u.positions.Upsert(ctx, userID, pos); err != nil {
		return wrap("Save", err)
	}
	return nil
}

func (u *PositionCases) Reset(ctx context.Context, userID uuid.UUID) error {
	if err := u.positions.DeleteByUser(ctx, userID); err != nil {
		return wrap("Reset", err)
	}
	return nil
}
