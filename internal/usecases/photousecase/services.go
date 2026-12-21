package photousecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

func (u *PhotoCases) Upload(ctx context.Context, userID, personID uuid.UUID, r io.Reader) (string, error) {
	if _, err := u.people.GetByID(ctx, personID, userID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", wrap("Upload", domain.ErrNotFound)
		}
		return "", wrap("Upload", err)
	}

	head := make([]byte, maxMimeSniffBytes)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", wrap("Upload", domain.ErrInvalidData)
	}
	head = head[:n]

	mime := http.DetectContentType(head)
	switch mime {
	case "image/jpeg", "image/png", "image/webp":
		// ok
	default:
		u.logger.Warn("photo upload rejected: bad mime",
			"user_id", userID, "person_id", personID, "mime", mime)
		return "", wrap("Upload", fmt.Errorf("%w: unsupported image format", domain.ErrInvalidData))
	}

	full := io.MultiReader(bytes.NewReader(head), r)

	publicPath, err := u.store.SavePhoto(userID, personID, full)
	if err != nil {
		return "", wrap("Upload", err)
	}

	if err := u.people.UpdatePhotoPath(ctx, personID, userID, &publicPath); err != nil {
		_ = u.store.DeletePhoto(userID, personID)
		return "", wrap("Upload", err)
	}

	u.logger.Info("photo uploaded",
		"user_id", userID, "person_id", personID, "mime", mime, "path", publicPath)
	return publicPath, nil
}

func (u *PhotoCases) Delete(ctx context.Context, userID, personID uuid.UUID) error {
	if _, err := u.people.GetByID(ctx, personID, userID); err != nil {
		return wrap("Delete", err)
	}

	if err := u.store.DeletePhoto(userID, personID); err != nil {
		return wrap("Delete", err)
	}

	if err := u.people.UpdatePhotoPath(ctx, personID, userID, nil); err != nil {
		return wrap("Delete", err)
	}

	u.logger.Info("photo deleted", "user_id", userID, "person_id", personID)
	return nil
}
