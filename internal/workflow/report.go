package workflow

import (
	"fmt"
	"slices"
)

// What a check's latest evidence is worth now, besides Passed, Failed and
// Inconclusive.
const (
	NotRun      = "not_run"
	Provisional = "provisional" // passed, but with uncommitted changes
	OutOfDate   = "out_of_date" // passed, but something changed since
)

// Report is where a feature stands and what comes next, worked out from the
// files alone. Its JSON form is the --json output.
type Report struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Status   Status        `json:"status"`
	Depth    string        `json:"depth"`
	Revision int           `json:"revision"`
	Risks    []string      `json:"risks"`
	Spec     string        `json:"spec"`
	Plan     string        `json:"plan,omitempty"`  // Standard only
	Units    []UnitReport  `json:"units,omitempty"` // Standard only
	Eligible []string      `json:"eligible_units"`  // units that can be started now
	Checks   []CheckReport `json:"checks"`          // what the whole feature needs
	Next     Next          `json:"next"`
	// Note says why a command changed nothing, such as an approval that was
	// already recorded.
	Note string `json:"note,omitempty"`
}

// UnitReport is where one unit of a Standard feature stands.
type UnitReport struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Status    Status        `json:"status"`
	DependsOn []string      `json:"depends_on"`
	Criteria  []string      `json:"criteria"`
	Checks    []CheckReport `json:"checks"`
}

// CheckReport is what's known about one required check.
type CheckReport struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Why    string `json:"why,omitempty"` // when State isn't passed
	Commit string `json:"commit,omitempty"`
}

// Next is the next step.
type Next struct {
	Action  string `json:"action"` // plan, approve, start, commit, verify, complete or none
	Who     string `json:"who"`    // person, agent or nobody
	Why     string `json:"why"`
	Command string `json:"command,omitempty"`
}

// Status reports on one feature.
func (s *Service) Status(ref string) (*Report, error) {
	id, err := s.resolve(ref)
	if err != nil {
		return nil, err
	}
	st, sp, err := s.load(id)
	if err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// List reports on every feature that has a state.
func (s *Service) List() ([]*Report, error) {
	ids, err := s.folders()
	if err != nil {
		return nil, err
	}
	reports := []*Report{}
	for _, id := range ids {
		if !s.hasState(id) {
			continue
		}
		r, err := s.Status(id)
		if err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, nil
}

func (s *Service) report(st *State, sp spec) (*Report, error) {
	r := &Report{
		ID: st.ID, Title: sp.title, Status: st.Status, Depth: st.Depth, Revision: st.Revision,
		Risks: append([]string{}, st.Risks...), Spec: FeaturesDir + "/" + st.ID + "/" + specFile,
		Eligible: []string{},
	}
	var err error
	if r.Checks, err = s.checkReports(st, nil, sp); err != nil {
		return nil, err
	}
	approved, why := s.approval(st, sp)
	if st.Depth == DepthStandard {
		r.Plan = FeaturesDir + "/" + st.ID + "/" + planFile
		for i := range st.Units {
			u := &st.Units[i]
			checks, err := s.checkReports(st, u, sp)
			if err != nil {
				return nil, err
			}
			r.Units = append(r.Units, UnitReport{
				ID: u.ID, Title: u.Title, Status: u.Status,
				DependsOn: u.DependsOn, Criteria: u.Criteria, Checks: checks,
			})
		}
		if approved && (st.Status == Ready || st.Status == Active) {
			r.Eligible = st.eligible()
		}
	} else if st.Status == Ready && approved {
		r.Eligible = append(r.Eligible, st.Units[0].ID)
	}
	r.Next, err = s.next(st, sp, r, approved, why)
	return r, err
}

func (s *Service) next(st *State, sp spec, r *Report, approved bool, why string) (Next, error) {
	switch {
	case st.Status.final():
		return Next{Action: "none", Who: "nobody", Why: "the work is " + string(st.Status)}, nil
	case !approved && st.Depth == DepthStandard && sp.plan.err != nil:
		return Next{Action: "plan", Who: "agent", Why: fmt.Sprintf("%s can't be approved yet: %v", r.Plan, sp.plan.err)}, nil
	case st.Status == Draft || st.Status == Blocked || !approved:
		if why == "" {
			why = "it's waiting for an approval"
		}
		return Next{Action: "approve", Who: "person", Why: why, Command: fmt.Sprintf(`layrgo spec approve %s --by "<name>"`, st.ID)}, nil
	case st.Depth == DepthStandard && len(r.Eligible) > 0:
		why := "nothing is in the way of " + r.Eligible[0]
		if st.activeUnit() != nil {
			why = r.Eligible[0] + " was stopped, and can go on"
		}
		return Next{Action: "start", Who: "agent", Why: why + ": write it, commit, then run this", Command: "layrgo done " + target(st.ID, r.Eligible[0])}, nil
	case st.Status == Ready:
		return Next{Action: "start", Who: "agent", Why: "nothing is in the way: write the code, commit, then run this", Command: "layrgo done " + st.ID}, nil
	}

	// Active: finish the unit being worked on, or the whole feature.
	if st.Depth == DepthStandard {
		for _, u := range r.Units {
			if u.Status == Active {
				return s.finish(target(st.ID, u.ID), u.Checks)
			}
		}
	}
	return s.finish(st.ID, r.Checks)
}

// finish is the next step towards completing what, a feature or a unit.
func (s *Service) finish(what string, checks []CheckReport) (Next, error) {
	verify := Next{Action: "verify", Who: "agent", Command: "layrgo done " + what}
	i := slices.IndexFunc(checks, func(c CheckReport) bool { return c.State != Passed && c.State != Provisional })
	if i >= 0 {
		verify.Why = fmt.Sprintf("the check %q %s", checks[i].Name, checks[i].Why)
		if st := checks[i].State; st == Failed || st == Inconclusive {
			verify.Why += "; deal with the cause first"
		}
		return verify, nil
	}
	dirty, err := s.repo.Dirty()
	if err != nil {
		return Next{}, err
	}
	if len(dirty) > 0 {
		return Next{Action: "commit", Who: "agent", Why: "completing needs the checks to pass on committed code; uncommitted: " + list(dirty), Command: "layrgo done " + what + " (after committing)"}, nil
	}
	if i := slices.IndexFunc(checks, func(c CheckReport) bool { return c.State == Provisional }); i >= 0 {
		verify.Why = fmt.Sprintf("the check %q %s", checks[i].Name, checks[i].Why)
		return verify, nil
	}
	return Next{Action: "complete", Who: "agent", Why: "every check passed on this code", Command: "layrgo done " + what}, nil
}

// checkReports works out what the newest evidence is worth for each check that
// unit u needs, or the whole feature when u is nil. For finished work that's
// what it was worth then: later commits don't undo it.
func (s *Service) checkReports(st *State, u *Unit, sp spec) ([]CheckReport, error) {
	names, find, over := st.allChecks(), st.newest, st.Status.final()
	if u != nil {
		names, over = u.Checks, over || u.Status == Completed
		find = func(check string) (Evidence, bool) { return st.latest(u.ID, check) }
	}
	out := []CheckReport{}
	for _, name := range names {
		c := CheckReport{Name: name}
		e, ok := find(name)
		if !ok {
			c.State, c.Why = NotRun, "hasn't run"
			out = append(out, c)
			continue
		}
		c.State, c.Commit = e.Result, e.Commit
		switch {
		case e.Result == Failed:
			c.Why = "failed"
		case e.Result == Inconclusive:
			c.Why = "couldn't run to an answer"
		case !e.Clean:
			c.State, c.Why = Provisional, "ran with uncommitted changes"
		case !over:
			why, err := s.outOfDate(e, sp)
			if err != nil {
				return nil, err
			}
			if why != "" {
				c.State, c.Why = OutOfDate, why
			}
		}
		out = append(out, c)
	}
	return out, nil
}

func (s *Service) outOfDate(e Evidence, sp spec) (why string, err error) {
	if e.SpecHash != sp.hash {
		return "is out of date: the spec changed since it ran", nil
	}
	if check, ok := s.cfg.Check(e.Check); !ok || check.Run != e.Command {
		return "is out of date: its command changed since it ran", nil
	}
	changed, err := s.repo.ChangedSince(e.Commit)
	if err != nil {
		return "", err
	}
	if changed {
		return "is out of date: the code changed since it ran", nil
	}
	return "", nil
}

// Problem is something wrong with one feature's files.
type Problem struct {
	ID      string `json:"id"`
	Problem string `json:"problem"`
}

// CheckResult is the outcome of Check.
type CheckResult struct {
	Checked  []string  `json:"checked"`
	Problems []Problem `json:"problems"`

	// Set by CheckBranch: the base branch, the files the branch changes,
	// and the work completed on the branch that was checked on them.
	Base    string   `json:"base,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Covered []string `json:"covered,omitempty"`
	// Uncommitted lists files with changes that aren't committed, which the
	// branch check doesn't look at.
	Uncommitted []string `json:"uncommitted,omitempty"`
}

// Check looks for files that can't be used or contradict each other, such as
// work marked completed without evidence. It needs no Git history, so it works
// in a shallow CI checkout.
func (s *Service) Check() (*CheckResult, error) {
	ids, err := s.folders()
	if err != nil {
		return nil, err
	}
	res := &CheckResult{Checked: []string{}, Problems: []Problem{}}
	for _, id := range ids {
		if !s.hasState(id) {
			continue
		}
		res.Checked = append(res.Checked, id)
		for _, p := range s.problems(id) {
			res.Problems = append(res.Problems, Problem{ID: id, Problem: p})
		}
	}
	return res, nil
}

func (s *Service) problems(id string) []string {
	st, sp, err := s.load(id)
	if err != nil {
		return []string{err.Error()}
	}
	if st.Status == Cancelled {
		return nil
	}
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	approved, why := s.approval(st, sp)
	if !approved && (st.Status == Active || st.Status == Completed) {
		add("it's %s without a valid approval: %s", st.Status, why)
	}
	if approved && st.Depth == DepthStandard && !sameUnits(st.Units, sp.plan.units) {
		add("its units don't match the approved %s", planFile)
	}
	for _, u := range st.Units {
		for _, name := range u.Checks {
			if _, ok := s.cfg.Check(name); !ok && st.Status != Completed {
				add("it needs the check %q, which isn't in layrgo.yaml", name)
			}
			if st.Depth != DepthStandard || u.Status != Completed || st.Upgraded != nil && len(st.Evidence) == 0 {
				continue
			}
			if e, ok := st.latest(u.ID, name); !ok || e.Result != Passed || !e.Clean {
				add("%s is completed, but the check %q didn't pass on committed code for it", u.ID, name)
			}
		}
	}
	if st.Status != Completed {
		return out
	}
	if st.Upgraded != nil && len(st.Evidence) == 0 {
		return out // completed before the upgrade, when no check results were kept
	}
	if st.Depth == DepthMinimal && !slices.Equal(st.Units[0].Criteria, sp.criteria) {
		add("its acceptance criteria changed after it was completed")
	}
	for _, name := range st.allChecks() {
		e, ok := st.newest(name)
		switch {
		case !ok:
			add("it's completed, but the check %q never ran", name)
		case e.Result != Passed || !e.Clean:
			add("it's completed, but the check %q didn't pass on committed code", name)
		case e.SpecHash != sp.hash:
			add("the spec changed after the check %q ran", name)
		}
	}
	return out
}

// sameUnits reports whether the state's units are the plan's.
func sameUnits(state, plan []Unit) bool {
	return slices.EqualFunc(state, plan, func(a, b Unit) bool {
		return a.ID == b.ID && a.Definition == b.Definition &&
			slices.Equal(a.DependsOn, b.DependsOn) && slices.Equal(a.Criteria, b.Criteria) &&
			(len(b.Checks) == 0 || slices.Equal(a.Checks, b.Checks))
	})
}
