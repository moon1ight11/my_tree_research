package imagestore

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"

	_ "image/gif"
	_ "image/png"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
)

func (s *Store) PhotoPath(userID, personID uuid.UUID) string {
	return fmt.Sprintf("/uploads/photos/%s/%s.jpg", userID, personID)
}

func (s *Store) PhotoFSDir(userID uuid.UUID) string {
	return filepath.Join(s.cfg.BaseDir, "photos", userID.String())
}

func (s *Store) PhotoFSPath(userID, personID uuid.UUID) string {
	return filepath.Join(s.PhotoFSDir(userID), personID.String()+".jpg")
}

func (s *Store) SavePhoto(userID, personID uuid.UUID, r io.Reader) (string, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return "", fmt.Errorf("imagestore.SavePhoto: decode: %w", err)
	}

	if s.cfg.MaxDimension > 0 {
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		if w > s.cfg.MaxDimension || h > s.cfg.MaxDimension {
			img = imaging.Fit(img, s.cfg.MaxDimension, s.cfg.MaxDimension, imaging.Lanczos)
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return "", fmt.Errorf("imagestore.SavePhoto: encode: %w", err)
	}

	dir := s.PhotoFSDir(userID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("imagestore.SavePhoto: mkdir: %w", err)
	}

	dst := s.PhotoFSPath(userID, personID)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return "", fmt.Errorf("imagestore.SavePhoto: write tmp: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("imagestore.SavePhoto: rename: %w", err)
	}

	return s.PhotoPath(userID, personID), nil
}

func (s *Store) DeletePhoto(userID, personID uuid.UUID) error {
	dst := s.PhotoFSPath(userID, personID)
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("imagestore.DeletePhoto: %w", err)
	}
	return nil
}
