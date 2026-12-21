package logger

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandler_Format(t *testing.T) {
	var buf bytes.Buffer
	h := newHandler(&buf, slog.LevelInfo)
	l := slog.New(h)

	l.Info("hello", "key", "value", "num", 42)
	line := buf.String()

	assert.Contains(t, line, "[INFO]")
	assert.Contains(t, line, "hello")
	assert.Contains(t, line, "key=value")
	assert.Contains(t, line, "num=42")
	assert.True(t, strings.HasPrefix(line, "["))
}

func TestHandler_Component(t *testing.T) {
	var buf bytes.Buffer
	h := newHandler(&buf, slog.LevelInfo)
	l := slog.New(h).With("component", "people")

	l.Info("created", "id", "abc")
	line := buf.String()

	assert.Contains(t, line, "[people]")
	assert.NotContains(t, line, "component=people")
}
