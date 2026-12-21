package logger

import (
	"fmt"
	"io"
	"os"
)

func (r *rotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.size+int64(len(p)) > r.maxSize {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}

	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *rotatingFile) rotate() error {
	if err := r.file.Close(); err != nil {
		return fmt.Errorf("logger: close before rotate: %w", err)
	}

	oldPath := r.path + ".1"
	_ = os.Remove(oldPath)

	if err := os.Rename(r.path, oldPath); err != nil {
		return fmt.Errorf("logger: rename %s → %s: %w", r.path, oldPath, err)
	}

	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("logger: reopen %s: %w", r.path, err)
	}
	r.file = f
	r.size = 0
	return nil
}

func (r *rotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file != nil {
		return r.file.Close()
	}
	return nil
}

func buildWriter(output, filePath string) (io.Writer, io.Closer, error) {
	switch output {
	case "stdout":
		return os.Stdout, nil, nil
	case "file":
		rf, err := newRotatingFile(filePath, defaultMaxSizeBytes)
		if err != nil {
			return nil, nil, err
		}
		return rf, rf, nil
	case "both":
		rf, err := newRotatingFile(filePath, defaultMaxSizeBytes)
		if err != nil {
			return nil, nil, err
		}
		return io.MultiWriter(os.Stdout, rf), rf, nil
	default:
		return nil, nil, fmt.Errorf("logger: unknown output %q", output)
	}
}
