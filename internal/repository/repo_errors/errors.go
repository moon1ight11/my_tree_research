package repoerrors

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	pgCodeUniqueViolation  = "23505"
	pgCodeFKViolation      = "23503"
	pgCodeCheckViolation   = "23514"
	pgCodeNotNullViolation = "23502"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrAlreadyExists  = errors.New("already exists")
	ErrFKViolation    = errors.New("foreign key violation")
	ErrCheckViolation = errors.New("check violation")
)

func Map(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgCodeUniqueViolation:
			return fmt.Errorf("%w: %s", ErrAlreadyExists, pgErr.ConstraintName)
		case pgCodeFKViolation:
			return fmt.Errorf("%w: %s", ErrFKViolation, pgErr.ConstraintName)
		case pgCodeCheckViolation, pgCodeNotNullViolation:
			return fmt.Errorf("%w: %s", ErrCheckViolation, pgErr.ConstraintName)
		}
	}
	return err
}
