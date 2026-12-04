package scaffold_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samznd/layrgo/internal/scaffold"
)

// The integration tests generate real projects, install their dependencies
// and run their own checks. They're skipped in short mode.
//
//   LAYRGO_IT_DATABASES   comma-separated databases to cover (default: sqlite).
//                         postgres and mysql also need TEST_DATABASE_URL, which
//                         the generated tests wipe and use.
//   LAYRGO_IT_FRONTEND=1  also run the full-stack check, Cypress included; it
//                         needs pnpm. Without it, the check runs only when pnpm
//                         is on PATH.

var itFrameworks = []string{"stdlib", "chi", "gin", "echo", "iris"}

func itDatabases() []string {
	v := os.Getenv("LAYRGO_IT_DATABASES")
	if v == "" {
		return []string{"sqlite"}
	}
	return strings.Split(v, ",")
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := tryRun(dir, args...)
	if err != nil {
		t.Fatalf("%s (in %s): %v\n%s", strings.Join(args, " "), dir, err, out)
	}
	return out
}

func tryRun(dir string, args ...string) (string, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func scaffoldIT(t *testing.T, fw, db, frontend string) string {
	t.Helper()
	cfg := scaffold.Config{
		ProjectName:  "shop",
		ProjectPath:  filepath.Join(t.TempDir(), "shop"),
		Framework:    fw,
		Database:     db,
		ORM:          "none",
		Frontend:     frontend,
		Architecture: "modular-monolith",
		SDD:          &scaffold.SDD{Mode: "standard", Agents: allAgents},
	}
	if err := scaffold.Scaffold(cfg); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
	return cfg.ProjectPath
}

// Every framework and database: the API-only modular monolith generates,
// and its own checks pass: generated code up to date, lint, tests (with the
// database tests running against TEST_DATABASE_URL for postgres and mysql).
func TestFullStackIntegration_Backends(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	for _, db := range itDatabases() {
		if db != "sqlite" && os.Getenv("TEST_DATABASE_URL") == "" {
			t.Logf("skipping %s: TEST_DATABASE_URL is not set", db)
			continue
		}
		for _, fw := range itFrameworks {
			t.Run(fw+"/"+db, func(t *testing.T) {
				root := scaffoldIT(t, fw, db, "none")
				run(t, root, "make", "check-generated", "lint")
				out := run(t, filepath.Join(root, "backend"), "go", "test", "-race", "-p", "1", "-count=1", "-v", "./...")
				if strings.Contains(out, "--- SKIP") {
					t.Errorf("tests were skipped:\n%s", out)
				}
			})
		}
	}
}

// Changing the contract without `make generate` fails check-generated, and a
// module importing another module's internals fails the boundary test.
func TestFullStackIntegration_ChecksCatchMistakes(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	root := scaffoldIT(t, "chi", "sqlite", "none")
	backend := filepath.Join(root, "backend")

	t.Run("contract drift", func(t *testing.T) {
		contract := filepath.Join(root, "api", "openapi.yaml")
		orig, err := os.ReadFile(contract)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = os.WriteFile(contract, orig, 0o644)
			_, _ = tryRun(root, "make", "generate")
		})
		// A new optional field on the Note schema changes the generated model.
		changed := strings.Replace(string(orig), "    Note:\n", "    Note:\n      description: A note.\n", 1)
		if changed == string(orig) {
			t.Fatal("couldn't find the Note schema in api/openapi.yaml")
		}
		if err := os.WriteFile(contract, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := tryRun(root, "make", "check-generated")
		if err == nil || !strings.Contains(out, "Generated code was stale") {
			t.Fatalf("check-generated passed after a contract change: %v\n%s", err, out)
		}
	})

	t.Run("module boundary", func(t *testing.T) {
		dir := filepath.Join(backend, "internal", "modules", "billing")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		src := "package billing\n\nimport \"shop/backend/internal/modules/notes\"\n\nvar _ = notes.NewHandler\n"
		if err := os.WriteFile(filepath.Join(dir, "billing.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		out, err := tryRun(backend, "go", "test", "-count=1", "./internal/archtest/")
		if err == nil || !strings.Contains(out, "billing") {
			t.Fatalf("archtest passed with a cross-module import: %v\n%s", err, out)
		}
	})
}

// The full-stack project passes everything its CI runs, and its e2e test.
func TestFullStackIntegration_Frontend(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	if _, err := exec.LookPath("pnpm"); err != nil {
		if os.Getenv("LAYRGO_IT_FRONTEND") != "" {
			t.Fatal("LAYRGO_IT_FRONTEND is set but pnpm isn't on PATH")
		}
		t.Skip("pnpm isn't on PATH")
	}
	root := scaffoldIT(t, "gin", "sqlite", "vite")
	run(t, root, "make", "check")
}
