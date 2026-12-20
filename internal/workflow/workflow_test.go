package workflow

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/samznd/layrgo/v2/internal/project"
)

// repo is a real Git repository whose one check passes when code.txt says
// "good".
type repo struct {
	*testing.T
	root    string
	reviews Reviews // nil: no pull request reviews
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	r := &repo{T: t, root: t.TempDir()}
	r.git("init", "-q")
	r.git("config", "user.name", "Dev")
	r.git("config", "user.email", "dev@example.invalid")
	r.git("config", "commit.gpgsign", "false")
	r.write("layrgo.yaml", project.Config{
		Version: 1, Name: "app", Adopted: true, Agents: []string{"cursor"},
		SDD:    project.SDD{Enabled: true, Mode: "standard"},
		Checks: []project.Check{{Name: "test", Run: "grep good code.txt"}},
	}.Marshal())
	r.write("code.txt", "bad\n")
	r.commit()
	return r
}

func (r *repo) git(args ...string) string {
	r.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.root
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (r *repo) commit() { r.Helper(); r.git("add", "-A"); r.git("commit", "-qm", "change") }

func (r *repo) write(rel, content string) {
	r.Helper()
	p := filepath.Join(r.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		r.Fatal(err)
	}
}

func (r *repo) read(rel string) string {
	r.Helper()
	b, err := os.ReadFile(filepath.Join(r.root, rel))
	if err != nil {
		r.Fatal(err)
	}
	return string(b)
}

func (r *repo) replace(rel, old, new string) {
	r.Helper()
	s := r.read(rel)
	if !strings.Contains(s, old) {
		r.Fatalf("%s doesn't contain %q:\n%s", rel, old, s)
	}
	r.write(rel, strings.Replace(s, old, new, 1))
}

// open starts from the files alone, as a new session does.
func (r *repo) open() *Service {
	r.Helper()
	s, err := Open(r.root)
	if err != nil {
		r.Fatal(err)
	}
	s.reviews = r.reviews
	return s
}

const (
	id        = "001-fix-it"
	stateOfID = "specs/features/" + id + "/state.yaml"
	specOfID  = "specs/features/" + id + "/spec.md"
)

func (r *repo) create(risks ...string) {
	r.Helper()
	ok(r.T)(r.open().New(NewOptions{Name: "fix-it", Problem: "p", Fix: "f", Criteria: []string{"it is good"}, Risks: risks}))
}

// ok returns a func that fails the test on an error.
func ok(t *testing.T) func(*Report, error) *Report {
	return func(rep *Report, err error) *Report {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return rep
	}
}

// wantErr checks an error's kind and that its message gives the reason.
func wantErr(t *testing.T, err error, kind Kind, reason string) {
	t.Helper()
	var werr *Error
	if !errors.As(err, &werr) || werr.Kind != kind || !strings.Contains(err.Error(), reason) {
		t.Fatalf("err = %v; want kind %q mentioning %q", err, kind, reason)
	}
}

func wantNext(t *testing.T, rep *Report, status Status, action string) {
	t.Helper()
	if rep.Status != status || rep.Next.Action != action {
		t.Fatalf("status %q, next %+v; want %q, %q", rep.Status, rep.Next, status, action)
	}
}

// The whole path, with every step in a new Service: nothing is remembered
// outside the files.
func TestSmallChangeEndToEnd(t *testing.T) {
	r := newRepo(t)
	must := ok(t)
	r.create()

	rep := must(r.open().Status("1"))
	wantNext(t, rep, Ready, "start")
	if !reflect.DeepEqual(rep.Eligible, []string{"U1"}) {
		t.Errorf("eligible units = %v", rep.Eligible)
	}
	wantNext(t, must(r.open().Start(id, "", 0, nil)), Active, "verify")

	rep, err := r.open().Verify(id, "", 0, io.Discard)
	wantErr(t, err, KindChecks, "didn't pass")
	wantNext(t, rep, Active, "verify")

	r.write("code.txt", "good\n")
	rep = must(r.open().Verify(id, "", 0, io.Discard))
	wantNext(t, rep, Active, "commit")
	if rep.Checks[0].State != Provisional {
		t.Errorf("check = %+v, want provisional", rep.Checks[0])
	}

	r.commit()
	wantNext(t, must(r.open().Status(id)), Active, "verify")
	wantNext(t, must(r.open().Verify(id, "", 0, io.Discard)), Active, "complete")

	// Committing the recorded evidence doesn't put it out of date.
	r.commit()
	wantNext(t, must(r.open().Status(id)), Active, "complete")
	wantNext(t, must(r.open().Complete(id, "", 0)), Completed, "none")

	// Later work doesn't reopen it.
	r.write("code.txt", "good and more\n")
	r.commit()
	wantNext(t, must(r.open().Status(id)), Completed, "none")
	if res, err := r.open().Check(); err != nil || len(res.Problems) != 0 {
		t.Errorf("check: %+v, %v", res, err)
	}
	_, err = r.open().Start(id, "", 0, nil)
	wantErr(t, err, KindRefused, "completed")
}

func TestCompleteIsRefusedWithoutGoodEvidence(t *testing.T) {
	// verified is active work whose check passed on a commit.
	verified := func(r *repo) {
		r.write("code.txt", "good\n")
		r.commit()
		ok(r.T)(r.open().Verify(id, "", 0, io.Discard))
	}
	tests := []struct {
		name   string
		setup  func(r *repo)
		reason string
	}{
		{"never ran", func(r *repo) { r.commit() }, "hasn't run"},
		{"failed", func(r *repo) { r.commit(); _, _ = r.open().Verify(id, "", 0, io.Discard) }, "failed"},
		{"failed after passing", func(r *repo) {
			verified(r)
			r.write("code.txt", "bad\n")
			r.commit()
			_, _ = r.open().Verify(id, "", 0, io.Discard)
		}, "failed"},
		{"ran on uncommitted code", func(r *repo) {
			r.write("code.txt", "good\n")
			ok(r.T)(r.open().Verify(id, "", 0, io.Discard))
			r.commit()
		}, "uncommitted"},
		{"uncommitted changes now", func(r *repo) { verified(r); r.write("code.txt", "good, changed\n") }, "code.txt"},
		{"code changed", func(r *repo) { verified(r); r.write("new.txt", "x"); r.commit() }, "the code changed"},
		{"spec changed", func(r *repo) { verified(r); r.replace(specOfID, "it is good", "it is great"); r.commit() }, "the spec changed"},
		{"command changed", func(r *repo) { verified(r); r.replace("layrgo.yaml", "grep good", "grep -q good"); r.commit() }, "its command changed"},
		{"commit is gone", func(r *repo) {
			verified(r)
			r.replace(stateOfID, strings.TrimSpace(r.git("rev-parse", "HEAD")), strings.Repeat("a", 40))
		}, "the code changed"},
		{"command not found", func(r *repo) {
			r.replace("layrgo.yaml", "grep good code.txt", "no-such-command-xyz")
			r.commit()
			_, _ = r.open().Verify(id, "", 0, io.Discard)
		}, "couldn't run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRepo(t)
			r.create()
			ok(t)(r.open().Start(id, "", 0, nil))
			tt.setup(r)
			before := r.read(stateOfID)
			_, err := r.open().Complete(id, "", 0)
			wantErr(t, err, KindRefused, tt.reason)
			if r.read(stateOfID) != before {
				t.Error("a refused command changed the state")
			}
		})
	}
}

// A check that changes files didn't test one fixed version of the code.
func TestCheckThatChangesFilesIsProvisional(t *testing.T) {
	r := newRepo(t)
	r.replace("layrgo.yaml", "grep good code.txt", "echo x > made.txt")
	r.create()
	ok(t)(r.open().Start(id, "", 0, nil))
	r.commit()
	if rep := ok(t)(r.open().Verify(id, "", 0, io.Discard)); rep.Checks[0].State != Provisional {
		t.Errorf("check = %+v, want provisional", rep.Checks[0])
	}
}

func TestRisksNeedApproval(t *testing.T) {
	r := newRepo(t)
	must := ok(t)
	r.create("payments")
	wantNext(t, must(r.open().Status(id)), Draft, "approve")
	_, err := r.open().Start(id, "", 0, nil)
	wantErr(t, err, KindRefused, "payments")

	_, err = r.open().Approve(id, ApproveOptions{})
	wantErr(t, err, KindInvalid, "--by")
	_, err = r.open().Approve(id, ApproveOptions{By: "Ana", Reject: true})
	wantErr(t, err, KindInvalid, "--reason")
	wantNext(t, must(r.open().Approve(id, ApproveOptions{By: "Ana", Reject: true, Reason: "unclear"})), Draft, "approve")
	_, err = r.open().Start(id, "", 0, nil)
	wantErr(t, err, KindRefused, "rejection")
	wantNext(t, must(r.open().Approve(id, ApproveOptions{By: "Ana"})), Ready, "start")

	// The approval was for another text.
	r.replace(specOfID, "it is good", "it is free")
	wantNext(t, must(r.open().Status(id)), Ready, "approve")
	_, err = r.open().Start(id, "", 0, nil)
	wantErr(t, err, KindRefused, "the spec changed")
	must(r.open().Approve(id, ApproveOptions{By: "Ana"}))
	must(r.open().Start(id, "", 0, nil))

	// A risk found on the way stops the work, and is saved.
	_, err = r.open().Start(id, "", 0, []string{"logins"})
	wantErr(t, err, KindRefused, "approval")
	rep := must(r.open().Status(id))
	wantNext(t, rep, Blocked, "approve")
	if !reflect.DeepEqual(rep.Risks, []string{"logins", "payments"}) {
		t.Errorf("risks = %v", rep.Risks)
	}
	_, err = r.open().Verify(id, "", 0, io.Discard)
	wantErr(t, err, KindRefused, "blocked")
	wantNext(t, must(r.open().Approve(id, ApproveOptions{By: "Ana"})), Ready, "start")
	wantNext(t, must(r.open().Start(id, "", 0, nil)), Active, "verify")

	// Changing the approved spec while active blocks completion too.
	r.replace(specOfID, "it is free", "it is cheap")
	r.write("code.txt", "good\n")
	r.commit()
	must(r.open().Verify(id, "", 0, io.Discard))
	_, err = r.open().Complete(id, "", 0)
	wantErr(t, err, KindRefused, "the spec changed")
}

func TestARiskOnReadyWorkSendsItBack(t *testing.T) {
	r := newRepo(t)
	r.create()
	_, err := r.open().Start(id, "", 0, []string{"dependency"})
	wantErr(t, err, KindRefused, "approval")
	wantNext(t, ok(t)(r.open().Status(id)), Draft, "approve")
	_, err = r.open().Start(id, "", 0, []string{"weather"})
	wantErr(t, err, KindInvalid, "unknown risk")
}

func TestStaleUpdatesAreRefused(t *testing.T) {
	r := newRepo(t)
	r.create()
	_, err := r.open().Start(id, "", 7, nil)
	wantErr(t, err, KindStale, "revision 1, not 7")

	// Someone changes the state while a check runs.
	ok(t)(r.open().Start(id, "", 1, nil))
	s := r.open()
	s.run = func(string, string, io.Writer) string {
		ok(t)(r.open().Approve(id, ApproveOptions{By: "Ana"}))
		return Passed
	}
	_, err = s.Verify(id, "", 0, io.Discard)
	wantErr(t, err, KindStale, "nothing was saved")
	st, _, err := r.open().load(id)
	if err != nil || len(st.Evidence) != 0 || len(st.Approvals) != 1 {
		t.Errorf("state after a stale write: %+v, %v", st, err)
	}

	// A lock means another command is writing.
	lock, err := Git{Root: r.root}.LockPath(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	// (Bo's approval is new; Ana approving again wouldn't write anything.)
	_, err = r.open().Approve(id, ApproveOptions{By: "Bo"})
	wantErr(t, err, KindStale, "layrgo spec unlock "+id)
	os.Remove(lock)
	ok(t)(r.open().Approve(id, ApproveOptions{By: "Bo"}))
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Error("the lock was left behind")
	}
}

func TestEveryOtherTransitionIsRefused(t *testing.T) {
	all := []Status{Draft, Ready, Active, Blocked, Completed, Cancelled}
	allowed := map[[2]Status]bool{
		{Draft, Ready}: true, {Ready, Active}: true, {Ready, Draft}: true,
		{Active, Completed}: true, {Active, Blocked}: true, {Blocked, Ready}: true,
		{Draft, Cancelled}: true, {Ready, Cancelled}: true, {Active, Cancelled}: true, {Blocked, Cancelled}: true,
	}
	for _, from := range all {
		for _, to := range all {
			st := &State{ID: id, Status: from, Units: []Unit{{}}}
			err := st.move(to, "x", "y", time.Time{})
			if (err == nil) != allowed[[2]Status{from, to}] {
				t.Errorf("%s → %s: err = %v", from, to, err)
			}
			if err != nil && (st.Status != from || len(st.History) != 0) {
				t.Errorf("%s → %s: refused, but changed the state", from, to)
			}
		}
	}
}

func TestCheckFindsHandEdits(t *testing.T) {
	completed := func(t *testing.T) *repo {
		r := newRepo(t)
		r.create()
		ok(t)(r.open().Start(id, "", 0, nil))
		r.write("code.txt", "good\n")
		r.commit()
		ok(t)(r.open().Verify(id, "", 0, io.Discard))
		ok(t)(r.open().Complete(id, "", 0))
		return r
	}
	tests := []struct{ name, file, old, new, want string }{
		{"status", stateOfID, "status: completed", "status: active", "history ends at"},
		{"result", stateOfID, "result: passed", "result: failed", "didn't pass"},
		{"provisional", stateOfID, "clean: true", "clean: false", "didn't pass on committed code"},
		{"unknown key", stateOfID, "depth: minimal", "depth: minimal\nextra: 1", "extra"},
		{"newer version", stateOfID, "version: 1", "version: 2", "upgrade Layrgo"},
		{"other depth", stateOfID, "depth: minimal", "depth: huge", "not supported"},
		{"risk without approval", stateOfID, "risks: []", "risks: [payments]", "without a valid approval"},
		{"merge conflict", stateOfID, "depth: minimal", "<<<<<<< HEAD", "can't be used"},
		{"no checks", stateOfID, "checks: [test]", "checks: []", "no checks"},
		{"spec edited", specOfID, "it is good", "it is bad", "the spec changed"},
		{"no criteria", specOfID, "- **AC-1**", "-", "no acceptance criteria"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := completed(t)
			r.replace(tt.file, tt.old, tt.new)
			res, err := r.open().Check()
			if err != nil || len(res.Problems) == 0 || !strings.Contains(res.Problems[0].Problem, tt.want) {
				t.Errorf("check: %+v, %v; want a problem mentioning %q", res, err, tt.want)
			}
		})
	}
}

func TestNewRefusesBadInput(t *testing.T) {
	good := func() NewOptions {
		return NewOptions{Name: "fix-it", Problem: "p", Fix: "f", Criteria: []string{"c"}}
	}
	tests := []struct {
		reason string
		mutate func(*NewOptions)
	}{
		{"name", func(o *NewOptions) { o.Name = "../../evil" }},
		{"name", func(o *NewOptions) { o.Name = "" }},
		{"--problem", func(o *NewOptions) { o.Problem = " " }},
		{"--ac", func(o *NewOptions) { o.Criteria = nil }},
		{"one line", func(o *NewOptions) { o.Criteria = []string{"a\nb"} }},
		{"title", func(o *NewOptions) { o.Title = "a\nb" }},
		{"unknown risk", func(o *NewOptions) { o.Risks = []string{"weather"} }},
		{"no check", func(o *NewOptions) { o.Checks = []string{"lint"} }},
		{"leave that out", func(o *NewOptions) { o.Problem = "x\n\n## How to check\n\n- **AC-7** y" }},
	}
	r := newRepo(t)
	for _, tt := range tests {
		o := good()
		tt.mutate(&o)
		_, err := r.open().New(o)
		wantErr(t, err, KindInvalid, tt.reason)
	}
	if _, err := os.Stat(filepath.Join(r.root, "specs")); !os.IsNotExist(err) {
		t.Error("refused input still wrote files")
	}
}

func TestIDs(t *testing.T) {
	r := newRepo(t)
	r.write("specs/features/007-older/spec.md", "# Not Layrgo's\n") // no state.yaml
	rep := ok(t)(r.open().New(NewOptions{Name: "b", Problem: "p", Fix: "f", Criteria: []string{"c"}}))
	if rep.ID != "008-b" {
		t.Errorf("id = %s, want 008-b", rep.ID)
	}
	if reps, err := r.open().List(); err != nil || len(reps) != 1 {
		t.Errorf("list = %v, %v; the folder without a state should be left out", reps, err)
	}
	for _, ref := range []string{"7", "9", "../008-b", ""} {
		_, err := r.open().Status(ref)
		wantErr(t, err, KindInvalid, "no feature")
	}
	// Two branches can each add a 008.
	r.write("specs/features/008-c/state.yaml", "x")
	_, err := r.open().Status("8")
	wantErr(t, err, KindInvalid, "full id")
	ok(t)(r.open().Status("008-b"))
}

func TestLineEndingsDontChangeTheSpec(t *testing.T) {
	text := "# T\n\n## How to check\n\n- **AC-1** x\n"
	a, errA := parseSpec([]byte(text))
	b, errB := parseSpec([]byte(strings.ReplaceAll(text, "\n", "\r\n")))
	if errA != nil || errB != nil || !reflect.DeepEqual(a, b) {
		t.Errorf("%+v %v\n%+v %v", a, errA, b, errB)
	}
}

func TestOpenNeedsAnAdoptedRepository(t *testing.T) {
	_, err := Open(t.TempDir())
	wantErr(t, err, KindInvalid, "layrgo adopt")

	root := t.TempDir()
	cfg := project.Config{
		Version: 1, Name: "app", Frontend: project.Frontend{Framework: "none"}, Repository: "monorepo",
		Backend: project.Backend{Architecture: "modular-monolith", Framework: "stdlib", Database: "sqlite", ORM: "none"},
		SDD:     project.SDD{Enabled: true, Mode: "standard"},
	}
	if err := os.WriteFile(filepath.Join(root, "layrgo.yaml"), []byte(cfg.Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = Open(root)
	wantErr(t, err, KindInvalid, "layrgo update workflow")

	// Once upgraded, it's tracked.
	cfg.SDD.Workflow = project.WorkflowTracked
	cfg.Checks = []project.Check{{Name: "test", Run: "true"}}
	if err := os.WriteFile(filepath.Join(root, "layrgo.yaml"), []byte(cfg.Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(root); err != nil {
		t.Errorf("upgraded project: %v", err)
	}
}

// In guided mode even a small change waits for a person.
func TestGuidedModeAlwaysNeedsApproval(t *testing.T) {
	r := newRepo(t)
	cfg := project.Config{
		Version: 1, Name: "app", Frontend: project.Frontend{Framework: "none"}, Repository: "monorepo",
		Backend: project.Backend{Architecture: "modular-monolith", Framework: "stdlib", Database: "sqlite", ORM: "none"},
		SDD:     project.SDD{Enabled: true, Mode: "guided", Workflow: project.WorkflowTracked},
		Checks:  []project.Check{{Name: "test", Run: "grep good code.txt"}},
	}
	r.write("layrgo.yaml", cfg.Marshal())
	r.commit()
	r.create()
	wantNext(t, ok(t)(r.open().Status(id)), Draft, "approve")
	_, err := r.open().Start(id, "", 0, nil)
	wantErr(t, err, KindRefused, "guided mode")
	ok(t)(r.open().Approve(id, ApproveOptions{By: "Ana"}))
	r.replace(specOfID, "it is good", "it is great")
	_, err = r.open().Start(id, "", 0, nil)
	wantErr(t, err, KindRefused, "the spec changed")
}

// Check output can hold secrets, so it's shown and never saved.
func TestCheckOutputIsNotSaved(t *testing.T) {
	r := newRepo(t)
	r.create()
	ok(t)(r.open().Start(id, "", 0, nil))
	r.write("code.txt", "good s3cret\n")
	var out strings.Builder
	ok(t)(r.open().Verify(id, "", 0, &out))
	if !strings.Contains(out.String(), "s3cret") || strings.Contains(r.read(stateOfID), "s3cret") {
		t.Errorf("output %q\nstate %s", out.String(), r.read(stateOfID))
	}
}

func TestApprovingTwiceRecordsOnce(t *testing.T) {
	r := newRepo(t)
	must := ok(t)
	r.create("payments")
	must(r.open().Approve(id, ApproveOptions{By: "Ana"}))
	rep := must(r.open().Approve(id, ApproveOptions{By: "Ana"}))
	if !strings.Contains(rep.Note, "already approved by Ana") {
		t.Errorf("note = %q, want it to say it's already approved", rep.Note)
	}
	if n := strings.Count(r.read(stateOfID), "decision: approved"); n != 1 {
		t.Errorf("%d approvals recorded, want 1", n)
	}

	// Someone else's approval is theirs to record.
	rep = must(r.open().Approve(id, ApproveOptions{By: "Bo"}))
	if rep.Note != "" {
		t.Errorf("note = %q, want none", rep.Note)
	}
	// So is one after the spec changed.
	r.replace(specOfID, "it is good", "it is free")
	if rep = must(r.open().Approve(id, ApproveOptions{By: "Bo"})); rep.Note != "" {
		t.Errorf("note = %q, want none after the spec changed", rep.Note)
	}
	if n := strings.Count(r.read(stateOfID), "decision: approved"); n != 3 {
		t.Errorf("%d approvals recorded, want 3", n)
	}
}
