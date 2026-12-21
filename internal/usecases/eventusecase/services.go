package eventusecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"my_tree_research/internal/domain"
)

func (u *EventCases) Create(ctx context.Context, userID, personID uuid.UUID, e *domain.LifeEvent) (*domain.LifeEvent, error) {
	currentYear := time.Now().Year()

	if _, err := u.people.GetByID(ctx, personID, userID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, wrap("Create", domain.ErrNotFound)
		}
		return nil, wrap("Create", err)
	}

	e.PersonID = personID
	if err := domain.ValidateLifeEvent(e, currentYear); err != nil {
		return nil, wrap("Create", err)
	}

	created, err := u.events.Create(ctx, e)
	if err != nil {
		return nil, wrap("Create", err)
	}

	u.logger.Info("event created",
		"user_id", userID, "person_id", personID, "event_id", created.ID)
	return created, nil
}

func (u *EventCases) Update(ctx context.Context, userID, eventID uuid.UUID, e *domain.LifeEvent) (*domain.LifeEvent, error) {
	currentYear := time.Now().Year()

	existing, err := u.events.GetByIDForUser(ctx, eventID, userID)
	if err != nil {
		return nil, wrap("Update", err)
	}

	e.ID = eventID
	e.PersonID = existing.PersonID

	if err := domain.ValidateLifeEvent(e, currentYear); err != nil {
		return nil, wrap("Update", err)
	}

	updated, err := u.events.Update(ctx, e)
	if err != nil {
		return nil, wrap("Update", err)
	}

	u.logger.Info("event updated",
		"user_id", userID, "person_id", existing.PersonID, "event_id", eventID)
	return updated, nil
}

func (u *EventCases) Delete(ctx context.Context, userID, eventID uuid.UUID) error {
	if err := u.events.DeleteForUser(ctx, eventID, userID); err != nil {
		return wrap("Delete", err)
	}

	u.logger.Info("event deleted", "user_id", userID, "event_id", eventID)
	return nil
}
