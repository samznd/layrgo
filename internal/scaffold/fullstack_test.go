package scaffold_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/scaffold"
)

func fullStackConfig(t *testing.T, frontend string, sdd *scaffold.SDD) scaffold.Config {
	t.Helper()
	return sddConfig(t, "Postgres", frontend, sdd)
}

func exists(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

// The full-stack shape: backend, contract, frontend, root files, SDD layer.
func TestFullStack_Files(t *testing.T) {
	t.Parallel()
	cfg := fullStackConfig(t, "vite", &scaffold.SDD{Mode: "standard", Agents: allAgents})
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	root := cfg.ProjectPath
	for _, rel := range []string{
		"layrgo.yaml", "AGENTS.md", "CLAUDE.md", "Makefile", "docker-compose.yml",
		".github/workflows/ci.yml", "api/openapi.yaml", "scripts/dev.sh", "scripts/e2e.sh",
		"backend/cmd/server/main.go", "backend/internal/app/router.go",
		"backend/internal/api/oapi-codegen.yaml", "backend/internal/archtest/archtest.go",
		"frontend/package.json", "frontend/pnpm-lock.yaml", "frontend/src/api/schema.gen.ts",
		"specs/constitution.md", "specs/architecture/overview.md",
		"specs/architecture/decisions/0001-contract-first.md", "specs/features/.gitkeep",
	} {
		if !exists(root, rel) {
			t.Errorf("missing %s", rel)
		}
	}
	// No stack file: an SDD project records its stack in layrgo.yaml. The
	// Go module is in backend/, not at the root.
	for _, rel := range []string{project.StackFile, "go.mod"} {
		if exists(root, rel) {
			t.Errorf("unexpected %s", rel)
		}
	}
	checkSkills(t, root, ".agents/skills",
		[]string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify", "layrgo-backend", "layrgo-frontend"})

	c, ok, err := project.LoadConfig(root)
	if err != nil || !ok || c.Frontend.Framework != "vite" || c.Backend.Architecture != "modular-monolith" || c.Backend.Framework != "stdlib" {
		t.Errorf("layrgo.yaml = %+v, %v, %v", c, ok, err)
	}
	if info, err := os.Stat(filepath.Join(root, "scripts", "dev.sh")); err != nil || info.Mode()&0o100 == 0 {
		t.Errorf("scripts/dev.sh isn't executable: %v", err)
	}
	if agents := readFile(t, root, "AGENTS.md"); !strings.Contains(agents, "layrgo-frontend") {
		t.Error("AGENTS.md doesn't name the frontend skill")
	}
}

// The API-only modular monolith is the same tree without the frontend.
func TestFullStack_APIOnly(t *testing.T) {
	t.Parallel()
	cfg := fullStackConfig(t, "none", &scaffold.SDD{Mode: "standard", Agents: allAgents})
	cfg.Database = "SQLite"
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	root := cfg.ProjectPath
	for _, rel := range []string{"frontend", "scripts/e2e.sh", "docker-compose.yml"} {
		if exists(root, rel) {
			t.Errorf("API-only SQLite project has %s", rel)
		}
	}
	checkSkills(t, root, ".agents/skills",
		[]string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify", "layrgo-backend"})
	for _, rel := range []string{"Makefile", ".github/workflows/ci.yml", "AGENTS.md", "specs/constitution.md", ".gitignore"} {
		content := readFile(t, root, rel)
		for _, banned := range []string{"pnpm", "frontend/", "layrgo-frontend", "Cypress"} {
			if strings.Contains(content, banned) {
				t.Errorf("API-only %s mentions %q", rel, banned)
			}
		}
	}
}

// Turning SDD off leaves no reference to specs or skills in the new shapes
// either.
func TestFullStack_SDDOffLeavesNoTraces(t *testing.T) {
	t.Parallel()
	cfg := fullStackConfig(t, "vite", nil)
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	if !exists(cfg.ProjectPath, project.StackFile) {
		t.Errorf("SDD off but no %s", project.StackFile)
	}
	err := filepath.WalkDir(cfg.ProjectPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(cfg.ProjectPath, path)
		for _, banned := range []string{"specs", ".agents", ".claude", project.ConfigFile} {
			if rel == banned || strings.HasPrefix(rel, banned+string(filepath.Separator)) {
				t.Errorf("SDD off but %s exists", rel)
			}
		}
		if d.IsDir() || rel == filepath.Join("frontend", "pnpm-lock.yaml") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, banned := range []string{"specs/", ".agents/skills", "layrgo.yaml", "spec-driven", "sdd-specify", "constitution", "SDD"} {
			if strings.Contains(string(b), banned) {
				t.Errorf("SDD off but %s mentions %q", rel, banned)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Each database renders its own driver, and no other framework or database
// is left in the project.
func TestFullStack_Databases(t *testing.T) {
	t.Parallel()
	for db, driver := range map[string]string{"postgres": "github.com/lib/pq", "sqlite": "modernc.org/sqlite"} {
		cfg := fullStackConfig(t, "vite", &scaffold.SDD{Mode: "guided", Agents: []string{"cursor"}})
		cfg.Database = db
		if err := scaffold.WriteFiles(cfg); err != nil {
			t.Errorf("%s: %v", db, err)
			continue
		}
		if !strings.Contains(readFile(t, cfg.ProjectPath, "backend/internal/platform/db/db.go"), driver) {
			t.Errorf("%s: db.go doesn't import %s", db, driver)
		}
		if exists(cfg.ProjectPath, ".claude") {
			t.Errorf("%s: .claude without the claude agent", db)
		}
		_ = filepath.WalkDir(cfg.ProjectPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.Contains(path, "pnpm-lock") {
				return err
			}
			b, _ := os.ReadFile(path)
			for _, retired := range []string{"mysql", "MySQL", "gin-gonic", "labstack/echo", "go-chi", "kataras/iris"} {
				if strings.Contains(string(b), retired) {
					t.Errorf("%s: %s mentions %q", db, path, retired)
				}
			}
			return nil
		})
	}
}
