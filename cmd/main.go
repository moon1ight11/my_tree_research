package main

import (
	"context"
	"my_tree_research/internal/app"
	"my_tree_research/internal/delivery"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

// @title mytreeresearch API
// @version 1.0
// @description API для ведения личного генеалогического дерева.
// @host localhost:8080
// @BasePath /api/v1
// @schemes http https
// @securityDefinitions.apikey CookieAuth
// @in cookie
// @name access_token
func main() {
	_ = godotenv.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	a, err := app.NewApp(ctx)
	if err != nil {
		println("failed to init app:", err.Error())
		os.Exit(1)
	}
	defer func() {
		if err := a.Close(); err != nil {
			println("close error:", err.Error())
		}
	}()

	r := delivery.NewRouter(a)
	srv := delivery.NewServer(a, r)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			a.Logger.Error("shutdown error", "err", err)
		}
	case err := <-errCh:
		if err != nil {
			a.Logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}
}
