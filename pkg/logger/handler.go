package logger

import (
	"io"
	"log/slog"
	"sync"
)

type handler struct {
	mu     *sync.Mutex
	w      io.Writer
	level  slog.Level
	attrs  []slog.Attr
	groups []string
}

func newHandler(w io.Writer, level slog.Level) *handler {
	return &handler{
		mu:    &sync.Mutex{},
		w:     w,
		level: level,
	}
}
