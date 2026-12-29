package fullstack

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const commandTimeout = 5 * time.Minute

// Pinned versions. net/http needs no module.
var (
	driverModules = map[string]string{
		"postgres": "github.com/lib/pq@v1.10.9",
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
	return append(mods, driverModules[o.Database])
}

// Install sets up the backend module, generates the server code from the
// contract and, when a recent enough pnpm is on PATH, installs the frontend
// packages. It returns a note for the user when a step was skipped.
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

	if !o.HasFrontend() {
		return "", nil
	}
	if note := pnpmNote(); note != "" {
		return note, nil
	}
	if err := run(filepath.Join(root, "frontend"), out, "pnpm", "install", "--frozen-lockfile"); err != nil {
		return "", err
	}
	return "", nil
}

// minPnpm is the oldest pnpm that can install the frontend: it switches to the
// version package.json pins, which older ones can't do.
const minPnpm = 11

// pnpmNote says what to do when there's no pnpm that can install the
// frontend, and is empty when there is one.
func pnpmNote() string {
	const then = "so the frontend packages are not installed yet. Install pnpm 12 (https://pnpm.io/installation), then run `make install`."
	if _, err := exec.LookPath("pnpm"); err != nil {
		return "pnpm was not found, " + then
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	// Asked outside the project: inside it, pnpm answers with the pinned version.
	cmd := exec.CommandContext(ctx, "pnpm", "--version")
	cmd.Dir = os.TempDir()
	out, err := cmd.Output()
	version := strings.TrimSpace(string(out))
	major, _, _ := strings.Cut(version, ".")
	n, convErr := strconv.Atoi(major)
	switch {
	case err != nil || convErr != nil:
		return "`pnpm --version` didn't give a version, " + then
	case n < minPnpm:
		return fmt.Sprintf("pnpm %s is too old for this project, %s", version, then)
	}
	return ""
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
