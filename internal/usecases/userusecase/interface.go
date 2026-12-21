package userusecase

import (
	"context"
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

type UserUsecase interface {
	Register(ctx context.Context, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (*domain.User, error)
	Me(ctx context.Context, userID uuid.UUID) (*domain.User, error)
}
