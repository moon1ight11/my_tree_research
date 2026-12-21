package positionrepo

import (
	"context"
	"fmt"
	"my_tree_research/internal/domain"
	repoerrors "my_tree_research/internal/repository/repo_errors"

	"github.com/google/uuid"
)

func (r *PositionRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.PersonPosition, error) {
	const query = `
        SELECT pp.person_id, pp.x, pp.y
        FROM person_positions pp
        JOIN people p ON p.id = pp.person_id
        WHERE p.user_id = $1`

	rows, err := r.q.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("position.ListByUser: %w", repoerrors.Map(err))
	}
	defer rows.Close()

	var positions []domain.PersonPosition
	for rows.Next() {
		var pos domain.PersonPosition
		if err := rows.Scan(&pos.PersonID, &pos.X, &pos.Y); err != nil {
			return nil, fmt.Errorf("position.ListByUser: scan: %w", err)
		}
		positions = append(positions, pos)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("position.ListByUser: rows: %w", repoerrors.Map(err))
	}
	return positions, nil
}

func (r *PositionRepo) Upsert(ctx context.Context, userID uuid.UUID, pos domain.PersonPosition) error {
	const query = `
        INSERT INTO person_positions (person_id, x, y)
        SELECT $1, $2, $3
        FROM people
        WHERE id = $1 AND user_id = $4
        ON CONFLICT (person_id) DO UPDATE SET x = EXCLUDED.x, y = EXCLUDED.y`

	res, err := r.q.ExecContext(ctx, query, pos.PersonID, pos.X, pos.Y, userID)
	if err != nil {
		return fmt.Errorf("position.Upsert: %w", repoerrors.Map(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("position.Upsert: rows affected: %w", err)
	}
	if n == 0 {
		return repoerrors.ErrNotFound
	}
	return nil
}

func (r *PositionRepo) DeleteByUser(ctx context.Context, userID uuid.UUID) error {
	const query = `
        DELETE FROM person_positions pp
        USING people p
        WHERE pp.person_id = p.id AND p.user_id = $1`

	if _, err := r.q.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("position.DeleteByUser: %w", repoerrors.Map(err))
	}
	return nil
}
