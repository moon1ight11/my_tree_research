package personusecase

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type PersonUsecase interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Person, error)
	Get(ctx context.Context, userID, personID uuid.UUID) (*domain.PersonWithEvents, error)
	Create(ctx context.Context, userID uuid.UUID, p *domain.Person) (*domain.Person, error)
	Update(ctx context.Context, userID uuid.UUID, p *domain.Person) (*domain.Person, error)
	Delete(ctx context.Context, userID, personID uuid.UUID) error
}
