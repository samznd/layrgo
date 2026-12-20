package adopt

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/samznd/layrgo/v2/skills"
)

func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func options(root string) Options {
	return Options{Root: root, Name: "app", Agents: []string{"claude", "cursor"},
		Checks: []project.Check{{Name: "test", Run: `echo "a: b" # c`}}}
}

// tree maps every path outside .git to its content or link target.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			out[rel], err = os.Readlink(p)
		} else if !d.IsDir() {
			var b []byte
			b, err = os.ReadFile(p)
			out[rel] = string(b)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func statuses(res *Result) map[string]string {
	m := map[string]string{}
	for _, f := range res.Files {
		m[f.Path] = f.Status
	}
	return m
}

func TestAdoptKeepsWhatIsThere(t *testing.T) {
	existing := map[string]string{
		"main.py":                        "print(1)\n",
		"AGENTS.md":                      "# Ours\r\n\r\nUse tabs.", // CRLF, no final newline
		"CLAUDE.md":                      "Be brief.\n",
		"specs/constitution.md":          "Our rules.\n",
		".claude/skills/deploy/SKILL.md": "ours\n",
	}
	root := gitRepo(t, existing)
	before := tree(t, root)

	dry := options(root)
	dry.DryRun = true
	planned, err := Adopt(dry)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tree(t, root), before) {
		t.Fatal("a dry run wrote files")
	}

	res, err := Adopt(options(root))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(statuses(res), statuses(planned)) {
		t.Errorf("did %v, but the dry run said %v", statuses(res), statuses(planned))
	}
	after := tree(t, root)
	for rel, old := range existing {
		if !strings.HasPrefix(after[rel], old) {
			t.Errorf("%s lost content: %q", rel, after[rel])
		}
		if rel != "AGENTS.md" && rel != "CLAUDE.md" && after[rel] != old {
			t.Errorf("%s changed: %q", rel, after[rel])
		}
	}
	if s := strings.ReplaceAll(after["AGENTS.md"], "\r\n", ""); strings.Contains(s, "\n") {
		t.Error("AGENTS.md mixes line endings")
	}
	for _, name := range skills.Adopted {
		if !strings.Contains(after["CLAUDE.md"], name) {
			t.Errorf("CLAUDE.md doesn't name %s", name)
		}
	}
	if statuses(res)["specs/constitution.md"] != Kept {
		t.Errorf("constitution: %v", statuses(res))
	}
	if ci := after[workflow.CIFile]; statuses(res)[workflow.CIFile] != Created ||
		!strings.Contains(ci, "layrgo@latest spec check --base") || !strings.Contains(ci, "fetch-depth: 0") {
		t.Errorf("%s (%s):\n%s", workflow.CIFile, statuses(res)[workflow.CIFile], ci)
	}
	for _, file := range []string{"sdd-minimal/SKILL.md", "sdd-standard/SKILL.md", "sdd-standard/references/plan.md"} {
		want, _ := fs.ReadFile(skills.FS(), file)
		for _, dir := range []string{".agents/skills", ".claude/skills"} {
			if got, err := os.ReadFile(filepath.Join(root, dir, file)); err != nil || len(want) == 0 || string(got) != string(want) {
				t.Errorf("%s doesn't reach %s: %v", dir, file, err)
			}
		}
	}
	cfg, ok, err := project.LoadConfig(root)
	if err != nil || !ok || !cfg.Adopted || !reflect.DeepEqual(cfg.Checks, options(root).Checks) {
		t.Errorf("config %+v, %v, %v", cfg, ok, err)
	}

	// Again: nothing more changes.
	again := options(root)
	again.Checks = nil
	res, err = Adopt(again)
	if err != nil || res.Changed() || !reflect.DeepEqual(tree(t, root), after) {
		t.Errorf("a second run changed something: %+v, %v", res, err)
	}
}

func TestAdoptAnEmptyRepository(t *testing.T) {
	root := gitRepo(t, nil)
	if _, err := Adopt(options(root)); err != nil {
		t.Fatal(err)
	}
	files := tree(t, root)
	if files["CLAUDE.md"] != "@AGENTS.md\n" || !strings.HasPrefix(files["AGENTS.md"], "# app\n\n"+sectionBegin) {
		t.Errorf("CLAUDE.md %q\nAGENTS.md %q", files["CLAUDE.md"], files["AGENTS.md"])
	}
}

func TestAdoptWithoutClaude(t *testing.T) {
	root := gitRepo(t, nil)
	o := options(root)
	o.Agents = []string{"cursor"}
	if _, err := Adopt(o); err != nil {
		t.Fatal(err)
	}
	for rel := range tree(t, root) {
		if strings.HasPrefix(rel, ".claude") || rel == "CLAUDE.md" {
			t.Errorf("wrote %s without the claude agent", rel)
		}
	}
}

func TestAdoptCopiesTheSkillWithoutLinks(t *testing.T) {
	root := gitRepo(t, nil)
	o := options(root)
	o.copySkills = true
	for range 2 {
		if _, err := Adopt(o); err != nil {
			t.Fatal(err)
		}
		o.Checks = nil
	}
	if info, err := os.Lstat(filepath.Join(root, ".claude/skills/sdd-minimal")); err != nil || !info.IsDir() {
		t.Errorf("want a real folder: %v, %v", info, err)
	}
}

func TestAdoptFollowsLinksInsideTheRepositoryOnly(t *testing.T) {
	// CLAUDE.md linked to AGENTS.md gets one section, and stays a link.
	root := gitRepo(t, map[string]string{"AGENTS.md": "Ours.\n"})
	if err := os.Symlink("AGENTS.md", filepath.Join(root, "CLAUDE.md")); err != nil {
		t.Skip(err)
	}
	if _, err := Adopt(options(root)); err != nil {
		t.Fatal(err)
	}
	files := tree(t, root)
	if files["CLAUDE.md"] != "AGENTS.md" || strings.Count(files["AGENTS.md"], sectionBegin) != 1 {
		t.Errorf("CLAUDE.md -> %q, AGENTS.md %q", files["CLAUDE.md"], files["AGENTS.md"])
	}

	// A folder linked to somewhere else is refused, before anything is written.
	outside := t.TempDir()
	root = gitRepo(t, nil)
	if err := os.Symlink(outside, filepath.Join(root, ".claude")); err != nil {
		t.Fatal(err)
	}
	before := tree(t, root)
	if _, err := Adopt(options(root)); err == nil || !strings.Contains(err.Error(), "outside the repository") {
		t.Errorf("err = %v", err)
	}
	if !reflect.DeepEqual(tree(t, root), before) || len(tree(t, outside)) != 0 {
		t.Error("wrote files anyway")
	}
}

func TestAdoptRefuses(t *testing.T) {
	made := project.Config{
		Version: 1, Name: "app", Frontend: project.Frontend{Framework: "none"}, Repository: "monorepo",
		Backend: project.Backend{Architecture: "modular-monolith", Framework: "stdlib", Database: "sqlite", ORM: "none"},
		SDD:     project.SDD{Enabled: true, Mode: "standard"},
	}
	tests := []struct {
		name   string
		files  map[string]string
		mutate func(*Options)
		want   string
	}{
		{"no checks", nil, func(o *Options) { o.Checks = nil }, "--check"},
		{"bad check name", nil, func(o *Options) { o.Checks[0].Name = "My Test" }, "check name"},
		{"two-line command", nil, func(o *Options) { o.Checks[0].Run = "a\nb" }, "one line"},
		{"unknown agent", nil, func(o *Options) { o.Agents = []string{"hal"} }, "unsupported agent"},
		{"init project", map[string]string{"layrgo.yaml": made.Marshal()}, nil, "layrgo init"},
		{"init project without SDD", map[string]string{".layrgo.json": "{}"}, nil, "layrgo init"},
		{"broken config", map[string]string{"layrgo.yaml": "a: [\n"}, nil, "layrgo.yaml"},
		{"not the root", map[string]string{"sub/x": ""}, func(o *Options) { o.Root = filepath.Join(o.Root, "sub") }, "root of the repository"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := gitRepo(t, tt.files)
			o := options(root)
			if tt.mutate != nil {
				tt.mutate(&o)
			}
			before := tree(t, root)
			if _, err := Adopt(o); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
			if !reflect.DeepEqual(tree(t, root), before) {
				t.Error("a refused run wrote files")
			}
		})
	}
	if _, err := Adopt(options(t.TempDir())); err == nil || !strings.Contains(err.Error(), "Git repository") {
		t.Errorf("outside Git: err = %v", err)
	}
}
