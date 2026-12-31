package scaffold_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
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

// Two monorepos, which between them have every kind of app with every
// framework: each passes its own checks, Cypress included, has the lockfile
// pnpm would write, and has lint rules that keep its apps apart.
func TestFullStackIntegration_Monorepo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	if os.Getenv("LAYRGO_IT_FRONTEND") != "1" {
		if _, err := exec.LookPath("pnpm"); err != nil {
			t.Skip("pnpm not found; set LAYRGO_IT_FRONTEND=1 to require it")
		}
	}
	for name, apps := range map[string][]project.App{
		"next website, vite dashboard": {
			{Name: "web", Kind: project.KindWebsite, Framework: "nextjs"},
			{Name: "admin", Kind: project.KindDashboard, Framework: "vite"},
		},
		"vite website, next dashboard": {
			{Name: "site", Kind: project.KindWebsite, Framework: "vite"},
			{Name: "back-office", Kind: project.KindDashboard, Framework: "nextjs"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			// A cache of its own, so results from another run don't count.
			t.Setenv("NX_CACHE_DIRECTORY", t.TempDir())
			root := scaffoldConfigIT(t, scaffold.Config{Database: "sqlite", Apps: apps})
			run(t, root, "make", "check")

			lockfile := filepath.Join(root, "pnpm-lock.yaml")
			before, err := os.ReadFile(lockfile)
			if err != nil {
				t.Fatal(err)
			}
			run(t, root, "pnpm", "install", "--lockfile-only", "--no-frozen-lockfile")
			after, err := os.ReadFile(lockfile)
			if err != nil {
				t.Fatal(err)
			}
			if string(before) != string(after) {
				t.Error("pnpm install changes the lockfile the project was made with")
			}

			website, dashboard := apps[0].Name, apps[1].Name
			// Both projects have the same nx.json, so one is enough.
			if apps[0].Framework == "nextjs" {
				checkNxCache(t, root, apps)
			}

			lib := func(app string) string { return "apps/" + app + "/src/lib/broken.ts" }
			for _, broken := range []struct{ rule, file, code string }{
				{"an app imports another", lib(website), `export { api } from "../../../` + dashboard + `/src/lib/api-client";`},
				{"an app imports another", lib(dashboard), `export { api } from "../../../` + website + `/src/lib/api-client";`},
				{"a package imports an app", "packages/api-client/src/broken.ts", `export { api } from "../../../apps/` + website + `/src/lib/api-client";`},
				{"shared code imports a feature", lib(website), `export { NotesList } from "@/features/notes/components/notes-list";`},
				{"shared code imports a feature", lib(dashboard), `export { NotesList } from "@/features/notes/components/notes-list";`},
			} {
				file := filepath.Join(root, filepath.FromSlash(broken.file))
				if err := os.WriteFile(file, []byte(broken.code+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				out, err := tryRun(root, "pnpm", "exec", "eslint", broken.file)
				if err == nil || !strings.Contains(out, "boundaries/dependencies") {
					t.Errorf("%s (%s): lint allows it: %v\n%s", broken.rule, broken.file, err, out)
				}
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
			}

			// A colour in the theme reaches every app's build, and only the
			// dashboard's has shadcn/ui's components.
			theme := filepath.Join(root, "packages", "ui", "src", "theme.css")
			css, err := os.ReadFile(theme)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(theme, append(css, "\n:root {\n  --primary: #12ab56;\n}\n"...), 0o644); err != nil {
				t.Fatal(err)
			}
			run(t, root, "pnpm", "-r", "run", "build")
			for _, app := range apps {
				built := filepath.Join(root, "apps", app.Name, "dist")
				if app.Framework == "nextjs" {
					built = filepath.Join(root, "apps", app.Name, ".next", "static")
				}
				if !builtFilesContain(t, built, "#12ab56") {
					t.Errorf("%s doesn't have the theme's new colour", app.Name)
				}
				if got, want := builtFilesContain(t, built, "data-slot"), app.Kind == project.KindDashboard; got != want {
					t.Errorf("%s has shadcn/ui components: %t, want %t", app.Name, got, want)
				}
			}

			// A contract change that the apps' code doesn't match.
			contract := filepath.Join(root, "packages", "api-client", "src", "schema.gen.ts")
			types, err := os.ReadFile(contract)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(contract, []byte(strings.ReplaceAll(string(types), "createdAt:", "madeAt:")), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, app := range apps {
				if out, err := tryRun(root, "pnpm", "--filter", "@repo/"+app.Name, "run", "typecheck"); err == nil {
					t.Errorf("%s still type checks after a contract change:\n%s", app.Name, out)
				}
			}
		})
	}
}

func builtFilesContain(t *testing.T, dir, text string) bool {
	t.Helper()
	found, files := false, 0
	err := filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		files++
		b, err := os.ReadFile(p)
		found = found || strings.Contains(string(b), text)
		return err
	})
	if err != nil || files == 0 {
		t.Fatalf("no build in %s: %v", dir, err)
	}
	return found
}

// checkNxCache checks what Nx reruns after each kind of change, and that it
// takes the rest from its cache.
func checkNxCache(t *testing.T, root string, apps []project.App) {
	t.Helper()
	const api, ui = "@repo/api-client", "@repo/ui"
	first, second := "@repo/"+apps[0].Name, "@repo/"+apps[1].Name
	// One task at a time, as the Makefile runs them: "next build" rewrites
	// .next/types, which a type check running beside it would read half-written.
	runMany := []string{"pnpm", "exec", "nx", "run-many", "--parallel=1", "-t"}
	// ran returns the tasks that weren't in the cache. It reads the record Nx
	// keeps of its last run, as what Nx prints depends on where it runs.
	ran := func(targets ...string) []string {
		t.Helper()
		run(t, root, append(slices.Clone(runMany), targets...)...)
		b, err := os.ReadFile(filepath.Join(os.Getenv("NX_CACHE_DIRECTORY"), "run.json"))
		if err != nil {
			t.Fatal(err)
		}
		var last struct {
			Tasks []struct{ TaskID, CacheStatus string }
		}
		if err := json.Unmarshal(b, &last); err != nil {
			t.Fatal(err)
		}
		if len(last.Tasks) == 0 {
			t.Fatalf("Nx's record of its run has no tasks:\n%s", b)
		}
		var tasks []string
		for _, task := range last.Tasks {
			switch task.CacheStatus {
			case "cache-miss":
				tasks = append(tasks, task.TaskID)
			case "local-cache-hit", "local-cache-kept-existing":
			default:
				t.Fatalf("Nx's record has cache status %q for %q", task.CacheStatus, task.TaskID)
			}
		}
		return tasks
	}
	all := []string{"typecheck", "test", "build"}
	run(t, root, append(slices.Clone(runMany), all...)...)
	if got := ran(all...); len(got) > 0 {
		t.Errorf("nothing changed, and Nx ran %q", got)
	}

	app := "apps/" + apps[0].Name
	for _, c := range []struct {
		what, file, add string
		targets, want   []string
	}{
		{"one app", app + "/src/lib/api-client.ts", "// changed\n", all, []string{first + ":build", first + ":test", first + ":typecheck"}},
		{"the contract", "packages/api-client/src/schema.gen.ts", "// changed\n", []string{"typecheck"}, []string{first + ":typecheck", second + ":typecheck", api + ":typecheck"}},
		{"the theme", "packages/ui/src/theme.css", "/* changed */\n", []string{"build"}, []string{first + ":build", second + ":build"}},
		{"a shared setting", "tsconfig.base.json", "\n", []string{"typecheck"}, []string{first + ":typecheck", second + ":typecheck", api + ":typecheck", ui + ":typecheck"}},
	} {
		file := filepath.Join(root, filepath.FromSlash(c.file))
		before, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, append(slices.Clone(before), c.add...), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := ran(c.targets...); !sameItems(got, c.want) {
			t.Errorf("after changing %s, Nx ran %q, want %q", c.what, got, c.want)
		}
		if err := os.WriteFile(file, before, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// A package that only the lockfile names: chai, which Vitest brings.
	lockfile := filepath.Join(root, "pnpm-lock.yaml")
	before, err := os.ReadFile(lockfile)
	if err != nil {
		t.Fatal(err)
	}
	chai := regexp.MustCompile(`(?m)(^  chai@.*\n.*integrity: sha512-)..`)
	if !chai.Match(before) {
		t.Fatal("the lockfile has no chai")
	}
	if err := os.WriteFile(lockfile, chai.ReplaceAll(before, []byte("${1}ZZ")), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := ran("test"), []string{first + ":test", second + ":test"}; !sameItems(got, want) {
		t.Errorf("after changing the lockfile, Nx ran %q, want %q", got, want)
	}
	if err := os.WriteFile(lockfile, before, 0o644); err != nil {
		t.Fatal(err)
	}

	// The address a Next.js build sends /api to.
	t.Setenv("BACKEND_URL", "http://localhost:4000")
	if got, want := ran("build"), []string{first + ":build", second + ":build"}; !sameItems(got, want) {
		t.Errorf("after changing BACKEND_URL, Nx ran %q, want %q", got, want)
	}
}

func sameItems(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
