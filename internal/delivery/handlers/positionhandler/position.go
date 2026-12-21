package positionhandler

import (
	"my_tree_research/internal/usecases/positionusecase"
	"my_tree_research/pkg/logger"
)

type PositionHandler struct {
	uc     positionusecase.PositionUsecase
	logger logger.Logger
}

func NewPositionHandler(uc positionusecase.PositionUsecase, log logger.Logger) *PositionHandler {
	return &PositionHandler{
		uc:     uc,
		logger: log,
	}
}
