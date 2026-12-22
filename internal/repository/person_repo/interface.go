package personrepo

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type PersonRepository interface {
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Person, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*domain.Person, error)
	Create(ctx context.Context, p *domain.Person) (*domain.Person, error)
	Update(ctx context.Context, p *domain.Person) (*domain.Person, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	HasChildren(ctx context.Context, id uuid.UUID) (bool, error)
	ExistsInUser(ctx context.Context, id, userID uuid.UUID) (bool, error)
	UpdatePhotoPath(ctx context.Context, id, userID uuid.UUID, photoPath *string) error
	CountByUser(ctx context.Context, userID uuid.UUID) (int, error)
}
