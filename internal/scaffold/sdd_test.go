package scaffold_test

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/scaffold"
)

// TestMain turns off per-file progress output.
func TestMain(m *testing.M) {
	restore := scaffold.SetProgressOutput(io.Discard)
	code := m.Run()
	restore()
	os.Exit(code)
}

var allAgents = []string{"codex", "claude", "cursor"}

// wantSkills are the skills an API-only project gets.
var wantSkills = []string{"sdd-minimal", "sdd-standard", "layrgo-backend"}

func sddConfig(t *testing.T, db, frontend string, sdd *scaffold.SDD) scaffold.Config {
	t.Helper()
	return scaffold.Config{
		ProjectName: "shop",
		ProjectPath: filepath.Join(t.TempDir(), "shop"),
		Database:    db,
		Frontend:    frontend,
		SDD:         sdd,
	}
}

// Every database and frontend gets the full SDD layer when SDD is on.
func TestSDD_AllShapes(t *testing.T) {
	t.Parallel()
	for _, db := range []string{"Postgres", "SQLite"} {
		for _, frontend := range []string{"none", "vite"} {
			t.Run(db+"_"+frontend, func(t *testing.T) {
				t.Parallel()
				cfg := sddConfig(t, db, frontend, &scaffold.SDD{Mode: "standard", Agents: allAgents})
				cfg.LayrgoRef = "v9.9.9"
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
				want := project.NewStack("stdlib", db, "none")
				if !c.Tracked() || len(c.Checks) != 3 || c.Checks[0].Run != "make check-generated" {
					t.Errorf("layrgo.yaml: workflow %q, checks %+v; want tracked, with the make checks", c.SDD.Workflow, c.Checks)
				}
				if c.Name != "shop" || c.Stack() != want || !c.SDD.Enabled || c.SDD.Mode != "standard" ||
					c.Frontend.Framework != frontend || c.Repository != "monorepo" ||
					c.Backend.Architecture != "modular-monolith" || !slices.Equal(c.Agents, allAgents) {
					t.Errorf("layrgo.yaml = %+v", c)
				}

				if _, err := os.Stat(filepath.Join(root, project.StackFile)); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("an SDD project records its stack in layrgo.yaml, not %s", project.StackFile)
				}
				for _, rel := range []string{"specs/constitution.md", "specs/architecture/overview.md", "specs/features/.gitkeep"} {
					if !exists(root, rel) {
						t.Errorf("missing %s", rel)
					}
				}

				skills := slices.Clone(wantSkills)
				if frontend == "vite" {
					skills = append(skills, "layrgo-frontend")
				}
				checkSkills(t, root, ".agents/skills", skills)

				link := filepath.Join(root, ".claude", "skills")
				if target, err := os.Readlink(link); err != nil || target != filepath.Join("..", ".agents", "skills") {
					t.Errorf(".claude/skills: target %q, err %v; want a link to ../.agents/skills", target, err)
				}
				if _, err := os.Stat(filepath.Join(link, "sdd-minimal", "SKILL.md")); err != nil {
					t.Errorf(".claude/skills does not resolve to the skills: %v", err)
				}

				agents := readFile(t, root, "AGENTS.md")
				for _, want := range []string{"layrgo-backend", "**`sdd-minimal`**", "**`sdd-standard`**", "`layrgo spec status <id>`"} {
					if !strings.Contains(agents, want) {
						t.Errorf("AGENTS.md is missing %q", want)
					}
				}
				if ci := readFile(t, root, ".github/workflows/layrgo.yml"); !strings.Contains(ci, "layrgo@v9.9.9 spec check --base") {
					t.Errorf("layrgo.yml doesn't run spec check with the given version:\n%s", ci)
				}
				constitution := readFile(t, root, "specs/constitution.md")
				if !strings.Contains(constitution, "layrgo spec new") || strings.Contains(constitution, "light track") {
					t.Error("specs/constitution.md doesn't describe the tracked workflow")
				}
				for _, retired := range []string{"Guided mode", "sdd-specify", "plan-approved", "layrgo add feature", "layered", "Gin", "MySQL", "GORM"} {
					if strings.Contains(agents, retired) {
						t.Errorf("AGENTS.md mentions %q", retired)
					}
				}
			})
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
}

func TestSDD_AgentTargets(t *testing.T) {
	t.Parallel()

	cfg := sddConfig(t, "SQLite", "none", &scaffold.SDD{Mode: "standard", Agents: []string{"cursor", "codex"}})
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(cfg.ProjectPath, ".claude")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no Claude Code target, but .claude exists (err %v)", err)
	}
	checkSkills(t, cfg.ProjectPath, ".agents/skills", wantSkills)
	// CLAUDE.md is written whatever the targets.
	if !exists(cfg.ProjectPath, "CLAUDE.md") {
		t.Error("CLAUDE.md missing")
	}

	only := sddConfig(t, "SQLite", "none", &scaffold.SDD{Mode: "standard", Agents: []string{"claude"}})
	if err := scaffold.WriteFiles(only); err != nil {
		t.Fatal(err)
	}
	if !exists(only.ProjectPath, ".claude/skills/sdd-minimal/SKILL.md") {
		t.Error("Claude Code target, but .claude/skills doesn't reach the skills")
	}

	bad := sddConfig(t, "SQLite", "none", &scaffold.SDD{Mode: "standard", Agents: []string{"copilot"}})
	if err := scaffold.WriteFiles(bad); err == nil || !strings.Contains(err.Error(), `agent "copilot"`) {
		t.Errorf("unknown agent: err = %v", err)
	}
}

func TestSDD_GuidedMode(t *testing.T) {
	t.Parallel()
	cfg := sddConfig(t, "Postgres", "vite", &scaffold.SDD{Mode: "guided", Agents: allAgents})
	if err := scaffold.WriteFiles(cfg); err != nil {
		t.Fatal(err)
	}
	c, _, err := project.LoadConfig(cfg.ProjectPath)
	if err != nil || c.SDD.Mode != "guided" {
		t.Errorf("layrgo.yaml mode = %q, err %v; want guided", c.SDD.Mode, err)
	}
	agents := readFile(t, cfg.ProjectPath, "AGENTS.md")
	if !strings.Contains(agents, "plain-language") {
		t.Error("AGENTS.md lacks the guided-mode note")
	}
}

// Choices that don't ship, or no longer ship, fail before anything is
// written, with or without SDD.
func TestSDD_UnsupportedChoicesFailCleanly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		mutate       func(*scaffold.Config)
		want         string
		notAvailable bool
	}{
		{"mysql", func(c *scaffold.Config) { c.Database = "MySQL" }, "v1.9.0", false},
		{"mysql without SDD", func(c *scaffold.Config) { c.Database = "mysql"; c.SDD = nil }, "v1.9.0", false},
		{"no database", func(c *scaffold.Config) { c.Database = "" }, "database is required", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := sddConfig(t, "Postgres", "none", &scaffold.SDD{Mode: "standard", Agents: allAgents})
			tc.mutate(&cfg)
			err := scaffold.WriteFiles(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) || errors.Is(err, project.ErrNotAvailable) != tc.notAvailable {
				t.Fatalf("err = %v, want one naming %s (not available: %v)", err, tc.want, tc.notAvailable)
			}
			if _, err := os.Stat(cfg.ProjectPath); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s was created for a choice that doesn't ship", cfg.ProjectPath)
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

// Only a monorepo has the decision record about its layout.
func TestSDD_LayoutDecision(t *testing.T) {
	const record = "specs/architecture/decisions/0002-repository-layout.md"
	sdd := &scaffold.SDD{Mode: "standard", Agents: []string{"claude"}}

	one := sddConfig(t, "sqlite", "vite", sdd)
	one.Dashboard = true
	if err := scaffold.WriteFiles(one); err != nil {
		t.Fatal(err)
	}
	if exists(one.ProjectPath, record) {
		t.Error("a project with one app has a decision about a monorepo")
	}
	if y := readFile(t, one.ProjectPath, "layrgo.yaml"); !strings.Contains(y, "  kind: dashboard") {
		t.Errorf("layrgo.yaml doesn't say it's a dashboard:\n%s", y)
	}

	several := sddConfig(t, "sqlite", "", sdd)
	several.Apps = []project.App{
		{Name: "web", Kind: project.KindWebsite, Framework: "nextjs"},
		{Name: "admin", Kind: project.KindDashboard, Framework: "vite"},
	}
	if err := scaffold.WriteFiles(several); err != nil {
		t.Fatal(err)
	}
	text := readFile(t, several.ProjectPath, record)
	for _, want := range []string{
		"has 2 apps:\n\n- `apps/web`: a website, with Next.js and Tailwind CSS.\n- `apps/admin`: a dashboard, with React + Vite and shadcn/ui.\n\nThey",
		"Ruled out:", "Look at this again",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the decision doesn't have %q:\n%s", want, text)
		}
	}
}
