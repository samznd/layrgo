package fullstack

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const commandTimeout = 5 * time.Minute

// Pinned versions. The framework and driver pins match the layered generator.
var (
	frameworkModules = map[string]string{
		"stdlib": "",
		"gin":    "github.com/gin-gonic/gin@v1.10.1",
		"echo":   "github.com/labstack/echo/v4@v4.13.3",
		"chi":    "github.com/go-chi/chi/v5@v5.2.1",
		"iris":   "github.com/kataras/iris/v12@v12.2.11",
	}
	driverModules = map[string]string{
		"postgres": "github.com/lib/pq@v1.10.9",
		"mysql":    "github.com/go-sql-driver/mysql@v1.8.1",
		"sqlite":   "modernc.org/sqlite@v1.38.2",
	}
	baseModules = []string{
		"github.com/oapi-codegen/runtime@v1.2.0",
		"github.com/getkin/kin-openapi@v0.133.0",
	}
)

// Modules returns the Go modules the backend needs, pinned.
func Modules(o Options) []string {
	mods := append([]string{}, baseModules...)
	if m := frameworkModules[o.Framework]; m != "" {
		mods = append(mods, m)
	}
	return append(mods, driverModules[o.Database])
}

// Install sets up the backend module, generates the server code from the
// contract and, when pnpm is on PATH, installs the frontend packages. It
// returns a note for the user when a step was skipped.
func Install(root string, o Options, out io.Writer) (note string, err error) {
	backend := filepath.Join(root, "backend")
	steps := [][]string{
		{"go", "mod", "init", o.Name + "/backend"},
		append([]string{"go", "get"}, Modules(o)...),
		{"go", "generate", "./internal/api/"},
		{"go", "mod", "tidy"},
	}
	for _, s := range steps {
		if err := run(backend, out, s...); err != nil {
			return "", err
		}
	}

	if !o.Frontend {
		return "", nil
	}
	if _, err := exec.LookPath("pnpm"); err != nil {
		return "pnpm was not found, so the frontend packages are not installed yet. Install pnpm 8 (https://pnpm.io/installation), then run `make install`.", nil
	}
	if err := run(filepath.Join(root, "frontend"), out, "pnpm", "install", "--frozen-lockfile"); err != nil {
		return "", err
	}
	return "", nil
}

func run(dir string, out io.Writer, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", strings.Join(args, " "), err)
	}
	return nil
}
