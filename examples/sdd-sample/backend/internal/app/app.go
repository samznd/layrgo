// Package app composes the modules into one API server. It is the only
// package, besides cmd/server, that knows every module.
package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"

	"sample/backend/internal/api"
	"sample/backend/internal/modules/notes"
	"sample/backend/internal/platform/db"
	"sample/backend/internal/platform/httpx"
)

// BaseURL is where the API is served; it matches `servers` in the contract.
const BaseURL = "/api/v1"

// server implements api.StrictServerInterface by embedding each module's
// handler. A new module's handler is embedded here; the compiler reports any
// operation in the contract that nobody implements.
type server struct {
	platformHandler
	*notes.Handler
}

var _ api.StrictServerInterface = (*server)(nil)

// Migrate applies every module's migrations.
func Migrate(ctx context.Context, conn *sql.DB) error {
	if err := db.Migrate(ctx, conn, notes.Name, notes.MigrationFiles()); err != nil {
		return fmt.Errorf("migrate %s: %w", notes.Name, err)
	}
	return nil
}

// Handler wires the modules and returns the HTTP handler for the whole API.
func Handler(conn *sql.DB, log *slog.Logger) http.Handler {
	notesModule := notes.New(conn)

	srv := &server{Handler: notesModule.Handler}

	strict := api.NewStrictHandlerWithOptions(srv,
		[]api.StrictMiddlewareFunc{httpx.Auth},
		api.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  httpx.RequestErrorHandler(log),
			ResponseErrorHandlerFunc: httpx.ResponseErrorHandler(log),
		})

	return api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseURL:          BaseURL,
		ErrorHandlerFunc: httpx.RequestErrorHandler(log),
	})
}

// platformHandler serves operations that belong to no business module.
type platformHandler struct{}

// GetHealth handles GET /health.
func (platformHandler) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: "ok"}, nil
}
