package delivery

import (
	"context"
	"errors"
	"fmt"
	"my_tree_research/internal/app"
	"my_tree_research/pkg/logger"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	http   *http.Server
	logger logger.Logger
}

// New создаёт сервер с готовым роутером.
func NewServer(a *app.App, r *gin.Engine) *Server {
	return &Server{
		http: &http.Server{
			Addr:              fmt.Sprintf(":%d", a.Config.Server.Port),
			Handler:           r,
			ReadHeaderTimeout: 10 * time.Second,
		},
		logger: a.Logger,
	}
}

// Run запускает сервер. Блокирует до Shutdown или ошибки.
func (s *Server) Run() error {
	s.logger.Info("http server starting", "addr", s.http.Addr)
	err := s.http.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server.Run: %w", err)
	}
	return nil
}

// Shutdown мягко останавливает сервер.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("http server shutting down")
	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("server.Shutdown: %w", err)
	}
	return nil
}
