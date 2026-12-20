package upgrade

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/workflow"
)

// The fixtures in testdata are what "layrgo init" wrote in v1.7.0 and v1.8.0,
// reduced to the files an upgrade reads. Files that tools would take for this
// repository's own (AGENTS.md, SKILL.md, go.mod, ...) end in ".fixture".
// fixtures upgrade; the v1.7.0 ones, with the layered layout, are refused.
var fixtures = []string{"v1.8.0-fullstack", "v1.8.0-guided-backend"}

var retiredFixtures = []string{"v1.7.0-api", "v1.7.0-guided"}

var now = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

// project copies a fixture into a Git repository, with features written the
// way the old skills wrote them, and commits it.
func newProject(t *testing.T, fixture string) string {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join("testdata", fixture)
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		write(t, root, strings.TrimSuffix(filepath.ToSlash(rel), ".fixture"), string(b))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", ".agents", "skills"), filepath.Join(root, ".claude", "skills")); err != nil {
		if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join("..", ".agents", "skills"), filepath.Join(root, ".claude", "skills")); err != nil {
			t.Fatal(err)
		}
	}
	for id, f := range oldFeatures {
		for name, content := range f {
			write(t, root, "specs/features/"+id+"/"+name, content)
		}
	}
	git(t, root, "init", "-q")
	commit(t, root)
	return root
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func commit(t *testing.T, root string) {
	t.Helper()
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "--allow-empty", "-m", "change")
}

func oldSpec(id, status, track, dates string) string {
	criteria := "## Acceptance criteria\n\n- **AC-1** Given a note, when it's saved, then it's listed.\n- **AC-2** Given two notes, when listed, then the newest is first.\n"
	if track == "light" {
		criteria = "## How to check\n\n- **AC-1** GET /health returns 200 when the database is slow\n"
	}
	return fmt.Sprintf("---\nid: %s\nstatus: %s   # draft | spec-approved | plan-approved | implementing | verified | done\nscope: backend\ntrack: %s\napproved:\n%s---\n\n# Feature %s\n\n## Why\n\nBecause.\n\n%s\n## Out of scope\n\n- Nothing.\n", id, status, track, dates, id, criteria)
}

const plan = "# Plan\n\nSpec: [spec.md](spec.md)\n\n## Design\n\nA module.\n"

// oldFeatures covers each status, and a feature that can't be moved.
var oldFeatures = map[string]map[string]string{
	"001-health": {"spec.md": oldSpec("001-health", "done", "light", "  spec: 2026-11-02\n  verification: 2026-11-03\n"), "verification.md": "# Verification\n"},
	"002-notes": {
		"spec.md":  oldSpec("002-notes", "implementing", "standard", "  spec: 2026-11-10\n  plan: 2026-11-11\n  verification:\n"),
		"plan.md":  plan,
		"tasks.md": "# Tasks\n\n- [x] **T1** Table — _AC-1_\n- [ ] **T2** Order — _AC-2_\n",
	},
	"003-tags":   {"spec.md": oldSpec("003-tags", "spec-approved", "standard", "  spec: 2026-11-12\n  plan:\n  verification:\n")},
	"004-typo":   {"spec.md": oldSpec("004-typo", "spec-approved", "light", "  spec:\n  verification:\n")},
	"005-export": {"spec.md": oldSpec("005-export", "draft", "standard", "  spec:\n  plan:\n  verification:\n")},
	"006-search": {"spec.md": oldSpec("006-search", "plan-approved", "standard", "  spec: 2026-11-20\n  plan: 2026-11-21\n  verification:\n"), "plan.md": plan},
	"007-limits": {"spec.md": oldSpec("007-limits", "verified", "light", "  spec: 2026-11-22\n  verification:\n")},
}

var want = map[string]workflow.Status{
	"001-health": workflow.Completed,
	"002-notes":  workflow.Active,
	"003-tags":   workflow.Draft,
	"005-export": workflow.Draft,
	"006-search": workflow.Ready,
	"007-limits": workflow.Active,
}

func TestUpgradeRealProjects(t *testing.T) {
	for _, fixture := range fixtures {
		t.Run(fixture, func(t *testing.T) {
			root := newProject(t, fixture)
			before := git(t, root, "rev-parse", "HEAD")

			dry, err := Workflow(Options{Root: root, DryRun: true, Now: now})
			if err != nil {
				t.Fatal(err)
			}
			if out := git(t, root, "status", "--porcelain"); out != "" {
				t.Fatalf("the dry run wrote:\n%s", out)
			}
			res, err := Workflow(Options{Root: root, Now: now})
			if err != nil {
				t.Fatal(err)
			}
			dry.DryRun = false
			if !reflect.DeepEqual(dry, res) {
				t.Errorf("the dry run and the run differ:\n dry %+v\n run %+v", dry, res)
			}

			// layrgo.yaml: tracked, with the checks for its shape.
			cfg, _, err := project.LoadConfig(root)
			if err != nil {
				t.Fatal(err)
			}
			if !cfg.Tracked() || !reflect.DeepEqual(cfg.Checks, DefaultChecks(cfg)) {
				t.Errorf("config = %+v", cfg)
			}
			if cfg.Checks[0].Run != "make check-generated" {
				t.Errorf("checks = %+v", cfg.Checks)
			}

			// Each feature, where it should be.
			for _, f := range res.Features {
				w, ok := want[f.ID]
				switch {
				case f.ID == "004-typo":
					if f.Outcome != workflow.Left || !strings.Contains(f.Problem, "no spec approval date") {
						t.Errorf("004-typo: %+v", f)
					}
				case !ok || f.Outcome != workflow.Migrated || f.To != w:
					t.Errorf("%s: %+v, want %s", f.ID, f, w)
				}
			}
			if len(res.Features) != len(oldFeatures) {
				t.Errorf("features = %+v", res.Features)
			}
			if _, err := os.Stat(filepath.Join(root, "specs/features/004-typo/state.yaml")); err == nil {
				t.Error("004-typo got a state.yaml")
			}
			if b, _ := os.ReadFile(filepath.Join(root, "specs/features/004-typo/spec.md")); string(b) != oldFeatures["004-typo"]["spec.md"] {
				t.Error("004-typo's spec.md changed")
			}

			// Skills: the old ones gone, the new ones and the context skills there.
			for _, gone := range []string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify"} {
				if _, err := os.Stat(filepath.Join(root, ".agents/skills", gone)); err == nil {
					t.Errorf("%s is still there", gone)
				}
			}
			for _, there := range []string{"sdd-minimal", "sdd-standard"} {
				if _, err := os.Stat(filepath.Join(root, ".claude/skills", there, "SKILL.md")); err != nil {
					t.Errorf("%s: %v", there, err)
				}
			}
			agents, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
			if !bytes.Contains(agents, []byte("sdd-standard")) || bytes.Contains(agents, []byte("plan-approved")) {
				t.Errorf("AGENTS.md:\n%s", agents)
			}
			if strings.Contains(fixture, "guided") != bytes.Contains(agents, []byte("sdd-minimal/references/plain-language.md")) {
				t.Errorf("guided mode in AGENTS.md:\n%s", agents)
			}
			if out := git(t, root, "status", "--porcelain", "--ignored"); strings.Contains(out, ".bak") {
				t.Errorf("backups were made:\n%s", out)
			}

			// spec check finds nothing wrong, and the work goes on.
			s, err := workflow.Open(root)
			if err != nil {
				t.Fatal(err)
			}
			if c, err := s.Check(); err != nil || len(c.Problems) != 0 || len(c.Checked) != len(want) {
				t.Errorf("spec check: %v %+v", err, c)
			}
			rep, err := s.Status("002-notes")
			if err != nil || rep.Next.Action != "verify" {
				t.Errorf("002-notes: %+v %v", rep, err)
			}

			// Once committed, a second run changes nothing.
			commit(t, root)
			again, err := Workflow(Options{Root: root, Now: now})
			if err != nil {
				t.Fatal(err)
			}
			if again.Changed() {
				t.Errorf("second run: %+v", again)
			}
			if out := git(t, root, "status", "--porcelain"); out != "" {
				t.Errorf("second run wrote:\n%s", out)
			}
			if git(t, root, "rev-parse", "HEAD") == before {
				t.Error("nothing was committed")
			}
		})
	}
}

func TestUpgradeRefusesUncommittedChanges(t *testing.T) {
	root := newProject(t, "v1.8.0-fullstack")
	write(t, root, "notes.txt", "work in progress")
	for _, dry := range []bool{true, false} {
		_, err := Workflow(Options{Root: root, DryRun: dry, Now: now})
		if err == nil || !strings.Contains(err.Error(), "uncommitted changes (notes.txt)") {
			t.Errorf("dry %v: err = %v", dry, err)
		}
	}
	if out := git(t, root, "status", "--porcelain"); out != "?? notes.txt\n" {
		t.Errorf("it wrote:\n%s", out)
	}
}

func TestUpgradeKeepsEditedSkills(t *testing.T) {
	root := newProject(t, "v1.8.0-guided-backend")
	write(t, root, ".agents/skills/sdd-plan/references/plan.md", "# Our own plan template\n")
	write(t, root, ".agents/skills/sdd-verify/notes.md", "an extra file\n")
	commit(t, root)
	res, err := Workflow(Options{Root: root, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, s := range res.Skills {
		if s.Status == Kept {
			kept = append(kept, s.Path)
		}
	}
	if !reflect.DeepEqual(kept, []string{".agents/skills/sdd-plan", ".agents/skills/sdd-verify"}) {
		t.Errorf("kept = %v", kept)
	}
	if b, _ := os.ReadFile(filepath.Join(root, ".agents/skills/sdd-plan/references/plan.md")); string(b) != "# Our own plan template\n" {
		t.Error("the edited skill changed")
	}
}

func TestUpgradeTakesChecks(t *testing.T) {
	root := newProject(t, "v1.8.0-guided-backend")
	checks := []project.Check{{Name: "test", Run: "make test"}}
	if _, err := Workflow(Options{Root: root, Checks: checks, Now: now}); err != nil {
		t.Fatal(err)
	}
	cfg, _, _ := project.LoadConfig(root)
	if !reflect.DeepEqual(cfg.Checks, checks) {
		t.Errorf("checks = %+v", cfg.Checks)
	}
	b, _ := os.ReadFile(filepath.Join(root, "specs/features/002-notes/state.yaml"))
	if !bytes.Contains(b, []byte("checks: [test]")) {
		t.Errorf("state.yaml:\n%s", b)
	}

	// A later run keeps them.
	commit(t, root)
	if res, err := Workflow(Options{Root: root, Now: now}); err != nil || res.Changed() {
		t.Errorf("%+v %v", res, err)
	}
	if _, err := Workflow(Options{Root: root, Checks: []project.Check{{Name: "Bad name", Run: "x"}}}); err == nil || !strings.Contains(err.Error(), "lowercase") {
		t.Errorf("err = %v", err)
	}
}

func TestUpgradeRefusesOtherProjects(t *testing.T) {
	root := t.TempDir()
	if _, err := Workflow(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "no layrgo.yaml") {
		t.Errorf("err = %v", err)
	}
	write(t, root, "layrgo.yaml", "version: 1\nname: x\nadopted: true\nsdd: {enabled: true, mode: standard}\nchecks: [{name: test, run: 'true'}]\n")
	if _, err := Workflow(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "layrgo adopt") {
		t.Errorf("err = %v", err)
	}

	root = newProject(t, "v1.8.0-fullstack")
	if err := os.RemoveAll(filepath.Join(root, ".git")); err != nil {
		t.Fatal(err)
	}
	if _, err := Workflow(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "isn't in a Git repository") {
		t.Errorf("err = %v", err)
	}
}

// Projects with a choice this Layrgo dropped are refused before anything is
// written, with the release that still upgrades them.
func TestUpgradeRefusesRetiredProjects(t *testing.T) {
	roots := map[string]string{}
	for _, fixture := range retiredFixtures {
		roots[fixture] = newProject(t, fixture)
	}
	gin := newProject(t, "v1.8.0-guided-backend")
	cfg, _ := os.ReadFile(filepath.Join(gin, "layrgo.yaml"))
	write(t, gin, "layrgo.yaml", strings.Replace(string(cfg), "framework: stdlib", "framework: gin", 1))
	commit(t, gin)
	roots["gin"] = gin

	for name, root := range roots {
		_, err := Workflow(Options{Root: root, Now: now})
		if err == nil || !strings.Contains(err.Error(), project.LastRelease) {
			t.Errorf("%s: err = %v, want a pointer to %s", name, err, project.LastRelease)
		}
		if out := git(t, root, "status", "--porcelain"); out != "" {
			t.Errorf("%s: it wrote:\n%s", name, out)
		}
	}
}

// The upgrade rewrites layrgo.yaml; an allow list written by hand survives.
func TestUpgradeKeepsAllow(t *testing.T) {
	root := newProject(t, "v1.8.0-guided-backend")
	path := filepath.Join(root, project.ConfigFile)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, "allow:\n  - \"docs/**\"\n  - \"*.md\"\n"...)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	commit(t, root)
	if _, err := Workflow(Options{Root: root, Now: now}); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := project.LoadConfig(root)
	if want := []string{"docs/**", "*.md"}; err != nil || !reflect.DeepEqual(cfg.Allow, want) {
		t.Errorf("allow = %q, %v; want %q", cfg.Allow, err, want)
	}
}
