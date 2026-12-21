package logger

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"time"
)

func (h *handler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.level
}

func (h *handler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder

	b.WriteByte('[')
	b.WriteString(r.Time.UTC().Format(time.RFC3339))
	b.WriteString("] ")

	b.WriteByte('[')
	b.WriteString(levelString(r.Level))
	b.WriteString("] ")

	component := "-"
	for _, a := range h.attrs {
		if a.Key == "component" {
			component = a.Value.String()
			break
		}
	}
	b.WriteByte('[')
	b.WriteString(component)
	b.WriteString("] ")

	b.WriteString(r.Message)

	for _, a := range h.attrs {
		if a.Key == "component" {
			continue
		}
		writeAttr(&b, a)
	}
	r.Attrs(func(a slog.Attr) bool {
		writeAttr(&b, a)
		return true
	})

	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	nh := *h
	nh.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &nh
}

func (h *handler) WithGroup(name string) slog.Handler {
	nh := *h
	nh.groups = append(append([]string{}, h.groups...), name)
	return &nh
}
