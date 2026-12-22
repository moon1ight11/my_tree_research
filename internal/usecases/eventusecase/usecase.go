package eventusecase

import (
	"context"

	"my_tree_research/internal/domain"
	eventrepo "my_tree_research/internal/repository/event_repo"
	personrepo "my_tree_research/internal/repository/person_repo"
	"my_tree_research/pkg/logger"

	"github.com/google/uuid"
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

func (c *EventCases) List(ctx context.Context, userID uuid.UUID) ([]domain.LifeEvent, error) {
	return c.events.ListByUser(ctx, userID)
}
