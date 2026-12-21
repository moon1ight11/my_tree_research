package personrepo

import (
	"context"
	"fmt"
	"my_tree_research/internal/domain"
	repoerrors "my_tree_research/internal/repository/repo_errors"

	"github.com/google/uuid"
)

func (r *PersonRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Person, error) {
	query := `SELECT ` + columns + ` FROM people WHERE user_id = $1 ORDER BY id`

	rows, err := r.q.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("person.ListByUser: %w", repoerrors.Map(err))
	}
	defer rows.Close()

	var people []domain.Person
	for rows.Next() {
		var p domain.Person
		if err := scanPerson(rows, &p); err != nil {
			return nil, fmt.Errorf("person.ListByUser: scan: %w", err)
		}
		people = append(people, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("person.ListByUser: rows: %w", repoerrors.Map(err))
	}
	return people, nil
}

func (r *PersonRepo) GetByID(ctx context.Context, id, userID uuid.UUID) (*domain.Person, error) {
	query := `SELECT ` + columns + ` FROM people WHERE id = $1 AND user_id = $2`

	var p domain.Person
	if err := scanPerson(r.q.QueryRowContext(ctx, query, id, userID), &p); err != nil {
		return nil, fmt.Errorf("person.GetByID: %w", repoerrors.Map(err))
	}
	return &p, nil
}

func (r *PersonRepo) Create(ctx context.Context, p *domain.Person) (*domain.Person, error) {
	const query = `
        INSERT INTO people (
            user_id, first_name, last_name, middle_name, maiden_name,
            gender, birth_year, birth_place, death_year, death_cause,
            death_place, burial_place, occupation, spouse_info, is_alive,
            search_info, father_id, mother_id
        )
        VALUES (
            $1, $2, $3, $4, $5,
            $6, $7, $8, $9, $10,
            $11, $12, $13, $14, $15,
            $16, $17, $18
        )
        RETURNING ` + columns

	out := &domain.Person{}
	err := scanPerson(r.q.QueryRowContext(ctx, query,
		p.UserID, p.FirstName, p.LastName, p.MiddleName, p.MaidenName,
		p.Gender, p.BirthYear, p.BirthPlace, p.DeathYear, p.DeathCause,
		p.DeathPlace, p.BurialPlace, p.Occupation, p.SpouseInfo, p.IsAlive,
		p.SearchInfo, p.FatherID, p.MotherID,
	), out)
	if err != nil {
		return nil, fmt.Errorf("person.Create: %w", repoerrors.Map(err))
	}
	return out, nil
}

func (r *PersonRepo) Update(ctx context.Context, p *domain.Person) (*domain.Person, error) {
	const query = `
        UPDATE people SET
            first_name = $3, last_name = $4, middle_name = $5, maiden_name = $6,
            gender = $7, birth_year = $8, birth_place = $9, death_year = $10,
            death_cause = $11, death_place = $12, burial_place = $13,
            occupation = $14, spouse_info = $15, is_alive = $16,
            search_info = $17, father_id = $18, mother_id = $19
        WHERE id = $1 AND user_id = $2
        RETURNING ` + columns

	out := &domain.Person{}
	err := scanPerson(r.q.QueryRowContext(ctx, query,
		p.ID, p.UserID,
		p.FirstName, p.LastName, p.MiddleName, p.MaidenName,
		p.Gender, p.BirthYear, p.BirthPlace, p.DeathYear,
		p.DeathCause, p.DeathPlace, p.BurialPlace,
		p.Occupation, p.SpouseInfo, p.IsAlive,
		p.SearchInfo, p.FatherID, p.MotherID,
	), out)
	if err != nil {
		return nil, fmt.Errorf("person.Update: %w", repoerrors.Map(err))
	}
	return out, nil
}

func (r *PersonRepo) Delete(ctx context.Context, id, userID uuid.UUID) error {
	const query = `DELETE FROM people WHERE id = $1 AND user_id = $2`

	res, err := r.q.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("person.Delete: %w", repoerrors.Map(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("person.Delete: rows affected: %w", err)
	}
	if n == 0 {
		return repoerrors.ErrNotFound
	}
	return nil
}

func (r *PersonRepo) HasChildren(ctx context.Context, id uuid.UUID) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM people WHERE father_id = $1 OR mother_id = $1)`

	var exists bool
	if err := r.q.QueryRowContext(ctx, query, id).Scan(&exists); err != nil {
		return false, fmt.Errorf("person.HasChildren: %w", repoerrors.Map(err))
	}
	return exists, nil
}

func (r *PersonRepo) ExistsInUser(ctx context.Context, id, userID uuid.UUID) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM people WHERE id = $1 AND user_id = $2)`

	var exists bool
	if err := r.q.QueryRowContext(ctx, query, id, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("person.ExistsInUser: %w", repoerrors.Map(err))
	}
	return exists, nil
}

func (r *PersonRepo) UpdatePhotoPath(ctx context.Context, id, userID uuid.UUID, photoPath *string) error {
	const query = `UPDATE people SET photo_path = $3 WHERE id = $1 AND user_id = $2`

	res, err := r.q.ExecContext(ctx, query, id, userID, photoPath)
	if err != nil {
		return fmt.Errorf("person.UpdatePhotoPath: %w", repoerrors.Map(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("person.UpdatePhotoPath: rows affected: %w", err)
	}
	if n == 0 {
		return repoerrors.ErrNotFound
	}
	return nil
}

func (r *PersonRepo) CountByUser(ctx context.Context, userID uuid.UUID) (int, error) {
	const query = `SELECT COUNT(*) FROM people WHERE user_id = $1`

	var n int
	if err := r.q.QueryRowContext(ctx, query, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("person.CountByUser: %w", repoerrors.Map(err))
	}
	return n, nil
}
