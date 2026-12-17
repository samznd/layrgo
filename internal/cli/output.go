package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/internal/scaffold"
)

func printSuccess(cfg scaffold.Config) {
	frontend := cfg.Frontend == "vite"
	shape := "API"
	if frontend {
		shape = "full stack: React + Vite and the API"
	}
	fmt.Println()
	fmt.Printf("✅ Project %q is ready (%s; net/http + %s)\n\n", cfg.ProjectName, shape, cfg.Database)
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", cfg.ProjectName)
	if !strings.EqualFold(cfg.Database, "sqlite") {
		fmt.Println("  make db        # start the database (docker compose)")
	}
	if frontend {
		fmt.Println("  make dev       # backend on :3000, frontend on http://localhost:5173")
	} else {
		fmt.Println("  make dev       # backend on :3000")
		fmt.Println("  curl http://localhost:3000/api/v1/health")
	}
	fmt.Println("  make check     # everything CI runs")
	fmt.Println()
	fmt.Println("The API contract is api/openapi.yaml. After changing it, run `make generate`.")
	fmt.Println()
	if cfg.SDD != nil {
		fmt.Println("Spec-driven development is on (layrgo.yaml):")
		fmt.Println("  Ask your coding agent for a feature. It writes a spec in specs/features/")
		fmt.Println("  and waits for your approval, then a plan, then builds and verifies it.")
		if cfg.SDD.Mode == "guided" {
			fmt.Println("  Guided mode: each approval comes as a plain-language summary.")
		}
		fmt.Println()
	}
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// exitError ends the program with code. Its message was already printed.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

// ExitCode reports the exit code a command asked for. ok is false for an
// ordinary error, which main prints itself.
func ExitCode(err error) (code int, ok bool) {
	var e exitError
	if errors.As(err, &e) {
		return e.code, true
	}
	return 0, false
}
