// Package notes is the sample business module. Copy its shape for new
// modules: contract/ for what other modules may use, then handler, service,
// repository and migrations.
package notes

import (
	"database/sql"
	"embed"
	"time"

	"sample/backend/internal/modules/notes/contract"
)

// Name identifies the module, e.g. in schema_migrations.
const Name = "notes"

// Migrations are the module's SQL migrations, applied at startup.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Module is the notes module, wired up.
type Module struct {
	Handler *Handler
	Service *Service
}

// New wires the module's layers together.
func New(db *sql.DB) *Module {
	svc := NewService(NewRepository(db), time.Now)
	return &Module{Handler: NewHandler(svc), Service: svc}
}

// Reader is the module's contract for other modules.
func (m *Module) Reader() contract.Reader { return m.Service }
