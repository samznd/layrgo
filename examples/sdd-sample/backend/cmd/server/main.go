// Command server runs the backend API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sample/backend/internal/app"
	"sample/backend/internal/platform/config"
	"sample/backend/internal/platform/db"
	"sample/backend/internal/platform/httpx"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	conn, err := db.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := app.Migrate(ctx, conn); err != nil {
		return err
	}

	srv := httpx.NewServer(cfg.Addr, httpx.LogRequests(log, app.Handler(conn, log)))

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "api", app.BaseURL)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
