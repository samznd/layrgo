package workflow

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newFixIt(risks ...string) *NewOptions {
	return &NewOptions{Name: "fix-it", Problem: "p", Fix: "f", Criteria: []string{"it is good"}, Risks: risks}
}

func (r *repo) clean() {
	r.Helper()
	if out := r.git("status", "--porcelain"); out != "" {
		r.Fatalf("uncommitted after done:\n%s", out)
	}
}

func (r *repo) lastCommit() string {
	r.Helper()
	return strings.TrimSpace(r.git("log", "-1", "--format=%s"))
}

func (r *repo) evidence(id string) int {
	r.Helper()
	st, _, err := r.open().load(id)
	if err != nil {
		r.Fatal(err)
	}
	return len(st.Evidence)
}

func TestDone(t *testing.T) {
	t.Run("small work, recorded and completed in one step", func(t *testing.T) {
		r := newRepo(t)
		r.write("code.txt", "good\n")
		r.commit()
		rep := ok(t)(r.open().Done(DoneOptions{New: newFixIt()}))
		if rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
		r.clean()
		if got := r.lastCommit(); got != "layrgo: "+id+" completed" {
			t.Errorf("commit %q", got)
		}
		// One commit for the whole record: the code's commit is the one before.
		if got := strings.TrimSpace(r.git("log", "-1", "--format=%s", "HEAD~1")); strings.HasPrefix(got, "layrgo:") {
			t.Errorf("commit before %q; want the code's", got)
		}
		if !strings.Contains(r.git("ls-files"), specOfID) {
			t.Error("the spec wasn't committed")
		}
		r.noProblems()
	})

	t.Run("uncommitted code is refused, and nothing is recorded", func(t *testing.T) {
		r := newRepo(t)
		r.write("code.txt", "good\n")
		_, err := r.open().Done(DoneOptions{New: newFixIt()})
		wantErr(t, err, KindRefused, "commit your changes first")
		if _, err := os.Stat(filepath.Join(r.root, "specs")); !os.IsNotExist(err) {
			t.Errorf("something was recorded: %v", err)
		}
	})

	t.Run("a failing check completes nothing", func(t *testing.T) {
		r := newRepo(t)
		rep, err := r.open().Done(DoneOptions{New: newFixIt()})
		wantErr(t, err, KindChecks, "didn't pass")
		if rep == nil || rep.Status != Active {
			t.Fatalf("report %+v", rep)
		}
		// Nothing is committed: the record waits, uncommitted, for a pass.
		before := r.git("rev-parse", "HEAD")
		if !strings.Contains(rep.Note, "nothing was committed") {
			t.Errorf("note %q", rep.Note)
		}
		if !strings.Contains(r.git("status", "--porcelain"), "specs/") {
			t.Error("the record is gone")
		}

		// Fixed and committed: done, with no id, finds the work, and makes the
		// one commit.
		r.write("code.txt", "good\n")
		r.git("add", "code.txt")
		r.git("commit", "-q", "-m", "Fix")
		if rep := ok(t)(r.open().Done(DoneOptions{})); rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
		r.clean()
		if n := strings.TrimSpace(r.git("rev-list", "--count", strings.TrimSpace(before)+"..HEAD")); n != "2" {
			t.Errorf("%s commits after the failed run; want the fix and the record", n)
		}
		r.noProblems()
	})

	t.Run("checks that are current don't run again", func(t *testing.T) {
		r := newRepo(t)
		r.create()
		ok(t)(r.open().Start(id, "", 0, nil))
		r.write("code.txt", "good\n")
		r.commit()
		ok(t)(r.open().Verify(id, "", 0, io.Discard))
		ok(t)(r.open().Done(DoneOptions{Ref: id}))
		if n := r.evidence(id); n != 1 {
			t.Errorf("%d results recorded; want the 1 from verify", n)
		}
	})

	t.Run("work with a risk is recorded before its code", func(t *testing.T) {
		r := newRepo(t)
		_, err := r.open().Done(DoneOptions{New: newFixIt("logins")})
		wantErr(t, err, KindRefused, `"layrgo spec new"`)

		r.create("logins")
		r.write("code.txt", "good\n")
		r.commit()
		_, err = r.open().Done(DoneOptions{})
		wantErr(t, err, KindRefused, "needs a person's approval first")
		ok(t)(r.open().Approve(id, ApproveOptions{By: "Ana"}))
		r.commit()
		if rep := ok(t)(r.open().Done(DoneOptions{})); rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
	})

	t.Run("nothing to do", func(t *testing.T) {
		r := newRepo(t)
		_, err := r.open().Done(DoneOptions{})
		wantErr(t, err, KindInvalid, "no work in progress")
	})

	t.Run("no-commit leaves the state to commit", func(t *testing.T) {
		r := newRepo(t)
		r.write("code.txt", "good\n")
		r.commit()
		ok(t)(r.open().Done(DoneOptions{New: newFixIt(), NoCommit: true}))
		if out := r.git("status", "--porcelain"); !strings.Contains(out, "specs/") {
			t.Errorf("status:\n%s", out)
		}
	})
}

func TestDoneStandard(t *testing.T) {
	r := approvedBig(t) // U1, then U2; U3 on its own

	_, err := r.open().Done(DoneOptions{})
	wantErr(t, err, KindInvalid, "U1, U3")

	rep := ok(t)(r.open().Done(DoneOptions{Unit: "U1"}))
	wantUnits(t, rep, "completed pending pending")
	if got := r.lastCommit(); got != "layrgo: "+bigID+" U1 completed" {
		t.Errorf("commit %q", got)
	}
	r.clean()

	r.write("code.txt", r.read("code.txt")+"good U3\n")
	r.commit()
	ok(t)(r.open().Done(DoneOptions{Unit: "U3"}))

	// Only U2 is left: done picks it, then completes the whole.
	r.write("code.txt", r.read("code.txt")+"good U2\n")
	r.commit()
	rep = ok(t)(r.open().Done(DoneOptions{}))
	if rep.Status != Completed {
		t.Fatalf("status %q, units %s", rep.Status, unitStatuses(rep))
	}
	if n := r.evidence(bigID); n != 3 {
		t.Errorf("%d results recorded; want one per unit, and none again for the whole", n)
	}
	if got := r.lastCommit(); got != "layrgo: "+bigID+" completed" {
		t.Errorf("commit %q", got)
	}
	r.clean()
	r.noProblems()
}
