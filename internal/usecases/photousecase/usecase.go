package photousecase

import (
	"my_tree_research/internal/imagestore"
	personrepo "my_tree_research/internal/repository/person_repo"
	"my_tree_research/pkg/logger"
)

type PhotoCases struct {
	people personrepo.PersonRepository
	store  *imagestore.Store
	logger logger.Logger
}

func NewPhotoCases(people personrepo.PersonRepository, store *imagestore.Store, log logger.Logger) PhotoUsecase {
	return &PhotoCases{
		people: people,
		store:  store,
		logger: log,
	}
}
