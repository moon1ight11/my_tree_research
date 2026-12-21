package statisticsusecase

import (
	"context"
	"fmt"
	"my_tree_research/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (u *StatisticCases) Get(ctx context.Context, userID uuid.UUID) (*domain.Statistics, error) {
	start := time.Now()

	people, err := u.people.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("statisticsusecase.Get: %w", err)
	}

	user, err := u.users.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("statisticsusecase.Get: %w", err)
	}

	currentYear := time.Now().Year()
	stats := domain.ComputeStatistics(people, user.RootPersonID, currentYear)

	u.logger.Info("statistics computed",
		"user_id", userID,
		"people_count", len(people),
		"duration_ms", time.Since(start).Milliseconds())
	return &stats, nil
}
