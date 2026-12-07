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
	Eligible []string      `json:"eligible_units"` // units that can be started now
	Checks   []CheckReport `json:"checks"`
	Next     Next          `json:"next"`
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
	Action  string `json:"action"` // approve, start, commit, verify, complete or none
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
	if r.Checks, err = s.checkReports(st, sp); err != nil {
		return nil, err
	}
	approved, why := st.approval(sp.hash)
	if st.Status == Ready && approved {
		r.Eligible = append(r.Eligible, st.Units[0].ID)
	}
	r.Next, err = s.next(st, r.Checks, approved, why)
	return r, err
}

func (s *Service) next(st *State, checks []CheckReport, approved bool, why string) (Next, error) {
	approve := Next{Action: "approve", Who: "person", Why: why, Command: fmt.Sprintf(`layrgo spec approve %s --by "<name>"`, st.ID)}
	switch {
	case st.Status == Completed:
		return Next{Action: "none", Who: "nobody", Why: "the work is completed"}, nil
	case st.Status == Draft || st.Status == Blocked || !approved:
		if approve.Why == "" {
			approve.Why = "it's waiting for an approval"
		}
		return approve, nil
	case st.Status == Ready:
		return Next{Action: "start", Who: "agent", Why: "nothing is in the way", Command: "layrgo spec start " + st.ID}, nil
	}

	// Active.
	verify := Next{Action: "verify", Who: "agent", Command: "layrgo spec verify " + st.ID}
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
		return Next{Action: "commit", Who: "agent", Why: "completing needs the checks to pass on committed code; uncommitted: " + list(dirty)}, nil
	}
	if i := slices.IndexFunc(checks, func(c CheckReport) bool { return c.State == Provisional }); i >= 0 {
		verify.Why = fmt.Sprintf("the check %q %s", checks[i].Name, checks[i].Why)
		return verify, nil
	}
	return Next{Action: "complete", Who: "agent", Why: "every check passed on this code", Command: "layrgo spec complete " + st.ID}, nil
}

// checkReports works out what the latest evidence for each check is worth. For
// completed work that's what it was worth then: later commits don't undo it.
func (s *Service) checkReports(st *State, sp spec) ([]CheckReport, error) {
	out := []CheckReport{}
	for _, u := range st.Units {
		for _, name := range u.Checks {
			c := CheckReport{Name: name}
			e, ok := st.latest(u.ID, name)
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
			case st.Status == Completed:
			default:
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
	var out []string
	if st.Status == Active || st.Status == Completed {
		if ok, why := st.approval(sp.hash); !ok {
			out = append(out, fmt.Sprintf("it's %s without a valid approval: %s", st.Status, why))
		}
	}
	for _, name := range st.Units[0].Checks {
		if _, ok := s.cfg.Check(name); !ok && st.Status != Completed {
			out = append(out, fmt.Sprintf("it needs the check %q, which isn't in layrgo.yaml", name))
		}
	}
	if st.Status != Completed {
		return out
	}
	if !slices.Equal(st.Units[0].Criteria, sp.criteria) {
		out = append(out, "its acceptance criteria changed after it was completed")
	}
	for _, u := range st.Units {
		for _, name := range u.Checks {
			e, ok := st.latest(u.ID, name)
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("it's completed, but the check %q never ran", name))
			case e.Result != Passed || !e.Clean:
				out = append(out, fmt.Sprintf("it's completed, but the check %q didn't pass on committed code", name))
			case e.SpecHash != sp.hash:
				out = append(out, fmt.Sprintf("the spec changed after the check %q ran", name))
			}
		}
	}
	return out
}
