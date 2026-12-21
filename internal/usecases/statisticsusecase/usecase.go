package statisticsusecase

import (
	personrepo "my_tree_research/internal/repository/person_repo"
	userrepo "my_tree_research/internal/repository/user_repo"
	"my_tree_research/pkg/logger"
)

type StatisticCases struct {
	people personrepo.PersonRepository
	users  userrepo.UserRepository
	logger logger.Logger
}

func NewStatisticCases(
	people personrepo.PersonRepository,
	users userrepo.UserRepository,
	log logger.Logger,
) StatisticsUsecase {
	return &StatisticCases{
		people: people,
		users:  users,
		logger: log,
	}
}
