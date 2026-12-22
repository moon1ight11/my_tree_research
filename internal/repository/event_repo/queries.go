package eventrepo

import (
	"context"
	"fmt"
	"my_tree_research/internal/domain"
	repoerrors "my_tree_research/internal/repository/repo_errors"

	"github.com/google/uuid"
)

func (r *EventRepo) ListByPerson(ctx context.Context, personID uuid.UUID) ([]domain.LifeEvent, error) {
	query := `SELECT ` + columns + `
        FROM life_events
        WHERE person_id = $1
        ORDER BY year, order_number, id`

	rows, err := r.q.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("lifeevent.ListByPerson: %w", repoerrors.Map(err))
	}
	defer rows.Close()

	var events []domain.LifeEvent
	for rows.Next() {
		var e domain.LifeEvent
		if err := scanEvent(rows, &e); err != nil {
			return nil, fmt.Errorf("lifeevent.ListByPerson: scan: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lifeevent.ListByPerson: rows: %w", repoerrors.Map(err))
	}
	return events, nil
}

// ListByUser возвращает все события пользователя (по всем его людям).
func (r *EventRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.LifeEvent, error) {
	query := `
        SELECT e.id, e.person_id, e.year, e.description, e.order_number, e.created_at, e.updated_at
        FROM life_events e
        JOIN people p ON p.id = e.person_id
        WHERE p.user_id = $1
        ORDER BY e.year, e.order_number, e.id`

	rows, err := r.q.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("lifeevent.ListByUser: %w", repoerrors.Map(err))
	}
	defer rows.Close()

	var events []domain.LifeEvent
	for rows.Next() {
		var e domain.LifeEvent
		if err := scanEvent(rows, &e); err != nil {
			return nil, fmt.Errorf("lifeevent.ListByUser: scan: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lifeevent.ListByUser: rows: %w", repoerrors.Map(err))
	}
	return events, nil
}

// GetByIDForUser — проверка принадлежности через JOIN с people.
// ТЗ §5.1: "Для LifeEvent: JOIN people ... WHERE life_events.id = $1 AND people.user_id = $2".
func (r *EventRepo) GetByIDForUser(ctx context.Context, id, userID uuid.UUID) (*domain.LifeEvent, error) {
	query := `
        SELECT e.id, e.person_id, e.year, e.description, e.order_number, e.created_at, e.updated_at
        FROM life_events e
        JOIN people p ON p.id = e.person_id
        WHERE e.id = $1 AND p.user_id = $2`

	var e domain.LifeEvent
	if err := scanEvent(r.q.QueryRowContext(ctx, query, id, userID), &e); err != nil {
		return nil, fmt.Errorf("lifeevent.GetByIDForUser: %w", repoerrors.Map(err))
	}
	return &e, nil
}

func (r *EventRepo) Create(ctx context.Context, e *domain.LifeEvent) (*domain.LifeEvent, error) {
	const query = `
        INSERT INTO life_events (person_id, year, description, order_number)
        VALUES ($1, $2, $3, $4)
        RETURNING ` + columns

	out := &domain.LifeEvent{}
	err := scanEvent(r.q.QueryRowContext(ctx, query,
		e.PersonID, e.Year, e.Description, e.OrderNumber,
	), out)
	if err != nil {
		return nil, fmt.Errorf("lifeevent.Create: %w", repoerrors.Map(err))
	}
	return out, nil
}

func (r *EventRepo) Update(ctx context.Context, e *domain.LifeEvent) (*domain.LifeEvent, error) {
	const query = `
        UPDATE life_events SET
            year = $2, description = $3, order_number = $4
        WHERE id = $1
        RETURNING ` + columns

	out := &domain.LifeEvent{}
	err := scanEvent(r.q.QueryRowContext(ctx, query,
		e.ID, e.Year, e.Description, e.OrderNumber,
	), out)
	if err != nil {
		return nil, fmt.Errorf("lifeevent.Update: %w", repoerrors.Map(err))
	}
	return out, nil
}

// DeleteForUser — удаление с проверкой принадлежности через JOIN.
func (r *EventRepo) DeleteForUser(ctx context.Context, id, userID uuid.UUID) error {
	const query = `
        DELETE FROM life_events e
        USING people p
        WHERE e.id = $1 AND e.person_id = p.id AND p.user_id = $2`

	res, err := r.q.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("lifeevent.DeleteForUser: %w", repoerrors.Map(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("lifeevent.DeleteForUser: rows affected: %w", err)
	}
	if n == 0 {
		return repoerrors.ErrNotFound
	}
	return nil
}
