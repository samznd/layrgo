package scaffold_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/scaffold"
)

var allAgents = []string{"codex", "claude", "cursor"}

var wantSkills = []string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify", "layrgo-api"}

func sddConfig(t *testing.T, fw, db, orm string, sdd *scaffold.SDD) scaffold.Config {
	t.Helper()
	return scaffold.Config{
		ProjectName: "sddapp",
		ProjectPath: filepath.Join(t.TempDir(), "sddapp"),
		Framework:   fw,
		Database:    db,
		ORM:         orm,
		SDD:         sdd,
	}
}

// Every stack gets the full SDD layer when SDD is on.
func TestSDD_AllStacks(t *testing.T) {
	t.Parallel()
	for _, fw := range []string{"Fiber", "Gin", "Echo", "Chi", "Iris", "stdlib"} {
		for _, db := range []string{"Postgres", "MySQL", "SQLite"} {
			for _, orm := range []string{"none", "GORM", "XORM", "Ent"} {
				t.Run(fw+"_"+db+"_"+orm, func(t *testing.T) {
					t.Parallel()
					cfg := sddConfig(t, fw, db, orm, &scaffold.SDD{Mode: "standard", Agents: allAgents})
					if err := scaffold.WriteFiles(cfg); err != nil {
						t.Fatalf("WriteFiles: %v", err)
					}
					root := cfg.ProjectPath

					c, ok, err := project.LoadConfig(root)
					if err != nil || !ok {
						t.Fatalf("layrgo.yaml: ok %v, err %v", ok, err)
					}
					if err := c.Validate(); err != nil {
						t.Errorf("layrgo.yaml does not validate: %v", err)
					}
					want := project.NewStack(fw, db, orm)
					if c.Name != "sddapp" || c.Stack() != want || !c.SDD.Enabled || c.SDD.Mode != "standard" ||
						c.Frontend.Framework != "none" || c.Repository != "monorepo" || c.Backend.Architecture != "layered" ||
						!slices.Equal(c.Agents, allAgents) {
						t.Errorf("layrgo.yaml = %+v", c)
					}

					if _, err := os.Stat(filepath.Join(root, project.StackFile)); !errors.Is(err, fs.ErrNotExist) {
						t.Errorf("an SDD project records its stack in layrgo.yaml, not %s", project.StackFile)
					}
					for _, rel := range []string{"specs/constitution.md", "specs/architecture/overview.md", "specs/features/.gitkeep"} {
						if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
							t.Errorf("missing %s", rel)
						}
					}
					overview := readFile(t, root, "specs/architecture/overview.md")
					if !strings.Contains(overview, "`sddapp`") || strings.Contains(overview, "{{") || strings.Contains(overview, "see below") {
						t.Errorf("overview.md is not rendered for this project:\n%s", overview)
					}

					checkSkills(t, root, ".agents/skills", wantSkills)

					link := filepath.Join(root, ".claude", "skills")
					if target, err := os.Readlink(link); err != nil || target != filepath.Join("..", ".agents", "skills") {
						t.Errorf(".claude/skills: target %q, err %v; want a link to ../.agents/skills", target, err)
					}
					if _, err := os.Stat(filepath.Join(link, "sdd", "SKILL.md")); err != nil {
						t.Errorf(".claude/skills does not resolve to the skills: %v", err)
					}

					agents := readFile(t, root, "AGENTS.md")
					for _, want := range []string{"## How work happens here", "`layrgo.yaml`", "`specs/constitution.md`", "**`sdd`**", "**`layrgo-api`**", "**Gate rule.**"} {
						if !strings.Contains(agents, want) {
							t.Errorf("AGENTS.md is missing %q", want)
						}
					}
					if strings.Contains(agents, "Guided mode") {
						t.Error("AGENTS.md has the guided-mode note in standard mode")
					}
				})
			}
		}
	}
}

// checkSkills asserts each expected skill is installed with valid frontmatter.
func checkSkills(t *testing.T, root, dir string, wantSkills []string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var got []string
	for _, e := range entries {
		if e.IsDir() {
			got = append(got, e.Name())
		}
	}
	slices.Sort(got)
	want := slices.Clone(wantSkills)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s holds %v, want %v", dir, got, want)
	}
	for _, name := range wantSkills {
		skill := readFile(t, root, filepath.Join(dir, name, "SKILL.md"))
		head, _, ok := strings.Cut(strings.TrimPrefix(skill, "---\n"), "\n---\n")
		if !strings.HasPrefix(skill, "---\n") || !ok {
			t.Errorf("%s/%s/SKILL.md has no frontmatter", dir, name)
			continue
		}
		if !strings.Contains(head, "name: "+name+"\n") || !strings.Contains(head, "description: ") {
			t.Errorf("%s/%s/SKILL.md frontmatter lacks name %q or a description:\n%s", dir, name, name, head)
		}
	}
	// The shared plain-language guide is linked by relative path from four
	// skills, so it must be installed next to them.
	if _, err := os.Stat(filepath.Join(root, dir, "sdd", "references", "plain-language.md")); err != nil {
		t.Errorf("plain-language.md missing: %v", err)
	}
}

// Turning SDD off leaves no reference to specs or skills anywhere.
func TestSDD_OffLeavesNoTraces(t *testing.T) {
	t.Parallel()
	cfg := sddConfig(t, "Gin", "Postgres", "GORM", nil)
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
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
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, banned := range []string{"specs/", ".agents/skills", "layrgo.yaml", "spec-driven", "sdd-specify"} {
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

func TestSDD_AgentTargets(t *testing.T) {
	t.Parallel()

	cfg := sddConfig(t, "Chi", "SQLite", "none", &scaffold.SDD{Mode: "standard", Agents: []string{"cursor", "codex"}})
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(cfg.ProjectPath, ".claude")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no Claude Code target, but .claude exists (err %v)", err)
	}
	checkSkills(t, cfg.ProjectPath, ".agents/skills", wantSkills)
	// CLAUDE.md is written whatever the targets, as before SDD.
	if _, err := os.Stat(filepath.Join(cfg.ProjectPath, "CLAUDE.md")); err != nil {
		t.Errorf("CLAUDE.md missing: %v", err)
	}

	only := sddConfig(t, "Chi", "SQLite", "none", &scaffold.SDD{Mode: "standard", Agents: []string{"claude"}})
	if err := scaffold.WriteFiles(only); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(only.ProjectPath, ".claude", "skills", "sdd", "SKILL.md")); err != nil {
		t.Errorf("Claude Code target, but .claude/skills doesn't reach the skills: %v", err)
	}

	bad := sddConfig(t, "Chi", "SQLite", "none", &scaffold.SDD{Mode: "standard", Agents: []string{"copilot"}})
	if err := scaffold.WriteFiles(bad); err == nil || !strings.Contains(err.Error(), `agent "copilot"`) {
		t.Errorf("unknown agent: err = %v", err)
	}
}

func TestSDD_GuidedMode(t *testing.T) {
	t.Parallel()
	cfg := sddConfig(t, "Echo", "MySQL", "XORM", &scaffold.SDD{Mode: "guided", Agents: allAgents})
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	c, _, err := project.LoadConfig(cfg.ProjectPath)
	if err != nil || c.SDD.Mode != "guided" {
		t.Errorf("layrgo.yaml mode = %q, err %v; want guided", c.SDD.Mode, err)
	}
	agents := readFile(t, cfg.ProjectPath, "AGENTS.md")
	if !strings.Contains(agents, "**Guided mode.**") || !strings.Contains(agents, "plain-language.md") {
		t.Error("AGENTS.md lacks the guided-mode note")
	}
}

// Shapes that don't ship fail before anything is written, with or without
// SDD.
func TestSDD_UnshippedShapesFailCleanly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		mutate       func(*scaffold.Config)
		want         string
		notAvailable bool
	}{
		{"nextjs", func(c *scaffold.Config) { c.Frontend = "nextjs" }, "planned", true},
		{"separate repos", func(c *scaffold.Config) { c.Repository = "separate" }, "deferred", true},
		{"microservices", func(c *scaffold.Config) { c.Architecture = "microservices" }, "deferred", true},
		{"microservices without SDD", func(c *scaffold.Config) { c.Architecture = "microservices"; c.SDD = nil }, "deferred", true},
		{"vite with layered", func(c *scaffold.Config) { c.Frontend = "vite" }, `needs architecture "modular-monolith"`, false},
		{"modular monolith with fiber", func(c *scaffold.Config) { c.Architecture = "modular-monolith"; c.Framework = "Fiber" }, "Fiber v2", true},
		{"modular monolith with an ORM", func(c *scaffold.Config) { c.Architecture = "modular-monolith"; c.ORM = "gorm" }, `orm "gorm"`, true},
		{"full stack with an ORM, no SDD", func(c *scaffold.Config) {
			c.Frontend = "vite"
			c.Architecture = "modular-monolith"
			c.ORM = "ent"
			c.SDD = nil
		}, `orm "ent"`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := sddConfig(t, "Gin", "Postgres", "none", &scaffold.SDD{Mode: "standard", Agents: allAgents})
			tc.mutate(&cfg)
			err := scaffold.WriteFiles(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) || errors.Is(err, project.ErrNotAvailable) != tc.notAvailable {
				t.Fatalf("err = %v, want one naming %s (not available: %v)", err, tc.want, tc.notAvailable)
			}
			if _, err := os.Stat(cfg.ProjectPath); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s was created for a shape that doesn't ship", cfg.ProjectPath)
			}
		})
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

// An SDD project installs, builds, vets and passes its own tests, as a
// project without SDD does. Skipped in short mode: it downloads modules.
func TestSDD_ProjectBuildsAndTests(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dir := t.TempDir()
	cfg := scaffold.Config{
		ProjectName: "sddapp",
		ProjectPath: filepath.Join(dir, "sddapp"),
		Framework:   "Gin",
		Database:    "SQLite",
		ORM:         "none",
		SDD:         &scaffold.SDD{Mode: "guided", Agents: allAgents},
	}
	if err := scaffold.Scaffold(cfg); err != nil {
		t.Fatalf("Scaffold() error = %v", err)
	}
	for _, args := range [][]string{{"vet", "./..."}, {"build", "./..."}, {"test", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = cfg.ProjectPath
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
}
