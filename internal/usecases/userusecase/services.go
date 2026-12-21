package userusecase

import (
	"context"
	"errors"
	"fmt"

	"my_tree_research/internal/domain"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func (u *UserCases) Register(ctx context.Context, email, password string) (*domain.User, error) {
	email = domain.NormalizeEmail(email)

	if err := domain.ValidateEmail(email); err != nil {
		return nil, wrap("Register", err)
	}
	if err := domain.ValidatePassword(password); err != nil {
		return nil, wrap("Register", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return nil, wrap("Register", err)
	}

	user, err := u.users.Create(ctx, email, string(hash))
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return nil, wrap("Register", fmt.Errorf("%w: email already taken", domain.ErrAlreadyExists))
		}
		return nil, wrap("Register", err)
	}

	u.logger.Info("user registered", "user_id", user.ID, "email", user.Email)
	return user, nil
}

func (u *UserCases) Login(ctx context.Context, email, password string) (*domain.User, error) {
	email = domain.NormalizeEmail(email)

	user, err := u.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			u.logger.Warn("login failed: user not found", "email", email)
			return nil, domain.ErrUnauthorized
		}
		return nil, wrap("Login", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		u.logger.Warn("login failed: bad password", "user_id", user.ID)
		return nil, domain.ErrUnauthorized
	}

	u.logger.Info("user logged in", "user_id", user.ID)
	return user, nil
}

func (u *UserCases) Me(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := u.users.GetByID(ctx, userID)
	if err != nil {
		return nil, wrap("Me", err)
	}
	return user, nil
}
