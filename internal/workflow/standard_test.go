package workflow

import (
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	bigID    = "001-big"
	bigState = "specs/features/" + bigID + "/state.yaml"
	bigSpec  = "specs/features/" + bigID + "/spec.md"
	bigPlan  = "specs/features/" + bigID + "/plan.md"
)

const planText = `# Plan: big

## Units

### U1: Store it

- Criteria: AC-1

### U2: Show it

- Criteria: AC-1, AC-2
- Depends on: U1

### U3: Document it

- **Criteria:** ` + "`AC-2`" + `
- Depends on: none
- Checks: test
`

func (r *repo) createBig(risks ...string) *Report {
	r.Helper()
	return ok(r.T)(r.open().New(NewOptions{
		Name: "big", Depth: DepthStandard, Problem: "p", Fix: "f",
		Criteria: []string{"it is kept", "it is shown"}, Risks: risks,
	}))
}

// approvedBig is a Standard feature with an approved plan and code that passes.
func approvedBig(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t)
	r.createBig()
	r.write(bigPlan, planText)
	r.write("code.txt", "good\n")
	r.approveBig()
	r.commit()
	return r
}

func (r *repo) approveBig() *Report {
	r.Helper()
	return ok(r.T)(r.open().Approve(bigID, ApproveOptions{By: "Ana"}))
}

// do takes units from start to completed, each with its own commit.
func (r *repo) do(units ...string) *Report {
	r.Helper()
	var rep *Report
	for _, u := range units {
		ok(r.T)(r.open().Start(bigID, u, 0, nil))
		r.write("code.txt", r.read("code.txt")+"good "+u+"\n")
		r.commit()
		ok(r.T)(r.open().Verify(bigID, u, 0, io.Discard))
		rep = ok(r.T)(r.open().Complete(bigID, u, 0))
		r.commit()
	}
	return rep
}

func unitStatuses(rep *Report) string {
	var out []string
	for _, u := range rep.Units {
		out = append(out, string(u.Status))
	}
	return strings.Join(out, " ")
}

func wantUnits(t *testing.T, rep *Report, want string) {
	t.Helper()
	if got := unitStatuses(rep); got != want {
		t.Fatalf("units are %q, want %q", got, want)
	}
}

func (r *repo) noProblems() {
	r.Helper()
	if res, err := r.open().Check(); err != nil || len(res.Problems) != 0 {
		r.Fatalf("check: %+v, %v", res, err)
	}
}

func TestStandardEndToEnd(t *testing.T) {
	r := newRepo(t)
	must := ok(t)
	wantNext(t, r.createBig(), Draft, "plan")
	_, err := r.open().Approve(bigID, ApproveOptions{By: "Ana"})
	wantErr(t, err, KindRefused, "isn't written yet")
	_, err = r.open().Start(bigID, "U1", 0, nil)
	wantErr(t, err, KindRefused, "aren't approved")

	r.write(bigPlan, planText)
	wantNext(t, must(r.open().Status(bigID)), Draft, "approve")
	_, err = r.open().Start(bigID, "U1", 0, nil)
	wantErr(t, err, KindRefused, "aren't approved")
	rep := r.approveBig()
	wantNext(t, rep, Ready, "start")
	if !reflect.DeepEqual(rep.Eligible, []string{"U1", "U3"}) {
		t.Errorf("eligible = %v", rep.Eligible)
	}

	_, err = r.open().Start(bigID, "", 0, nil)
	wantErr(t, err, KindInvalid, "U1, U3")
	_, err = r.open().Start(bigID, "U9", 0, nil)
	wantErr(t, err, KindInvalid, "no unit")
	_, err = r.open().Start(bigID, "U2", 0, nil)
	wantErr(t, err, KindRefused, "depends on U1")
	must(r.open().Start(bigID, "U1", 0, nil))
	_, err = r.open().Start(bigID, "U3", 0, nil)
	wantErr(t, err, KindRefused, "U1 is active")
	_, err = r.open().Complete(bigID, "U3", 0)
	wantErr(t, err, KindRefused, "only an active unit")
	_, err = r.open().Verify(bigID, "", 0, io.Discard)
	wantErr(t, err, KindRefused, "still has units")

	// A unit needs good evidence, just as Minimal work does.
	r.commit()
	_, err = r.open().Complete(bigID, "U1", 0)
	wantErr(t, err, KindRefused, "hasn't run")
	_, err = r.open().Verify(bigID, "U1", 0, io.Discard)
	wantErr(t, err, KindChecks, "didn't pass")
	r.write("code.txt", "good\n")
	r.commit()
	rep = must(r.open().Verify(bigID, "U1", 0, io.Discard))
	if rep.Next.Command != "layrgo spec complete 001-big U1" {
		t.Errorf("next = %+v", rep.Next)
	}
	rep = must(r.open().Complete(bigID, "U1", 0))
	wantUnits(t, rep, "completed pending pending")
	if rep.Next.Command != "layrgo spec start 001-big U2" {
		t.Errorf("next = %+v", rep.Next)
	}
	r.commit()
	_, err = r.open().Complete(bigID, "", 0)
	wantErr(t, err, KindRefused, "U2, U3")

	// The last unit's results are for the final code, so they count for it all.
	rep = r.do("U2", "U3")
	wantNext(t, rep, Active, "complete")
	r.noProblems()

	// After another change they don't.
	r.write("other.txt", "x")
	r.commit()
	wantNext(t, must(r.open().Status(bigID)), Active, "verify")
	_, err = r.open().Complete(bigID, "", 0)
	wantErr(t, err, KindRefused, "the code changed")
	wantNext(t, must(r.open().Verify(bigID, "", 0, io.Discard)), Active, "complete")
	wantNext(t, must(r.open().Complete(bigID, "", 0)), Completed, "none")
	r.noProblems()
	_, err = r.open().Reopen(bigID, "U1", 0, "late")
	wantErr(t, err, KindRefused, "is completed")
}

func TestPlansThatCantBeApproved(t *testing.T) {
	tests := []struct{ name, old, new, want string }{
		{"no units", "## Units", "## Steps", "no units"},
		{"bad heading", "### U2: Show it", "### Show it", "isn't like"},
		{"twice", "### U2:", "### U1:", "listed twice"},
		{"missing dependency", "Depends on: U1", "Depends on: U7", "U7, which isn't a unit"},
		{"itself", "Depends on: U1", "Depends on: U2", "circular dependency: U2"},
		{"circle", "- Criteria: AC-1\n\n", "- Criteria: AC-1\n- Depends on: U2\n\n", "circular dependency: U1, U2"},
		{"no criteria", "- Criteria: AC-1\n\n", "\n", "U1 has no criteria"},
		{"unknown criterion", "AC-1, AC-2", "AC-1, AC-5", "AC-5"},
		{"unknown check", "Checks: test", "Checks: lint", `"lint"`},
		{"misspelled field", "- Depends on: U1", "- Depends: U1", "the fields are"},
		{"field twice", "- Depends on: U1", "- Depends on: U1\n- Depends on: none", "twice"},
		{"open code block", "# Plan: big", "```\n# Plan", "isn't closed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRepo(t)
			r.createBig()
			r.write(bigPlan, planText)
			r.replace(bigPlan, tt.old, tt.new)
			wantNext(t, ok(t)(r.open().Status(bigID)), Draft, "plan")
			before := r.read(bigState)
			_, err := r.open().Approve(bigID, ApproveOptions{By: "Ana"})
			wantErr(t, err, KindRefused, tt.want)
			if r.read(bigState) != before {
				t.Error("a refused approval changed the state")
			}
		})
	}

	// Every criterion needs a unit.
	r := newRepo(t)
	r.createBig()
	r.write(bigPlan, "## Units\n\n### U1: A\n\n- Criteria: AC-1\n")
	_, err := r.open().Approve(bigID, ApproveOptions{By: "Ana"})
	wantErr(t, err, KindRefused, "no unit covers AC-2")
}

func TestChangingThePlanNeedsANewApproval(t *testing.T) {
	r := approvedBig(t)
	must := ok(t)
	r.do("U1")
	must(r.open().Start(bigID, "U2", 0, nil))
	for _, file := range []string{bigPlan, bigSpec} {
		old := r.read(file)
		r.write(file, old+"\nA note.\n")
		r.commit()
		wantNext(t, must(r.open().Status(bigID)), Active, "approve")
		_, err := r.open().Complete(bigID, "U2", 0)
		wantErr(t, err, KindRefused, "changed after it was approved")
		r.write(file, old)
		r.commit()
	}

	// Notes and titles don't undo finished work. New units join it.
	r.replace(bigPlan, "U1: Store it", "U1: Keep it")
	r.write(bigPlan, r.read(bigPlan)+"\n### U4: More\n\n- Criteria: AC-2\n- Depends on: U2\n")
	wantUnits(t, r.approveBig(), "completed active pending pending")
	r.noProblems()

	// A completed unit can't disappear.
	whole := r.read(bigPlan)
	r.replace(bigPlan, "### U1: Keep it\n\n- Criteria: AC-1\n", "")
	r.replace(bigPlan, "- Depends on: U1\n", "")
	_, err := r.open().Approve(bigID, ApproveOptions{By: "Ana"})
	wantErr(t, err, KindRefused, "drops U1")
	r.write(bigPlan, whole)

	// What AC-1 asks for changed, so U1 isn't finished any more, and neither is
	// U2, which was started on top of it.
	r.replace(bigSpec, "it is kept", "it is kept for a year")
	wantUnits(t, r.approveBig(), "pending pending pending pending")
	r.noProblems()
}

func TestAnActiveUnitCanBeDropped(t *testing.T) {
	r := approvedBig(t)
	ok(t)(r.open().Start(bigID, "U3", 0, nil))
	i := strings.Index(planText, "### U3")
	r.write(bigPlan, planText[:i])
	wantUnits(t, r.approveBig(), "pending pending")
	r.write(bigPlan, planText) // and come back
	wantUnits(t, r.approveBig(), "pending pending pending")
	r.noProblems()
}

func TestARiskStopsAUnitAndItGoesOnAfterApproval(t *testing.T) {
	r := approvedBig(t)
	must := ok(t)
	must(r.open().Start(bigID, "U3", 0, nil))
	_, err := r.open().Start(bigID, "", 0, []string{"logins"})
	wantErr(t, err, KindRefused, "approval")
	rep := must(r.open().Status(bigID))
	wantNext(t, rep, Blocked, "approve")
	if len(rep.Eligible) != 0 {
		t.Errorf("eligible while blocked: %v", rep.Eligible)
	}
	_, err = r.open().Verify(bigID, "U3", 0, io.Discard)
	wantErr(t, err, KindRefused, "blocked")

	rep = r.approveBig()
	if rep.Next.Command != "layrgo spec start 001-big U3" {
		t.Errorf("next = %+v; want U3, which was stopped", rep.Next)
	}
	_, err = r.open().Start(bigID, "U1", 0, nil)
	wantErr(t, err, KindRefused, "U3 is active")
	wantNext(t, must(r.open().Start(bigID, "U3", 0, nil)), Active, "verify")
	r.noProblems()
}

// With every unit completed, there's none to start after a late approval.
func TestALateRiskDoesntStrandFinishedUnits(t *testing.T) {
	r := approvedBig(t)
	r.do("U1", "U2", "U3")
	_, err := r.open().Start(bigID, "", 0, []string{"dependency"})
	wantErr(t, err, KindRefused, "approval")
	wantNext(t, r.approveBig(), Active, "complete")
	wantNext(t, ok(t)(r.open().Complete(bigID, "", 0)), Completed, "none")
	r.noProblems()
}

func TestReopen(t *testing.T) {
	r := approvedBig(t)
	r.do("U1", "U2", "U3")
	_, err := r.open().Reopen(bigID, "U1", 0, " ")
	wantErr(t, err, KindInvalid, "--reason")
	_, err = r.open().Start(bigID, "U1", 0, nil)
	wantErr(t, err, KindRefused, "spec reopen")

	rep := ok(t)(r.open().Reopen(bigID, "U1", 0, "missed a case"))
	wantUnits(t, rep, "pending pending completed") // U2 was built on U1
	wantNext(t, rep, Active, "start")
	_, err = r.open().Reopen(bigID, "U1", 0, "again")
	wantErr(t, err, KindRefused, "only a completed unit")
	r.noProblems()
	wantNext(t, r.do("U1", "U2"), Active, "complete")
	r.noProblems()
}

func TestCancel(t *testing.T) {
	r := approvedBig(t)
	ok(t)(r.open().Start(bigID, "U1", 0, nil))
	_, err := r.open().Cancel(bigID, 0, "")
	wantErr(t, err, KindInvalid, "--reason")
	rep := ok(t)(r.open().Cancel(bigID, 0, "not needed"))
	wantNext(t, rep, Cancelled, "none")
	wantUnits(t, rep, "pending pending pending")
	if !strings.Contains(r.read(bigState), "not needed") || r.read("code.txt") != "good\n" {
		t.Error("the reason wasn't kept, or the code was touched")
	}
	_, err = r.open().Start(bigID, "U1", 0, nil)
	wantErr(t, err, KindRefused, "is cancelled")
	_, err = r.open().Cancel(bigID, 0, "again")
	wantErr(t, err, KindRefused, "is cancelled")
	r.noProblems()

	// Before there's a plan, and for Minimal work waiting for an approval.
	r = newRepo(t)
	r.createBig()
	wantNext(t, ok(t)(r.open().Cancel(bigID, 0, "x")), Cancelled, "none")
	r = newRepo(t)
	r.create("payments")
	wantNext(t, ok(t)(r.open().Cancel(id, 0, "x")), Cancelled, "none")
	r.noProblems()
}

func TestUnlock(t *testing.T) {
	r := newRepo(t)
	r.create()
	ok(t)(r.open().Unlock(id)) // nothing to do

	lock, err := Git{Root: r.root}.LockPath(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = r.open().Unlock(id)
	wantErr(t, err, KindRefused, "may be using it")
	old := time.Now().Add(-time.Minute)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	ok(t)(r.open().Unlock(id))
	ok(t)(r.open().Start(id, "", 0, nil))
}

func TestMinimalWorkHasNoUnits(t *testing.T) {
	r := newRepo(t)
	r.create()
	_, err := r.open().Start(id, "U1", 0, nil)
	wantErr(t, err, KindInvalid, "without separate units")
	_, err = r.open().Reopen(id, "U1", 0, "x")
	wantErr(t, err, KindInvalid, "without separate units")
	_, err = r.open().New(NewOptions{Name: "x", Depth: DepthStandard, Problem: "p", Fix: "f", Criteria: []string{"c"}, Checks: []string{"test"}})
	wantErr(t, err, KindInvalid, "--check")
}

func TestCheckFindsHandEditsInStandardWork(t *testing.T) {
	tests := []struct{ name, file, old, new, want string }{
		{"unit status", bigState, "title: Show it\n    status: pending", "title: Show it\n    status: completed", "history ends at"},
		{"unknown status", bigState, "title: Show it\n    status: pending", "title: Show it\n    status: ready", "unknown status"},
		{"dependency removed", bigState, "depends_on: [U1]", "depends_on: []", "don't match the approved plan.md"},
		{"result", bigState, "result: passed", "result: failed", "U1 is completed, but the check"},
		{"plan edited", bigPlan, "Depends on: U1", "Depends on: none", "the plan changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := approvedBig(t)
			r.do("U1")
			r.replace(tt.file, tt.old, tt.new)
			res, err := r.open().Check()
			if err != nil || len(res.Problems) == 0 || !strings.Contains(res.Problems[0].Problem, tt.want) {
				t.Errorf("check: %+v, %v; want a problem mentioning %q", res, err, tt.want)
			}
		})
	}
}

// A state.yaml written by the M1 build, kept as it was.
func TestM1StateStillWorks(t *testing.T) {
	r := newRepo(t)
	r.write(specOfID, "# Fix it\n\n## Problem\n\np\n\n## Fix\n\nf\n\n## How to check\n\n- **AC-1** it is good\n")
	r.write(stateOfID, `# Written by layrgo. Change it with "layrgo spec" commands, not by hand.
version: 1
id: 001-fix-it
revision: 2
depth: minimal
status: active
risks: []
units:
  - id: U1
    title: Fix it
    status: active
    depends_on: []
    criteria: [AC-1]
    checks: [test]
approvals: []
evidence: []
history:
  - at: 2026-12-07T10:00:00Z
    by: Dev
    to: ready
    reason: created
  - at: 2026-12-07T10:01:00Z
    by: Dev
    from: ready
    to: active
    reason: work started
`)
	r.write("code.txt", "good\n")
	r.commit()
	wantNext(t, ok(t)(r.open().Verify(id, "", 0, io.Discard)), Active, "complete")
	wantNext(t, ok(t)(r.open().Complete(id, "", 0)), Completed, "none")
	if s := r.read(stateOfID); strings.Contains(s, "plan_hash") || strings.Contains(s, "definition") {
		t.Errorf("Minimal state gained Standard fields:\n%s", s)
	}
	r.noProblems()
}
