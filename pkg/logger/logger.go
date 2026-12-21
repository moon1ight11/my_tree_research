package logger

import (
	"io"
	"log/slog"
	"my_tree_research/internal/config"
)

type slogLogger struct {
	l     *slog.Logger
	close io.Closer
}

func New(cfg config.Config) (Logger, error) {
	level, err := parseLevel(cfg.Logger.Level)
	if err != nil {
		return nil, err
	}

	level, err = parseLevel(cfg.Logger.Level)
	w, closer, err := buildWriter(cfg.Logger.Output, cfg.Logger.FilePath)
	if err != nil {
		return nil, err
	}

	h := newHandler(w, level)
	l := slog.New(h)

	return &slogLogger{l: l, close: closer}, nil
}
