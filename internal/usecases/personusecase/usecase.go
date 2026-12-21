package personusecase

import (
	"my_tree_research/internal/imagestore"
	eventrepo "my_tree_research/internal/repository/event_repo"
	personrepo "my_tree_research/internal/repository/person_repo"
	userrepo "my_tree_research/internal/repository/user_repo"
	"my_tree_research/pkg/logger"
)

type PersonCases struct {
	people     personrepo.PersonRepository
	users      userrepo.UserRepository
	events     eventrepo.EventRepository
	imagestore *imagestore.Store
	logger     logger.Logger
}

func NewPersonCases(
	people personrepo.PersonRepository,
	users userrepo.UserRepository,
	events eventrepo.EventRepository,
	imageStore *imagestore.Store,
	log logger.Logger,
) PersonUsecase {
	return &PersonCases{
		people:     people,
		users:      users,
		events:     events,
		imagestore: imageStore,
		logger:     log,
	}
}
