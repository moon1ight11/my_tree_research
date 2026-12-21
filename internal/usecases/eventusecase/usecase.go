package eventusecase

import (
	eventrepo "my_tree_research/internal/repository/event_repo"
	personrepo "my_tree_research/internal/repository/person_repo"
	"my_tree_research/pkg/logger"
)

type EventCases struct {
	events eventrepo.EventRepository
	people personrepo.PersonRepository
	logger logger.Logger
}

func NewEventCases(events eventrepo.EventRepository, people personrepo.PersonRepository, log logger.Logger) EventUsecase {
	return &EventCases{
		events: events,
		people: people,
		logger: log,
	}
}


