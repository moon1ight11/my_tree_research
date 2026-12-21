package personhandler

import (
	"my_tree_research/internal/usecases/personusecase"
	"my_tree_research/pkg/logger"
)

type PersonHandler struct {
	uc     personusecase.PersonUsecase
	logger logger.Logger
}

func NewPersonHandler(uc personusecase.PersonUsecase, log logger.Logger) *PersonHandler {
	return &PersonHandler{
		uc:     uc,
		logger: log,
	}
}
