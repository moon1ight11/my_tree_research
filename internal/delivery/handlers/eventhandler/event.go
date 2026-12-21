package eventhandler

import (
	"my_tree_research/internal/usecases/eventusecase"
	"my_tree_research/pkg/logger"
)

type EventHandler struct {
	uc     eventusecase.EventUsecase
	logger logger.Logger
}

func NewEventHandler(uc eventusecase.EventUsecase, log logger.Logger) *EventHandler {
	return &EventHandler{
		uc:     uc,
		logger: log,
	}
}
