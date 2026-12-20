package workflow

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func (r *repo) commitMsg(msg string) {
	r.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "-m", msg)
}

func checkBranch(t *testing.T, r *repo, allow []string) *CheckResult {
	t.Helper()
	res, err := r.open().CheckBranch("main", allow)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestWorkTrailers(t *testing.T) {
	msg := "Sort notes\n\nBody.\n\nLayrgo-Work: 003-note-tags\nlayrgo-work: 1, 004-x\n"
	if got := workTrailers(msg); !slices.Equal(got, []string{"003-note-tags", "1", "004-x"}) {
		t.Errorf("got %v", got)
	}
	if got := workTrailers("Not Layrgo-Work: here"); len(got) != 0 {
		t.Errorf("mid-line: %v", got)
	}
}

func TestCheckBranchPerFile(t *testing.T) {
	t.Run("code committed before layrgo done is part of its work", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		r.write("code.txt", "good\n")
		r.write("more code.txt", "x\n") // a space, to be sure
		r.commitMsg("Fix it")
		ok(t)(r.open().Done(DoneOptions{New: newFixIt()}))
		if trailer := r.git("log", "-1", "--format=%(trailers:key=Layrgo-Work,valueonly)"); strings.TrimSpace(trailer) != "001-fix-it" {
			t.Errorf("done's commit names %q", trailer)
		}
		res := checkBranch(t, r, nil)
		if len(res.Problems) != 0 {
			t.Fatalf("%+v", res.Problems)
		}
	})

	t.Run("a file changed for unfinished work isn't covered by other work", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		ok(t)(r.open().New(NewOptions{Name: "other", Problem: "p", Fix: "f", Criteria: []string{"c"}}))
		r.commitMsg("Record other")
		r.write("other.txt", "half done\n")
		r.commitMsg("Start other\n\nLayrgo-Work: 001-other")
		r.write("code.txt", "good\n")
		r.commitMsg("Fix it")
		ok(t)(r.open().Done(DoneOptions{Ref: "", New: newFixIt()}))

		res := checkBranch(t, r, nil)
		p := branchProblem(res)
		if !strings.Contains(p, "other.txt") || strings.Contains(p, "code.txt") || !strings.Contains(p, "Layrgo-Work: <id>") {
			t.Errorf("problem = %q", p)
		}
	})

	t.Run("a change after the last work is outside it", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		r.write("code.txt", "good\n")
		r.commitMsg("Fix it")
		ok(t)(r.open().Done(DoneOptions{New: newFixIt()}))
		r.write("docs.txt", "x\n")
		r.commitMsg("Unrelated")
		p := branchProblem(checkBranch(t, r, nil))
		if !strings.Contains(p, "docs.txt") {
			t.Errorf("problem = %q", p)
		}
		// allowed files don't count
		if p := branchProblem(checkBranch(t, r, []string{"docs.txt"})); strings.Contains(p, "docs.txt") {
			t.Errorf("allowed: %q", p)
		}
	})

}

func TestHook(t *testing.T) {
	r := newRepo(t)
	must := func(path, status string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return status
	}
	if s := must(InstallHook(r.root)); s != HookInstalled {
		t.Fatalf("install: %s", s)
	}
	if s := must(InstallHook(r.root)); s != HookPresent {
		t.Errorf("again: %s", s)
	}

	// A stand-in for layrgo, saying which work is in progress.
	bin := t.TempDir()
	fake := "#!/bin/sh\n[ \"$1 $2\" = \"spec current\" ] && echo 001-fix-it\n"
	if err := os.WriteFile(filepath.Join(bin, "layrgo"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	r.write("a.txt", "a\n")
	r.commitMsg("Add a")
	if got := r.git("log", "-1", "--format=%B"); !strings.Contains(got, "Layrgo-Work: 001-fix-it") {
		t.Errorf("message:\n%s", got)
	}
	r.write("b.txt", "b\n")
	r.commitMsg("Add b\n\nLayrgo-Work: 007-mine")
	if got := r.git("log", "-1", "--format=%B"); strings.Count(got, "Layrgo-Work") != 1 {
		t.Errorf("message:\n%s", got)
	}

	// An older layrgo has no "spec current": it prints its help and exits 0.
	// That isn't a work id, so the message stays as it was.
	old := "#!/bin/sh\necho 'Keep track of changes in a repository.'\necho\necho 'Usage:'\necho '  layrgo spec [command]'\n"
	if err := os.WriteFile(filepath.Join(bin, "layrgo"), []byte(old), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("d.txt", "d\n")
	r.commitMsg("Add d")
	if got := r.git("log", "-1", "--format=%B"); strings.Contains(got, "Layrgo-Work") || strings.Contains(got, "Usage") {
		t.Errorf("an old layrgo's help went into the message:\n%s", got)
	}
	// Nor does one line that isn't a work id.
	if err := os.WriteFile(filepath.Join(bin, "layrgo"), []byte("#!/bin/sh\necho 'unknown command'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("e.txt", "e\n")
	r.commitMsg("Add e")
	if got := r.git("log", "-1", "--format=%B"); strings.Contains(got, "Layrgo-Work") {
		t.Errorf("message:\n%s", got)
	}

	// With no layrgo at all, commits go on as normal.
	t.Setenv("PATH", "/usr/bin:/bin")
	r.write("c.txt", "c\n")
	r.commitMsg("Add c")
	if got := r.git("log", "-1", "--format=%B"); strings.Contains(got, "Layrgo-Work") {
		t.Errorf("message:\n%s", got)
	}

	// An older hook of Layrgo's is replaced when the hook is installed again.
	path, _, _ := InstallHook(r.root)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+hookMark+": an older version\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if s := must(InstallHook(r.root)); s != HookInstalled {
		t.Errorf("older hook: %s", s)
	}
	if got, _ := os.ReadFile(path); string(got) != commitMsgHook {
		t.Errorf("older hook not replaced:\n%s", got)
	}

	if s := must(RemoveHook(r.root)); s != HookRemoved {
		t.Errorf("remove: %s", s)
	}
	path, _, _ = InstallHook(r.root)
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if s := must(InstallHook(r.root)); s != HookKept {
		t.Errorf("someone else's: %s", s)
	}
	if s := must(RemoveHook(r.root)); s != HookKept {
		t.Errorf("remove someone else's: %s", s)
	}
}
