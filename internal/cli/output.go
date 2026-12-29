package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/v2/internal/scaffold"
)

func printSuccess(cfg scaffold.Config) {
	var addresses []string
	shape := "API"
	kind := "website"
	if cfg.Dashboard {
		kind = "dashboard"
	}
	switch {
	case len(cfg.Apps) > 0:
		addresses = devAddresses(cfg.Apps)
		shape = fmt.Sprintf("monorepo: %d apps and the API", len(cfg.Apps))
	case strings.EqualFold(cfg.Frontend, "vite"):
		addresses = []string{"frontend on http://localhost:5173"}
		shape = "full stack: a React + Vite " + kind + " and the API"
	case strings.EqualFold(cfg.Frontend, "nextjs"):
		addresses = []string{"frontend on http://localhost:3001"}
		shape = "full stack: a Next.js " + kind + " and the API"
	}
	fmt.Println()
	fmt.Printf("✅ Project %q is ready (%s; net/http + %s)\n\n", cfg.ProjectName, shape, cfg.Database)
	if len(cfg.Apps) > 0 {
		fmt.Println(layoutSummary(cfg.Apps))
	}
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", cfg.ProjectName)
	if !strings.EqualFold(cfg.Database, "sqlite") {
		fmt.Println("  make db        # start the database (docker compose)")
	}
	if len(addresses) > 0 {
		fmt.Println("  make dev       # backend on :3000, " + strings.Join(addresses, ", "))
	} else {
		fmt.Println("  make dev       # backend on :3000")
		fmt.Println("  curl http://localhost:3000/api/v1/health")
	}
	fmt.Println("  make check     # everything CI runs")
	fmt.Println()
	fmt.Println("The API contract is api/openapi.yaml. After changing it, run `make generate`.")
	fmt.Println()
	if cfg.SDD != nil {
		fmt.Println("Spec-driven development is on (layrgo.yaml). It needs a Git repository:")
		fmt.Printf("  cd %s && git init && layrgo spec hook && git add -A && git commit -m \"Project made by layrgo init\"\n", cfg.ProjectName)
		fmt.Println()
		fmt.Println("Then make a change: commit it and run `layrgo done`, which runs the checks in")
		fmt.Println("layrgo.yaml and records the work. Or ask your coding agent for one: it uses the")
		fmt.Println("same commands, and waits for your approval of anything larger or risky.")
		fmt.Println("A feature built step by step: https://samznd.github.io/layrgo/developers/build-a-feature")
		if cfg.SDD.Mode == "guided" {
			fmt.Println("Guided mode: each approval comes as a plain-language summary.")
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
