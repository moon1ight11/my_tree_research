package statisticsusecase

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type StatisticsUsecase interface {
	Get(ctx context.Context, userID uuid.UUID) (*domain.Statistics, error)
}
