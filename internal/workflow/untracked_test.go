package workflow

import (
	"io"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
)

// srcRepo's check passes when any file under src/ says "good"; src/a.txt,
// committed, says "bad".
func srcRepo(t *testing.T, untracked string) *repo {
	t.Helper()
	r := newRepo(t)
	r.write("layrgo.yaml", project.Config{
		Version: 1, Name: "app", Adopted: true, Agents: []string{"cursor"},
		SDD:       project.SDD{Enabled: true, Mode: "standard"},
		Checks:    []project.Check{{Name: "test", Run: "grep -rq good src"}},
		Untracked: untracked,
	}.Marshal())
	r.write("src/a.txt", "bad\n")
	r.commit()
	r.create()
	r.commit()
	return r
}

func (r *repo) worktrees() int {
	r.Helper()
	return strings.Count(r.git("worktree", "list"), "\n")
}

func TestUntrackedFiles(t *testing.T) {
	t.Run("files that aren't code don't block done", func(t *testing.T) {
		r := newRepo(t)
		r.write("code.txt", "good\n")
		r.commit()
		r.write(".DS_Store", "x")
		r.write("notes/todo.txt", "x")
		rep := ok(t)(r.open().Done(DoneOptions{New: newFixIt()}))
		if rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
		if n := r.worktrees(); n != 1 {
			t.Errorf("%d worktrees left; the checkout wasn't removed", n)
		}
	})

	t.Run("code only in an untracked file doesn't count", func(t *testing.T) {
		r := srcRepo(t, "")
		r.write("src/b.txt", "good\n") // forgot to add it
		ok(t)(r.open().Start(id, "", 0, nil))
		_, err := r.open().Verify(id, "", 0, io.Discard)
		wantErr(t, err, KindChecks, "didn't pass")

		r.commit() // added and committed: now it counts
		if rep := ok(t)(r.open().Done(DoneOptions{})); rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
	})

	t.Run("untracked: ignore runs the checks here", func(t *testing.T) {
		r := srcRepo(t, project.UntrackedIgnore)
		r.write("src/b.txt", "good\n")
		rep := ok(t)(r.open().Done(DoneOptions{}))
		if rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
	})

	t.Run("changed tracked files still make results provisional", func(t *testing.T) {
		r := newRepo(t)
		r.create()
		r.commit()
		ok(t)(r.open().Start(id, "", 0, nil))
		r.write("code.txt", "good\n")
		rep := ok(t)(r.open().Verify(id, "", 0, io.Discard))
		if rep.Checks[0].State != Provisional {
			t.Errorf("check %+v", rep.Checks[0])
		}
		_, err := r.open().Done(DoneOptions{})
		wantErr(t, err, KindRefused, "commit your changes first (code.txt)")
	})
}
