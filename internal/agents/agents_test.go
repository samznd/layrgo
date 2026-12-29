package agents_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/agents"
	"github.com/samznd/layrgo/v2/internal/fullstack"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/scaffold"
)

func TestMain(m *testing.M) {
	restore := scaffold.SetProgressOutput(io.Discard)
	code := m.Run()
	restore()
	os.Exit(code)
}

// newProject writes a current Layrgo project without SDD, plus the go.mod
// "init" would leave, without installing anything.
func newProject(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "shop")
	if err := scaffold.WriteFiles(scaffold.Config{ProjectName: "shop", ProjectPath: root, Database: "Postgres"}); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "backend", "go.mod"), "module shop/backend\n\ngo 1.23\n")
	return root
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func fileResult(res *agents.Result, path string) agents.File {
	for _, f := range res.Files {
		if f.Path == path {
			return f
		}
	}
	return agents.File{}
}

func TestUpdate_UpToDateProjectIsUnchanged(t *testing.T) {
	t.Parallel()
	root := newProject(t)

	res, err := agents.Update(agents.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if res.Changed() {
		t.Errorf("a fresh project should need no changes: %+v", res.Files)
	}
	if len(res.Files) != 4 {
		t.Errorf("got %d files, want 4", len(res.Files))
	}
}

func TestUpdate_BacksUpAnEditedFile(t *testing.T) {
	t.Parallel()
	root := newProject(t)
	agentsPath := filepath.Join(root, "AGENTS.md")
	current := read(t, agentsPath)

	old := "# AGENTS.md\n\nOld instructions, plus a note the team added by hand.\n"
	write(t, agentsPath, old)

	res, err := agents.Update(agents.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	got := fileResult(res, "AGENTS.md")
	if got.Status != agents.Updated || got.Backup != "AGENTS.md.bak" {
		t.Fatalf("AGENTS.md result = %+v", got)
	}
	if read(t, agentsPath) != current {
		t.Error("AGENTS.md was not rewritten")
	}
	if read(t, agentsPath+".bak") != old {
		t.Error("the backup does not hold the old content")
	}
	if fileResult(res, "CLAUDE.md").Status != agents.Unchanged {
		t.Error("CLAUDE.md was touched")
	}

	// A second edit gets a second backup; the first is kept.
	write(t, agentsPath, "edited again\n")
	res, err = agents.Update(agents.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if b := fileResult(res, "AGENTS.md").Backup; b != "AGENTS.md.bak.2" {
		t.Errorf("second backup = %q, want AGENTS.md.bak.2", b)
	}
	if read(t, agentsPath+".bak") != old {
		t.Error("the first backup was overwritten")
	}
}

func TestUpdate_CreatesMissingFiles(t *testing.T) {
	t.Parallel()
	root := newProject(t)
	if err := os.RemoveAll(filepath.Join(root, ".github")); err != nil {
		t.Fatal(err)
	}

	res, err := agents.Update(agents.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if got := fileResult(res, ".github/copilot-instructions.md"); got.Status != agents.Created || got.Backup != "" {
		t.Errorf("copilot file result = %+v", got)
	}
	if !strings.Contains(read(t, filepath.Join(root, ".github", "copilot-instructions.md")), "AGENTS.md") {
		t.Error("copilot file not written")
	}
}

func TestUpdate_DryRunWritesNothing(t *testing.T) {
	t.Parallel()
	root := newProject(t)
	agentsPath := filepath.Join(root, "AGENTS.md")
	write(t, agentsPath, "old\n")

	res, err := agents.Update(agents.Options{Root: root, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	got := fileResult(res, "AGENTS.md")
	if got.Status != agents.Updated || !strings.Contains(got.Diff, "-old") || !strings.Contains(got.Diff, "+# AGENTS.md") {
		t.Errorf("dry-run result = %+v", got)
	}
	if read(t, agentsPath) != "old\n" {
		t.Error("dry run changed AGENTS.md")
	}
	if _, err := os.Stat(agentsPath + ".bak"); !os.IsNotExist(err) {
		t.Error("dry run wrote a backup")
	}
}

func TestUpdate_NotAProject(t *testing.T) {
	t.Parallel()

	if _, err := agents.Update(agents.Options{Root: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "no Layrgo project") {
		t.Fatalf("err = %v, want a not-a-project error", err)
	}
}

// A layered project (go.mod at the root) is refused with the release that
// still updates it, and nothing is written.
func TestUpdate_RefusesLayeredProjects(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "go.mod"), "module shop\n\ngo 1.23\n")
	write(t, filepath.Join(root, project.StackFile), project.NewStack("gin", "postgres", "none").Marshal())

	_, err := agents.Update(agents.Options{Root: root})
	if !errors.Is(err, project.ErrRetired) || !strings.Contains(err.Error(), "layered") {
		t.Fatalf("err = %v, want ErrRetired naming the layered layout", err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Error("a refused run wrote AGENTS.md")
	}
}

// In a project made with SDD, update agents reads layrgo.yaml and keeps the
// SDD section, so a fresh project comes back unchanged, and it never writes
// .layrgo.json next to layrgo.yaml.
func TestUpdateKeepsSDDSection(t *testing.T) {
	for _, mode := range []string{"standard", "guided"} {
		t.Run(mode, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "shop")
			if err := scaffold.WriteFiles(scaffold.Config{
				ProjectName: "shop", ProjectPath: root, Database: "Postgres",
				SDD: &scaffold.SDD{Mode: mode, Agents: []string{"codex", "claude", "cursor"}},
			}); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(root, "backend", "go.mod"), "module shop/backend\n\ngo 1.23\n")

			res, err := agents.Update(agents.Options{Root: root})
			if err != nil {
				t.Fatal(err)
			}
			if res.Changed() {
				t.Errorf("a fresh SDD project should be up to date: %+v", res.Files)
			}
			if _, err := os.Stat(filepath.Join(root, project.StackFile)); err == nil {
				t.Errorf("%s exists in an SDD project", project.StackFile)
			}
			if !strings.Contains(read(t, filepath.Join(root, "AGENTS.md")), "layrgo-backend") {
				t.Error("AGENTS.md lost its SDD section")
			}
		})
	}
}

// A full-stack project keeps go.mod in backend/; update agents finds it there
// and renders the full-stack AGENTS.md.
func TestUpdate_FullStack(t *testing.T) {
	root := t.TempDir()
	o := fullstack.Options{Name: "shop", Framework: "stdlib", Database: "postgres", Frontend: fullstack.FrontendVite}
	if err := fullstack.Write(root, o, nil); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "backend", "go.mod"), "module shop/backend\n\ngo 1.23\n")
	write(t, filepath.Join(root, project.StackFile), project.NewStack("stdlib", "postgres", "none").Marshal())
	write(t, filepath.Join(root, "AGENTS.md"), "old\n")

	res, err := agents.Update(agents.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	b := read(t, filepath.Join(root, "AGENTS.md"))
	if !strings.Contains(b, "**shop** is a full-stack app") || !strings.Contains(b, "net/http, PostgreSQL") {
		t.Errorf("AGENTS.md:\n%s", b)
	}
	if got := fileResult(res, "AGENTS.md"); got.Status != agents.Updated || got.Backup == "" {
		t.Errorf("AGENTS.md not updated with a backup: %+v", got)
	}
}

// A frontend made before the current layout keeps its shared code in
// src/shared, so its agent files go on naming that.
func TestUpdate_DescribesTheLayoutTheProjectHas(t *testing.T) {
	o := fullstack.Options{Name: "shop", Framework: "stdlib", Database: "postgres", Frontend: fullstack.FrontendVite}
	for _, old := range []bool{false, true} {
		o.SharedFolder = old
		files, err := fullstack.AgentFiles(o)
		if err != nil {
			t.Fatal(err)
		}
		want, not := "@/lib/api-client", "@/shared/api"
		if old {
			want, not = not, want
		}
		for _, f := range files {
			if strings.Contains(f.Content, not) {
				t.Errorf("old layout %v: %s names %s", old, f.Rel, not)
			}
			if f.Rel == "AGENTS.md" && !strings.Contains(f.Content, want) {
				t.Errorf("old layout %v: AGENTS.md doesn't name %s", old, want)
			}
		}
	}

	root := t.TempDir()
	if fullstack.HasSharedFolder(root) {
		t.Error("an empty project has the old layout")
	}
	if err := os.MkdirAll(filepath.Join(root, "frontend/src/shared/api"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !fullstack.HasSharedFolder(root) {
		t.Error("src/shared/api isn't recognised")
	}
}

// With layrgo.yaml or without, the agent files of a dashboard or a monorepo
// keep describing it.
func TestUpdate_KeepsWhatTheAppsAre(t *testing.T) {
	apps := []project.App{
		{Name: "web", Kind: project.KindWebsite, Framework: "nextjs"},
		{Name: "back-office", Kind: project.KindDashboard, Framework: "vite"},
		{Name: "admin", Kind: project.KindDashboard, Framework: "nextjs"},
	}
	for name, cfg := range map[string]scaffold.Config{
		"vite dashboard": {Frontend: "vite", Dashboard: true},
		"next dashboard": {Frontend: "nextjs", Dashboard: true},
		"next website":   {Frontend: "nextjs"},
		"monorepo":       {Apps: apps},
	} {
		for _, sdd := range []*scaffold.SDD{nil, {Mode: "standard", Agents: []string{"claude"}}} {
			root := filepath.Join(t.TempDir(), "shop")
			cfg.ProjectName, cfg.ProjectPath, cfg.Database, cfg.SDD = "shop", root, "sqlite", sdd
			if err := scaffold.WriteFiles(cfg); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(root, "backend", "go.mod"), "module shop/backend\n\ngo 1.23\n")

			if got := fullstack.DetectDashboard(root); got != cfg.Dashboard {
				t.Errorf("%s: a dashboard: %t, want %t", name, got, cfg.Dashboard)
			}
			got, err := fullstack.DetectApps(root)
			if err != nil || !slices.Equal(got, cfg.Apps) {
				t.Errorf("%s: apps %v (%v), want %v", name, got, err, cfg.Apps)
			}
			res, err := agents.Update(agents.Options{Root: root})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if res.Changed() {
				t.Errorf("%s, workflow %t: a new project should need no changes: %+v", name, sdd != nil, res.Files)
			}
		}
	}
}
