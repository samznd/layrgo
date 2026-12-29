package scaffold_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/scaffold"
)

// The integration tests generate real projects, install their dependencies
// and run their own checks. They're skipped in short mode.
//
//   LAYRGO_IT_DATABASES   comma-separated databases to cover (default: sqlite).
//                         postgres also needs TEST_DATABASE_URL, which
//                         the generated tests wipe and use.
//   LAYRGO_IT_FRONTEND=1  also run the full-stack check, Cypress included; it
//                         needs pnpm. Without it, the check runs only when pnpm
//                         is on PATH.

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

func scaffoldIT(t *testing.T, db, frontend string) string {
	t.Helper()
	return scaffoldConfigIT(t, scaffold.Config{Database: db, Frontend: frontend})
}

func scaffoldConfigIT(t *testing.T, cfg scaffold.Config) string {
	t.Helper()
	cfg.ProjectName = "shop"
	cfg.ProjectPath = filepath.Join(t.TempDir(), "shop")
	cfg.SDD = &scaffold.SDD{Mode: "standard", Agents: allAgents}
	if err := scaffold.Scaffold(cfg); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
	return cfg.ProjectPath
}

// Every database: the API-only project generates, and its own checks pass:
// generated code up to date, lint, tests (with the database tests running
// against TEST_DATABASE_URL for postgres).
func TestFullStackIntegration_Backends(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	for _, db := range itDatabases() {
		if db != "sqlite" && os.Getenv("TEST_DATABASE_URL") == "" {
			t.Logf("skipping %s: TEST_DATABASE_URL is not set", db)
			continue
		}
		t.Run(db, func(t *testing.T) {
			root := scaffoldIT(t, db, "none")
			run(t, root, "make", "check-generated", "lint")
			out := run(t, filepath.Join(root, "backend"), "go", "test", "-race", "-p", "1", "-count=1", "-v", "./...")
			if strings.Contains(out, "--- SKIP") {
				t.Errorf("tests were skipped:\n%s", out)
			}
		})
	}
}

// Changing the contract without `make generate` fails check-generated, and a
// module importing another module's internals fails the boundary test.
func TestFullStackIntegration_ChecksCatchMistakes(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	root := scaffoldIT(t, "sqlite", "none")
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

	t.Run("layout", func(t *testing.T) {
		for dir, src := range map[string]string{
			"pkg":          "package util\n",
			"src":          "package util\n",
			"worker":       "package main\n\nfunc main() {}\n",
			"internal/job": "package main\n\nfunc main() {}\n",
		} {
			full := filepath.Join(backend, filepath.FromSlash(dir))
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(full, "x.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := tryRun(backend, "go", "test", "-count=1", "./internal/archtest/")
			_ = os.RemoveAll(full)
			if err == nil || !strings.Contains(out, dir) {
				t.Errorf("archtest passed with %s/: %v\n%s", dir, err, out)
			}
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
	// Each frontend gets its own project, so a failure names the frontend.
	for _, frontend := range []string{"vite", "nextjs"} {
		t.Run(frontend, func(t *testing.T) {
			root := scaffoldIT(t, "sqlite", frontend)
			run(t, root, "make", "check")
		})
	}
	for _, frontend := range []string{"vite", "nextjs"} {
		t.Run(frontend+" dashboard", func(t *testing.T) {
			root := scaffoldConfigIT(t, scaffold.Config{Database: "sqlite", Frontend: frontend, Dashboard: true})
			run(t, root, "make", "check")
		})
	}
}
