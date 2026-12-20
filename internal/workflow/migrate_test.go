package workflow

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/samznd/layrgo/v2/internal/project"
)

// oldSpec is a spec.md as the sdd-specify skill wrote it before "layrgo spec".
func oldSpec(id, status, track, spec, plan, verification string) string {
	criteria := "## Acceptance criteria\n\n- **AC-1** Given a note, when it's saved, then it is good.\n- **AC-2** Given two notes, when listed, then the newest is first.\n"
	if track == "light" {
		criteria = "## How to check\n\n- **AC-1** it is good\n"
	}
	return fmt.Sprintf(`---
id: %s
status: %s   # draft | spec-approved | plan-approved | implementing | verified | done
scope: backend
track: %s
approved:
  spec: %s
  plan: %s
  verification: %s
---

# Notes

## Why

Because.

%s
## Out of scope

- Nothing.
`, id, status, track, spec, plan, verification, criteria)
}

const oldPlan = "# Plan: Notes\n\n## Design\n\nA table.\n\n## Risks\n\nNone.\n"

// upgradedRepo is a repository whose layrgo.yaml is already upgraded, holding
// one feature written before it.
func upgradedRepo(t *testing.T, status, track, spec, plan, verification string) (*repo, string) {
	t.Helper()
	r := newRepo(t)
	id := "003-notes"
	dir := "specs/features/" + id + "/"
	r.write(dir+"spec.md", oldSpec(id, status, track, spec, plan, verification))
	if track == "standard" && status != "draft" {
		r.write(dir+"plan.md", oldPlan)
		r.write(dir+"tasks.md", "# Tasks\n\n- [ ] **T1** Do it — _AC-1, AC-2_\n")
	}
	r.write("code.txt", "good\n")
	r.commit()
	return r, id
}

func (r *repo) migrate() *Migration {
	r.Helper()
	cfg, _, err := project.LoadConfig(r.root)
	if err != nil {
		r.Fatal(err)
	}
	m, err := MigrateFeatures(r.root, cfg, time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC))
	if err != nil {
		r.Fatal(err)
	}
	return m
}

func TestMigrateEveryStatus(t *testing.T) {
	tests := []struct {
		status, track      string
		spec, plan, verif  string
		want               Status
		depth, next, units string
	}{
		{"draft", "light", "", "", "", Draft, DepthMinimal, "approve", ""}, // gate 1 hadn't passed
		{"spec-approved", "light", "2026-12-01", "", "", Ready, DepthMinimal, "start", ""},
		{"implementing", "light", "2026-12-01", "", "", Active, DepthMinimal, "complete", ""},
		{"verified", "light", "2026-12-01", "", "", Active, DepthMinimal, "complete", ""},
		{"done", "light", "2026-12-01", "", "2026-12-03", Completed, DepthMinimal, "none", ""},
		{"draft", "standard", "", "", "", Draft, DepthStandard, "plan", ""},
		{"spec-approved", "standard", "2026-12-01", "", "", Draft, DepthStandard, "plan", ""},
		{"plan-approved", "standard", "2026-12-01", "2026-12-02", "", Ready, DepthStandard, "start", "pending"},
		{"implementing", "standard", "2026-12-01", "2026-12-02", "", Active, DepthStandard, "complete", "active"},
		{"verified", "standard", "2026-12-01", "2026-12-02", "", Active, DepthStandard, "complete", "active"},
		{"done", "standard", "2026-12-01", "2026-12-02", "2026-12-03", Completed, DepthStandard, "none", "completed"},
	}
	for _, tt := range tests {
		t.Run(tt.track+"/"+tt.status, func(t *testing.T) {
			r, id := upgradedRepo(t, tt.status, tt.track, tt.spec, tt.plan, tt.verif)
			m := r.migrate()
			if len(m.Features) != 1 || m.Features[0].Outcome != Migrated || m.Features[0].To != tt.want || m.Features[0].Depth != tt.depth {
				t.Fatalf("features = %+v", m.Features)
			}
			if err := ApplyWrites(r.root, m.Writes); err != nil {
				t.Fatal(err)
			}
			dir := "specs/features/" + id + "/"
			spec := r.read(dir + "spec.md")
			if strings.Contains(spec, "status:") || strings.Contains(spec, "approved:") || !strings.Contains(spec, "scope: backend") || !strings.Contains(spec, "layrgo spec status "+id) {
				t.Errorf("spec.md:\n%s", spec)
			}
			r.noProblems()

			// The work goes on from where it was: commit, then follow "next".
			r.commit()
			if tt.next == "complete" {
				wantNext(t, ok(t)(r.open().Status(id)), Active, "verify")
				unit := ""
				if tt.depth == DepthStandard {
					unit = "U1"
				}
				ok(t)(r.open().Verify(id, unit, 0, io.Discard))
				ok(t)(r.open().Complete(id, unit, 0))
				r.commit()
				if unit != "" {
					ok(t)(r.open().Complete(id, "", 0))
				}
				tt.want, tt.next = Completed, "none"
				if unit != "" {
					tt.units = "completed"
				}
			}
			rep := ok(t)(r.open().Status(id))
			wantNext(t, rep, tt.want, tt.next)
			if got := unitStatuses(rep); got != tt.units {
				t.Errorf("units = %q, want %q", got, tt.units)
			}
			r.noProblems()

			// Running it again changes nothing.
			if m := r.migrate(); len(m.Writes) != 0 || m.Features[0].Outcome != Skipped {
				t.Errorf("second run: %+v", m)
			}
		})
	}
}

func TestMigrateKeepsApprovalDates(t *testing.T) {
	r, id := upgradedRepo(t, "implementing", "standard", "2026-12-01", "2026-12-02", "")
	if err := ApplyWrites(r.root, r.migrate().Writes); err != nil {
		t.Fatal(err)
	}
	st, sp, err := r.open().load(id)
	if err != nil {
		t.Fatal(err)
	}
	a := st.Approvals[0]
	if len(st.Approvals) != 1 || a.By != UpgradedBy || a.At.Format(time.DateOnly) != "2026-12-02" || a.PlanHash != sp.plan.hash {
		t.Errorf("approvals = %+v", st.Approvals)
	}
	plan := r.read("specs/features/" + id + "/plan.md")
	if !strings.HasPrefix(plan, oldPlan[:len(oldPlan)-1]) || !strings.Contains(plan, "### U1: Notes\n\n- Criteria: AC-1, AC-2") || !strings.Contains(plan, "[tasks.md](tasks.md)") {
		t.Errorf("plan.md:\n%s", plan)
	}
	if st.Upgraded == nil || st.Upgraded.From != "implementing" {
		t.Errorf("upgraded = %+v", st.Upgraded)
	}

	// Changing the plan afterwards needs a real approval.
	r.replace("specs/features/"+id+"/plan.md", "A table.", "Two tables.")
	wantNext(t, ok(t)(r.open().Status(id)), Active, "approve")
}

func TestMigrateLeavesWhatItCantMove(t *testing.T) {
	tests := []struct {
		name, status, track, spec, plan, verif, want string
	}{
		{"no spec date", "spec-approved", "light", "", "", "", "no spec approval date"},
		{"no plan date", "implementing", "standard", "2026-12-01", "", "", "no plan approval date"},
		{"no verification date", "done", "light", "2026-12-01", "", "", "no verification approval date"},
		{"bad date", "implementing", "light", "yesterday", "", "", "isn't like"},
		{"unknown status", "paused", "light", "2026-12-01", "", "", `"paused"`},
		{"unknown track", "draft", "heavy", "", "", "", `"heavy"`},
		{"plan on light", "plan-approved", "light", "2026-12-01", "2026-12-02", "", "no plan"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := upgradedRepo(t, tt.status, tt.track, tt.spec, tt.plan, tt.verif)
			m := r.migrate()
			if len(m.Writes) != 0 || m.Features[0].Outcome != Left || !strings.Contains(m.Features[0].Problem, tt.want) {
				t.Errorf("%+v, want it left because %q", m.Features, tt.want)
			}
		})
	}

	r := newRepo(t)
	r.write("specs/features/004-x/spec.md", "# No frontmatter\n")
	r.write("specs/features/005-y/spec.md", oldSpec("005-y", "draft", "light", "", "", "")+"")
	r.replace("specs/features/005-y/spec.md", "- **AC-1** it is good\n", "")
	r.write("specs/features/006-z/notes.txt", "not a feature")
	m := r.migrate()
	if len(m.Features) != 2 || !strings.Contains(m.Features[0].Problem, "no frontmatter") || !strings.Contains(m.Features[1].Problem, "no acceptance criteria") {
		t.Errorf("%+v", m.Features)
	}
}

func TestMigrateKeepsLineEndings(t *testing.T) {
	r, id := upgradedRepo(t, "spec-approved", "light", "2026-12-01", "", "")
	path := "specs/features/" + id + "/spec.md"
	r.write(path, strings.ReplaceAll(r.read(path), "\n", "\r\n"))
	if err := ApplyWrites(r.root, r.migrate().Writes); err != nil {
		t.Fatal(err)
	}
	if s := strings.ReplaceAll(r.read(path), "\r\n", ""); strings.Contains(s, "\n") {
		t.Errorf("mixed line endings:\n%q", r.read(path))
	}
	wantNext(t, ok(t)(r.open().Status(id)), Ready, "start")
}

func TestApplyWritesRefusesChangedFiles(t *testing.T) {
	r, id := upgradedRepo(t, "draft", "light", "", "", "")
	m := r.migrate()
	r.replace("specs/features/"+id+"/spec.md", "Because.", "Changed.")
	if err := ApplyWrites(r.root, m.Writes); err == nil || !strings.Contains(err.Error(), "changed meanwhile") {
		t.Errorf("err = %v", err)
	}
}
