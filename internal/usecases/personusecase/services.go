package personusecase

import (
	"context"
	"time"

	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

func (u *PersonCases) List(ctx context.Context, userID uuid.UUID) ([]domain.Person, error) {
	people, err := u.people.ListByUser(ctx, userID)
	if err != nil {
		return nil, wrap("List", err)
	}
	return people, nil
}

func (u *PersonCases) Get(ctx context.Context, userID, personID uuid.UUID) (*domain.PersonWithEvents, error) {
	p, err := u.people.GetByID(ctx, personID, userID)
	if err != nil {
		return nil, wrap("Get", err)
	}

	events, err := u.events.ListByPerson(ctx, personID)
	if err != nil {
		return nil, wrap("Get", err)
	}

	return &domain.PersonWithEvents{Person: *p, LifeEvents: events}, nil
}

func (u *PersonCases) Create(ctx context.Context, userID uuid.UUID, p *domain.Person) (*domain.Person, error) {
	currentYear := time.Now().Year()

	p.UserID = userID
	if err := domain.ValidatePerson(p, currentYear); err != nil {
		return nil, wrap("Create", err)
	}

	if err := u.validateParents(ctx, userID, p, uuid.Nil); err != nil {
		return nil, wrap("Create", err)
	}

	created, err := u.people.Create(ctx, p)
	if err != nil {
		return nil, wrap("Create", err)
	}

	if err := u.users.SetRootPersonIfNull(ctx, userID, created.ID); err != nil {
		u.logger.Error("failed to set root person", "user_id", userID, "person_id", created.ID, "err", err)
	}

	u.logger.Info("person created", "user_id", userID, "person_id", created.ID)
	return created, nil
}

func (u *PersonCases) Update(ctx context.Context, userID uuid.UUID, p *domain.Person) (*domain.Person, error) {
	currentYear := time.Now().Year()

	p.UserID = userID
	if err := domain.ValidatePerson(p, currentYear); err != nil {
		return nil, wrap("Update", err)
	}

	_, err := u.people.GetByID(ctx, p.ID, userID)
	if err != nil {
		return nil, wrap("Update", err)
	}

	if err := u.validateParents(ctx, userID, p, p.ID); err != nil {
		return nil, wrap("Update", err)
	}

	if p.FatherID != nil {
		if err := u.checkNoCycle(ctx, userID, p.ID, *p.FatherID); err != nil {
			return nil, wrap("Update", err)
		}
	}
	if p.MotherID != nil {
		if err := u.checkNoCycle(ctx, userID, p.ID, *p.MotherID); err != nil {
			return nil, wrap("Update", err)
		}
	}

	updated, err := u.people.Update(ctx, p)
	if err != nil {
		return nil, wrap("Update", err)
	}

	u.logger.Info("person updated", "user_id", userID, "person_id", updated.ID)
	return updated, nil
}

func (u *PersonCases) Delete(ctx context.Context, userID, personID uuid.UUID) error {
	existing, err := u.people.GetByID(ctx, personID, userID) // сохраняем existing
	if err != nil {
		return wrap("Delete", err)
	}

	user, err := u.users.GetByID(ctx, userID)
	if err != nil {
		return wrap("Delete", err)
	}
	if user.RootPersonID != nil && *user.RootPersonID == personID {
		return wrap("Delete", domain.ErrIsRoot)
	}

	hasChildren, err := u.people.HasChildren(ctx, personID)
	if err != nil {
		return wrap("Delete", err)
	}
	if hasChildren {
		u.logger.Warn("attempt to delete person with children", "user_id", userID, "person_id", personID)
		return wrap("Delete", domain.ErrHasChildren)
	}

	if existing.PhotoPath != nil {
		if err := u.imagestore.DeletePhoto(userID, personID); err != nil {
			u.logger.Warn("failed to delete photo file", "user_id", userID, "person_id", personID, "err", err)
		}
	}

	if err := u.people.Delete(ctx, personID, userID); err != nil {
		return wrap("Delete", err)
	}

	u.logger.Info("person deleted", "user_id", userID, "person_id", personID)
	return nil
}
