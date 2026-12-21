package positionusecase

import (
	positionrepo "my_tree_research/internal/repository/position_repo"
	"my_tree_research/pkg/logger"
)

type PositionCases struct {
	positions positionrepo.PositionRepository
	logger    logger.Logger
}

func NewPositionCases(positions positionrepo.PositionRepository, log logger.Logger) PositionUsecase {
	return &PositionCases{
		positions: positions,
		logger:    log,
	}
}
