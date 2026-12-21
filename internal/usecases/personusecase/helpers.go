package personusecase

import (
	"context"
	"errors"
	"fmt"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("personusecase.%s: %w", op, err)
}

func (u *PersonCases) validateParents(ctx context.Context, userID uuid.UUID, p *domain.Person, selfID uuid.UUID) error {
	if p.FatherID != nil && p.MotherID != nil && *p.FatherID == *p.MotherID {
		return fmt.Errorf("%w: father and mother must differ", domain.ErrInvalidData)
	}

	if p.FatherID != nil {
		if selfID != uuid.Nil && *p.FatherID == selfID {
			return fmt.Errorf("%w: person cannot be own father", domain.ErrInvalidData)
		}
		father, err := u.people.GetByID(ctx, *p.FatherID, userID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return fmt.Errorf("%w: father not found", domain.ErrInvalidData)
			}
			return err
		}
		if father.Gender == domain.GenderFemale {
			return fmt.Errorf("%w: father cannot be female", domain.ErrInvalidData)
		}
	}

	if p.MotherID != nil {
		if selfID != uuid.Nil && *p.MotherID == selfID {
			return fmt.Errorf("%w: person cannot be own mother", domain.ErrInvalidData)
		}
		mother, err := u.people.GetByID(ctx, *p.MotherID, userID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return fmt.Errorf("%w: mother not found", domain.ErrInvalidData)
			}
			return err
		}
		if mother.Gender == domain.GenderMale {
			return fmt.Errorf("%w: mother cannot be male", domain.ErrInvalidData)
		}
	}
	return nil
}

func (u *PersonCases) checkNoCycle(ctx context.Context, userID, personID, candidateParentID uuid.UUID) error {
	if personID == candidateParentID {
		return fmt.Errorf("%w: person cannot be own parent", domain.ErrCycle)
	}

	all, err := u.people.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	byID := make(map[uuid.UUID]domain.Person, len(all))
	for _, p := range all {
		byID[p.ID] = p
	}

	visited := map[uuid.UUID]bool{}
	queue := []uuid.UUID{candidateParentID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur] {
			continue
		}
		visited[cur] = true

		if cur == personID {
			return fmt.Errorf("%w: %s is an ancestor of %s", domain.ErrCycle, personID, candidateParentID)
		}

		p, ok := byID[cur]
		if !ok {
			continue
		}
		if p.FatherID != nil {
			queue = append(queue, *p.FatherID)
		}
		if p.MotherID != nil {
			queue = append(queue, *p.MotherID)
		}
	}
	return nil
}
