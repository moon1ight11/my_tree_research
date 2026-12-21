package userusecase

import (
	userrepo "my_tree_research/internal/repository/user_repo"
	"my_tree_research/pkg/logger"
)

type UserCases struct {
	users  userrepo.UserRepository
	logger logger.Logger
}

func NewUserUsecase(users userrepo.UserRepository, log logger.Logger) UserUsecase {
	return &UserCases{
		users:  users,
		logger: log,
	}
}
