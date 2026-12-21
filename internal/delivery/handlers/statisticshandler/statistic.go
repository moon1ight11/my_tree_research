package statisticshandler

import (
	"my_tree_research/internal/usecases/statisticsusecase"
	"my_tree_research/pkg/logger"
)

type StatisticHandler struct {
	uc     statisticsusecase.StatisticsUsecase
	logger logger.Logger
}

func NewStatisticHandler(uc statisticsusecase.StatisticsUsecase, log logger.Logger) *StatisticHandler {
	return &StatisticHandler{
		uc:     uc,
		logger: log,
	}
}
