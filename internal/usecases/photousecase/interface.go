package photousecase

import (
	"context"
	"io"

	"github.com/google/uuid"
)

type PhotoUsecase interface {
	Upload(ctx context.Context, userID, personID uuid.UUID, r io.Reader) (string, error)
	Delete(ctx context.Context, userID, personID uuid.UUID) error
}
