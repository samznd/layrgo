package workflow

import (
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/samznd/layrgo/v2/internal/project"
)

// DoneOptions are the inputs of Done.
type DoneOptions struct {
	Ref  string // the work; empty means the one piece of work not finished
	Unit string // Standard work: the unit; empty means the one that can be done now
	// New records small work first. It must carry no risk: risky work is
	// recorded, and approved, before its code is written.
	New      *NewOptions
	Revision int
	// NoCommit leaves the state Layrgo changed uncommitted.
	NoCommit bool
	Output   io.Writer // the checks' output
}

// Done takes committed code to completed in one step: it records small work
// if asked, starts what isn't started, runs the checks that aren't current,
// completes the unit or the work, and then the whole work when its last unit
// is done, and commits the state it changed. It stops where a step can't go
// on, with the reason, and completes nothing a check didn't pass for.
func (s *Service) Done(o DoneOptions) (*Report, error) {
	if o.Output == nil {
		o.Output = io.Discard
	}
	dirty, err := s.repo.Dirty()
	if err != nil {
		return nil, err
	}
	if len(dirty) > 0 {
		return nil, refuse("commit your changes first (%s); \"layrgo done\" checks committed code", list(dirty))
	}

	ref := o.Ref
	if o.New != nil {
		if ref != "" {
			return nil, invalid("give the id of recorded work, or what the new work is, not both")
		}
		if err := s.canRecordAtDone(*o.New); err != nil {
			return nil, err
		}
		rep, err := s.New(*o.New)
		if err != nil {
			return nil, err
		}
		// The checks run on the committed code; the record is committed with
		// the result, once the work is completed.
		ref = rep.ID
	}
	if ref == "" {
		if ref, err = s.unfinished(); err != nil {
			return nil, err
		}
	}

	rep, unit, doneErr := s.done(ref, o)
	if rep == nil || o.NoCommit {
		return rep, doneErr
	}
	if doneErr != nil {
		// Nothing is committed until the work completes: the record stays as
		// it is, uncommitted, for the next run.
		folder := path.Join(FeaturesDir, rep.ID)
		if out, err := (Git{Root: s.root}).run("status", "--porcelain", "--", folder); err == nil && strings.TrimSpace(out) != "" {
			rep.Note = "nothing was committed; the record in " + folder + " stays uncommitted until the work is completed"
		}
		return rep, doneErr
	}
	msg := "layrgo: " + rep.ID + " completed"
	if rep.Status != Completed {
		msg = "layrgo: " + target(rep.ID, unit) + " completed"
	}
	if err := (Git{Root: s.root}).commitPaths(rep.ID, msg, path.Join(FeaturesDir, rep.ID)); err != nil {
		if doneErr == nil {
			doneErr = invalid("%s is recorded, but its state couldn't be committed (%v); commit %s yourself", rep.ID, err, path.Join(FeaturesDir, rep.ID))
		}
	}
	return rep, doneErr
}

// canRecordAtDone refuses new work that has to be approved before its code
// is written.
func (s *Service) canRecordAtDone(n NewOptions) error {
	how := `record it with "layrgo spec new" before writing the code`
	switch {
	case n.Depth != "" && n.Depth != DepthMinimal:
		return refuse("larger work has a plan a person approves before the code; %s", how)
	case len(n.Risks) > 0:
		return refuse("work with a risk (%s) needs a person's approval before its code; %s", strings.Join(n.Risks, ", "), how)
	case s.guided():
		return refuse("in guided mode every piece of work is approved before its code; %s", how)
	}
	return nil
}

// unfinished returns the one piece of work that isn't completed or cancelled.
func (s *Service) unfinished() (string, error) {
	ids, err := s.folders()
	if err != nil {
		return "", err
	}
	var open []string
	for _, id := range ids {
		if !s.hasState(id) {
			continue
		}
		st, _, err := s.load(id)
		if err != nil {
			return "", err
		}
		if !st.Status.final() {
			open = append(open, id)
		}
	}
	switch len(open) {
	case 0:
		return "", invalid(`there's no work in progress. Say what this change is: layrgo done --new <short-name> --problem "..." --fix "..." --ac "..."`)
	case 1:
		return open[0], nil
	}
	return "", invalid("more than one piece of work is in progress (%s); say which one", strings.Join(open, ", "))
}

// done finishes the recorded work ref. It returns the unit it was about.
func (s *Service) done(ref string, o DoneOptions) (*Report, string, error) {
	st, sp, err := s.open(ref, o.Revision)
	if err != nil {
		return nil, "", err
	}
	if ok, why := s.approval(st, sp); !ok || st.Status == Draft || st.Status == Blocked {
		// An approving pull request review counts.
		r, noReview := s.reviewApproval(st)
		if r.By != "" {
			if _, err := s.Approve(st.ID, ApproveOptions{Revision: st.Revision, By: r.By, Review: r.URL}); err != nil {
				return nil, "", err
			}
			if o.Output != nil {
				fmt.Fprintf(o.Output, "Approved by %s's review of %s\n", r.By, r.URL)
			}
			if st, sp, err = s.open(st.ID, 0); err != nil {
				return nil, "", err
			}
		} else {
			if why == "" {
				why = "it's waiting for one"
			}
			if noReview != "" {
				why += " (" + noReview + ")"
			}
			rep, err := s.report(st, sp)
			if err != nil {
				return nil, "", err
			}
			return rep, "", refuse("%s needs a person's approval first: %s. A person runs \"layrgo done %s\" or \"layrgo spec approve %s\" at a terminal and approves it, or approves its pull request", st.ID, why, st.ID, st.ID)
		}
	}

	unit := ""
	if st.Depth == DepthStandard {
		if unit, err = pickUnit(st, o.Unit); err != nil {
			return nil, "", err
		}
	} else if o.Unit != "" {
		return nil, "", invalid("%s is minimal work, which has no units", st.ID)
	}

	if unit != "" || st.Status == Ready {
		if u := activeID(st); unit == "" || u != unit {
			if _, err := s.Start(st.ID, unit, 0, nil); err != nil {
				return nil, unit, err
			}
		}
	}
	if rep, err := s.finishScope(st.ID, unit, o.Output); err != nil || unit == "" {
		return s.orStatus(st.ID, rep), unit, err
	}

	// The unit is done; the whole work too, once no unit is left.
	if st, _, err = s.load(st.ID); err != nil {
		return nil, unit, err
	}
	if len(st.openUnits()) > 0 {
		rep, err := s.Status(st.ID)
		return rep, unit, err
	}
	rep, err := s.finishScope(st.ID, "", o.Output)
	return s.orStatus(st.ID, rep), unit, err
}

// orStatus is rep, or when a step gave none, where the work stands now.
func (s *Service) orStatus(id string, rep *Report) *Report {
	if rep != nil {
		return rep
	}
	if rep, err := s.Status(id); err == nil {
		return rep
	}
	return nil
}

// finishScope verifies a unit, or the whole work, unless its checks are
// already current, and completes it.
func (s *Service) finishScope(id, unit string, output io.Writer) (*Report, error) {
	st, sp, err := s.load(id)
	if err != nil {
		return nil, err
	}
	var u *Unit
	if unit != "" {
		if u, err = st.unit(unit); err != nil {
			return nil, err
		}
	} else if st.Depth == DepthMinimal {
		unit = st.Units[0].ID
	}
	checks, err := s.checkReports(st, u, sp)
	if err != nil {
		return nil, err
	}
	for _, c := range checks {
		if c.State != Passed {
			if rep, err := s.Verify(id, scopeUnit(st, unit), 0, output); err != nil {
				return rep, err
			}
			break
		}
	}
	return s.Complete(id, scopeUnit(st, unit), 0)
}

// scopeUnit is the unit argument Verify and Complete take: none for minimal
// work, whose one unit is the whole.
func scopeUnit(st *State, unit string) string {
	if st.Depth == DepthMinimal {
		return ""
	}
	return unit
}

// pickUnit chooses the unit of Standard work that Done is about: the one
// asked for, the active one, or the only one that can start. With every unit
// completed it's none: the whole work is left.
func pickUnit(st *State, asked string) (string, error) {
	if asked != "" {
		return asked, nil
	}
	if a := activeID(st); a != "" {
		return a, nil
	}
	if len(st.openUnits()) == 0 {
		return "", nil
	}
	switch can := st.eligible(); len(can) {
	case 0:
		return "", refuse("%s has no unit that can be done now: %s wait for others", st.ID, strings.Join(st.openUnits(), ", "))
	case 1:
		return can[0], nil
	default:
		return "", invalid("say which unit of %s this is; %s can be done now", st.ID, strings.Join(can, ", "))
	}
}

func activeID(st *State) string {
	if a := st.activeUnit(); a != nil {
		return a.ID
	}
	return ""
}

// commitPaths commits what changed under paths, and nothing else that's
// staged, tied to the work id. Nothing changed is no error.
func (g Git) commitPaths(id, msg string, paths ...string) error {
	if _, err := g.run(append([]string{"add", "--"}, paths...)...); err != nil {
		return err
	}
	out, err := g.run(append([]string{"status", "--porcelain", "--"}, paths...)...)
	if err != nil || strings.TrimSpace(out) == "" {
		return err
	}
	_, err = g.run(append([]string{"commit", "-q", "-m", msg, "-m", WorkTrailer + ": " + id, "--"}, paths...)...)
	return err
}

// ReviewOnly reports whether only pull request reviews count as approvals.
func (s *Service) ReviewOnly() bool { return s.cfg.Approval == project.ApprovalReview }

// User is who Git says is making the changes here.
func (s *Service) User() string { return s.repo.User() }

// Uncommitted lists the uncommitted changes that "layrgo done" refuses to
// go on with.
func (s *Service) Uncommitted() ([]string, error) {
	return s.repo.Dirty()
}
