package workflow

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
)

// branchFromMain puts the repository on a branch, "main" being where it
// started, as a pull request would.
func branchFromMain(r *repo) {
	r.Helper()
	r.git("branch", "-M", "main")
	r.git("checkout", "-qb", "work")
}

// completeWork records, checks and completes a change that makes code.txt
// good, committing as it goes.
func completeWork(r *repo) {
	r.Helper()
	r.create()
	r.commit()
	ok(r.T)(r.open().Start(id, "", 0, nil))
	r.write("code.txt", "good\n")
	r.commit()
	ok(r.T)(r.open().Verify(id, "", 0, io.Discard))
	r.commit()
	ok(r.T)(r.open().Complete(id, "", 0))
	r.commit()
}

func branchProblem(res *CheckResult) string {
	for _, p := range res.Problems {
		if p.ID == BranchProblem {
			return p.Problem
		}
	}
	return ""
}

func TestCheckBranch(t *testing.T) {
	t.Run("completed work covers the branch", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		completeWork(r)
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		if !slices.Equal(res.Changed, []string{"code.txt"}) || !slices.Equal(res.Covered, []string{id}) {
			t.Errorf("changed %v, covered %v", res.Changed, res.Covered)
		}
	})

	t.Run("code with no recorded work", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		r.write("code.txt", "good\n")
		r.commit()
		res, err := r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := branchProblem(res); !strings.Contains(p, "code.txt") || !strings.Contains(p, "layrgo spec new") {
			t.Errorf("problem = %q", p)
		}
	})

	t.Run("code changed after the work was completed", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		completeWork(r)
		r.write("code.txt", "good, then changed\n")
		r.commit()
		res, err := r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := branchProblem(res); !strings.Contains(p, "changed after its checks ran") || !strings.Contains(p, id) {
			t.Errorf("problem = %q", p)
		}
	})

	t.Run("checked at a commit the branch doesn't have", func(t *testing.T) {
		// As when the branch's commits were copied, rebased or squashed.
		r := newRepo(t)
		branchFromMain(r)
		completeWork(r)
		for _, c := range regexp.MustCompile(`commit: ([0-9a-f]{40})`).FindAllStringSubmatch(r.read(stateOfID), -1) {
			r.replace(stateOfID, c[1], strings.Repeat("a", 40))
		}
		r.commit()
		res, err := r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		p := branchProblem(res)
		if !strings.Contains(p, "commit aaaaaaa, which isn't in this branch") || strings.Contains(p, "changed after its checks ran") {
			t.Errorf("problem = %q", p)
		}
	})

	t.Run("uncommitted changes are listed, not checked", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		completeWork(r)
		r.write("code.txt", "good, and more\n")
		r.write("new.txt", "new\n")
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		if !slices.Equal(res.Uncommitted, []string{"code.txt", "new.txt"}) {
			t.Errorf("uncommitted = %v", res.Uncommitted)
		}
	})

	t.Run("the base moving on doesn't undo the branch's checks", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		completeWork(r)
		branch := strings.TrimSpace(r.git("rev-parse", "HEAD"))
		r.git("checkout", "-q", "main")
		r.write("other.txt", "from someone else\n")
		r.commit()

		// The pull request's own commit, which the workflow checks out.
		t.Setenv("GITHUB_REF", "refs/pull/1/merge")
		r.git("checkout", "-q", "--detach", branch)
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		if !slices.Equal(res.Changed, []string{"code.txt"}) {
			t.Errorf("changed = %v, want only the branch's code", res.Changed)
		}

		// GitHub's merge commit, which older workflows check out.
		r.git("checkout", "-q", "--detach", "main")
		r.git("merge", "-q", "--no-ff", "-m", "merge", branch)
		res, err = r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := branchProblem(res); !strings.Contains(p, "github.event.pull_request.head.sha") {
			t.Errorf("problem = %q, want the checkout line to add", p)
		}

		// Code that did change after its checks isn't blamed on the merge.
		r.git("checkout", "-q", "--detach", branch)
		r.write("code.txt", "good, changed later\n")
		r.commit()
		changed := strings.TrimSpace(r.git("rev-parse", "HEAD"))
		r.git("checkout", "-q", "--detach", "main")
		r.git("merge", "-q", "--no-ff", "-m", "merge", changed)
		res, err = r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := branchProblem(res); !strings.Contains(p, "the code changed after its checks ran") {
			t.Errorf("problem = %q, want it to say the code changed", p)
		}
	})

	t.Run("a file renamed by the work counts under both names", func(t *testing.T) {
		r := newRepo(t)
		r.write("old.txt", "x\n")
		r.commit()
		branchFromMain(r)
		r.git("mv", "old.txt", "new.txt")
		r.write("code.txt", "good\n")
		r.commit()
		ok(t)(r.open().Done(DoneOptions{New: newFixIt()}))
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 {
			t.Fatalf("%+v %v", res.Problems, err)
		}
		if !slices.Contains(res.Changed, "old.txt") || !slices.Contains(res.Changed, "new.txt") {
			t.Errorf("changed = %v", res.Changed)
		}
	})

	t.Run("done's one commit after the code passes", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		r.write("code.txt", "good\n")
		r.commit()
		ok(t)(r.open().Done(DoneOptions{New: newFixIt()}))
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		if !slices.Equal(res.Changed, []string{"code.txt"}) {
			t.Errorf("changed = %v", res.Changed)
		}
	})

	t.Run("adopting Layrgo on the branch isn't part of the first work", func(t *testing.T) {
		r := newRepo(t)
		config := r.read("layrgo.yaml")
		r.git("rm", "-q", "layrgo.yaml")
		r.commit()
		branchFromMain(r)
		// The adoption commit: it adds layrgo.yaml, with other setup.
		r.write("layrgo.yaml", config)
		r.write("AGENTS.md", "# Agents\n")
		r.commit()
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 || len(res.Changed) != 0 {
			t.Fatalf("adoption alone: %+v %v", res, err)
		}

		completeWork(r)
		res, err = r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		if !slices.Equal(res.Changed, []string{"code.txt"}) {
			t.Errorf("changed = %v, want only the work's code", res.Changed)
		}

		// A later change to a setup file is a change like any other.
		r.write("AGENTS.md", "# Agents\n\nMore.\n")
		r.commit()
		res, err = r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := branchProblem(res); !strings.Contains(p, "AGENTS.md") {
			t.Errorf("problem = %q, want AGENTS.md named", p)
		}
	})

	t.Run("work completed before the branch doesn't count", func(t *testing.T) {
		r := newRepo(t)
		completeWork(r)
		branchFromMain(r)
		r.write("other.txt", "new\n")
		r.commit()
		res, err := r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := branchProblem(res); !strings.Contains(p, "other.txt") {
			t.Errorf("problem = %q", p)
		}
	})

	t.Run("specs and allowed files don't count", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		r.write("specs/constitution.md", "# Rules\n")
		r.write("docs/guide.md", "# Guide\n")
		r.write("README.md", "# App\n")
		r.commit()
		res, err := r.open().CheckBranch("main", []string{"docs/**", "*.md"})
		if err != nil || len(res.Problems) != 0 || len(res.Changed) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		res, err = r.open().CheckBranch("main", nil)
		if err != nil || !strings.Contains(branchProblem(res), "README.md") {
			t.Errorf("without --allow: %+v %v", res, err)
		}
	})

	t.Run("the allow list in layrgo.yaml", func(t *testing.T) {
		r := newRepo(t)
		cfg, err := os.ReadFile(filepath.Join(r.root, project.ConfigFile))
		if err != nil {
			t.Fatal(err)
		}
		r.write(project.ConfigFile, string(cfg)+"allow:\n  - \"docs/**\"\n  - \"*.md\"\n")
		r.commit()
		branchFromMain(r)
		r.write("docs/guide.md", "# Guide\n")
		r.write("README.md", "# App\n")
		r.commit()
		res, err := r.open().CheckBranch("main", nil)
		if err != nil || len(res.Problems) != 0 || len(res.Changed) != 0 {
			t.Fatalf("only allowed files: %+v %v", res, err)
		}

		// *.md starts at the root, as git's globs do.
		r.write("notes/todo.md", "- x\n")
		r.write("src/app.txt", "code\n")
		r.write("build/out.txt", "x\n")
		r.commit()
		res, err = r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Changed, []string{"build/out.txt", "notes/todo.md", "src/app.txt"}) {
			t.Errorf("changed = %v", res.Changed)
		}

		// --allow adds to the list.
		res, err = r.open().CheckBranch("main", []string{"build/**"})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Changed, []string{"notes/todo.md", "src/app.txt"}) {
			t.Errorf("with --allow build/**: changed = %v", res.Changed)
		}
	})

	t.Run("unknown base", func(t *testing.T) {
		r := newRepo(t)
		_, err := r.open().CheckBranch("nope", nil)
		wantErr(t, err, KindInvalid, "fetch-depth")
	})
}
