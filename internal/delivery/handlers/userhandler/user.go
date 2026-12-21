package userhandler

import (
	"my_tree_research/internal/config"
	"my_tree_research/internal/usecases/userusecase"
	"my_tree_research/pkg/jwt"
	"my_tree_research/pkg/logger"
)

type UserHandler struct {
	uc     userusecase.UserUsecase
	jwt    *jwt.JWTManager
	cfg    *config.Config
	logger logger.Logger
}

func NewUserHandler(uc userusecase.UserUsecase, jwtMgr *jwt.JWTManager, cfg *config.Config, log logger.Logger) *UserHandler {
	return &UserHandler{uc: uc, jwt: jwtMgr, cfg: cfg, logger: log}
}
