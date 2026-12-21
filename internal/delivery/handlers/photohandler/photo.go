package photohandler

import (
	"my_tree_research/internal/config"
	"my_tree_research/internal/usecases/photousecase"
	"my_tree_research/pkg/logger"
)

type PhotoHandler struct {
	uc     photousecase.PhotoUsecase
	cfg    *config.Config
	logger logger.Logger
}

func NewPhotoHandler(uc photousecase.PhotoUsecase, cfg *config.Config, log logger.Logger) *PhotoHandler {
	return &PhotoHandler{
		uc:     uc,
		cfg:    cfg,
		logger: log,
	}
}
