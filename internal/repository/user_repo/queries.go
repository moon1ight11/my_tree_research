package userrepo

import (
	"context"
	"fmt"
	"my_tree_research/internal/domain"
	repoerrors "my_tree_research/internal/repository/repo_errors"

	"github.com/google/uuid"
)

func (r *UserRepo) Create(ctx context.Context, email, passwordHash string) (*domain.User, error) {
	const query = `
        INSERT INTO users (email, password_hash)
        VALUES ($1, $2)
        RETURNING id, email, password_hash, root_person_id, created_at`

	var u domain.User
	err := r.q.QueryRowContext(ctx, query, email, passwordHash).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.RootPersonID, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("user.Create: %w", repoerrors.Map(err))
	}
	return &u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
        SELECT id, email, password_hash, root_person_id, created_at
        FROM users
        WHERE email = $1`

	var u domain.User
	err := r.q.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.RootPersonID, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("user.GetByEmail: %w", repoerrors.Map(err))
	}
	return &u, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const query = `
        SELECT id, email, password_hash, root_person_id, created_at
        FROM users
        WHERE id = $1`

	var u domain.User
	err := r.q.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.RootPersonID, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("user.GetByID: %w", repoerrors.Map(err))
	}
	return &u, nil
}

// SetRootPersonIfNull ставит root_person_id, только если он ещё NULL.
// Идемпотентно: повторный вызов с другим personID не перезапишет.
// Возвращает nil и при «уже установлен», и при успехе — usecase не должен различать.
func (r *UserRepo) SetRootPersonIfNull(ctx context.Context, userID, personID uuid.UUID) error {
	const query = `
        UPDATE users
        SET root_person_id = $1
        WHERE id = $2 AND root_person_id IS NULL`

	if _, err := r.q.ExecContext(ctx, query, personID, userID); err != nil {
		return fmt.Errorf("user.SetRootPersonIfNull: %w", repoerrors.Map(err))
	}
	return nil
}

func (r *UserRepo) UpdatePasswordHash(ctx context.Context, userID uuid.UUID, hash string) error {
	const query = `UPDATE users SET password_hash = $1 WHERE id = $2`

	res, err := r.q.ExecContext(ctx, query, hash, userID)
	if err != nil {
		return fmt.Errorf("user.UpdatePasswordHash: %w", repoerrors.Map(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("user.UpdatePasswordHash: rows affected: %w", err)
	}
	if n == 0 {
		return repoerrors.ErrNotFound
	}
	return nil
}
