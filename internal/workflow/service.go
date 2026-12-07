package workflow

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/samznd/layrgo/internal/project"
)

// Service runs the workflow's use cases on one repository.
type Service struct {
	root string
	cfg  project.Config
	repo Repo
	run  Runner
	now  func() time.Time
}

// Open returns the Service for the adopted repository at root.
func Open(root string) (*Service, error) {
	cfg, ok, err := project.LoadConfig(root)
	if err != nil {
		return nil, invalid("%v", err)
	}
	if !ok {
		return nil, invalid("no %s here; run this from the root of a repository set up with \"layrgo adopt\"", project.ConfigFile)
	}
	if !cfg.Adopted {
		// Its skills keep the status in spec.md; a second one would disagree.
		return nil, invalid("\"layrgo spec\" doesn't support projects made with \"layrgo init\" yet; their status is in each spec.md, and the sdd skill reads it")
	}
	return &Service{
		root: root,
		cfg:  cfg,
		repo: Git{Root: root},
		run:  RunShell,
		now:  func() time.Time { return time.Now().UTC().Truncate(time.Second) },
	}, nil
}

// NewOptions describe a new piece of work.
type NewOptions struct {
	Name     string // short-name, for the id
	Title    string // defaults to the name in words
	Problem  string
	Fix      string
	Criteria []string
	Risks    []string
	Checks   []string // defaults to every check in layrgo.yaml
}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// New records a piece of work. Without risks it's ready to start; with any, it
// waits for an approval.
func (s *Service) New(o NewOptions) (*Report, error) {
	for _, p := range []*string{&o.Title, &o.Problem, &o.Fix} {
		*p = strings.TrimSpace(*p)
	}
	if !validName.MatchString(o.Name) || len(o.Name) > 60 {
		return nil, invalid("name %q must be lowercase words joined by hyphens, like fix-note-order", o.Name)
	}
	if o.Title == "" {
		words := strings.ReplaceAll(o.Name, "-", " ")
		o.Title = strings.ToUpper(words[:1]) + words[1:]
	}
	if strings.ContainsAny(o.Title, "\r\n") {
		return nil, invalid("the title must be one line")
	}
	if o.Problem == "" || o.Fix == "" {
		return nil, invalid("say what's wrong (--problem) and what will change (--fix)")
	}
	if len(o.Criteria) == 0 {
		return nil, invalid("give at least one acceptance criterion (--ac), something a person or a test can check")
	}
	for i, c := range o.Criteria {
		if c = strings.TrimSpace(c); c == "" || strings.ContainsAny(c, "\r\n") {
			return nil, invalid("each acceptance criterion must be one line of text")
		}
		o.Criteria[i] = c
	}
	risks, err := checkRisks(nil, o.Risks)
	if err != nil {
		return nil, err
	}
	if len(o.Checks) == 0 {
		for _, c := range s.cfg.Checks {
			o.Checks = append(o.Checks, c.Name)
		}
	}
	for _, c := range o.Checks {
		if _, ok := s.cfg.Check(c); !ok {
			return nil, invalid("there is no check %q in %s", c, project.ConfigFile)
		}
	}
	slices.Sort(o.Checks)
	o.Checks = slices.Compact(o.Checks)

	ids, err := s.folders()
	if err != nil {
		return nil, err
	}
	id := fmt.Sprintf("%03d-%s", nextNumber(ids), o.Name)
	text := renderSpec(id, o)
	sp, err := parseSpec([]byte(text))
	if err != nil {
		return nil, invalid("the spec can't be used: %v", err)
	}
	if len(sp.criteria) != len(o.Criteria) {
		return nil, invalid("the problem or fix contains its own %q section; leave that out", criteriaHeading)
	}

	status := Ready
	if len(risks) > 0 {
		status = Draft
	}
	st := &State{
		Version: StateVersion, ID: id, Revision: 1, Depth: DepthMinimal, Status: status, Risks: risks,
		Units: []Unit{{
			ID: "U1", Title: o.Title, Status: unitStatus[status],
			DependsOn: []string{}, Criteria: sp.criteria, Checks: o.Checks,
		}},
		Approvals: []Approval{}, Evidence: []Evidence{},
		History: []Event{{At: s.now(), By: s.repo.User(), To: status, Reason: "created"}},
	}
	if err := st.validate(); err != nil {
		return nil, invalid("%v", err)
	}
	if err := s.create(st, text); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// checkRisks adds the new risks to the known ones, in a fixed order.
func checkRisks(known, added []string) ([]string, error) {
	for _, r := range added {
		if !slices.Contains(Risks, r) {
			return nil, invalid("unknown risk %q (allowed: %s)", r, strings.Join(Risks, ", "))
		}
	}
	out := []string{}
	for _, r := range Risks {
		if slices.Contains(known, r) || slices.Contains(added, r) {
			out = append(out, r)
		}
	}
	return out, nil
}

// open loads a feature for a change. revision is the one the caller last saw,
// or 0 not to check.
func (s *Service) open(ref string, revision int) (*State, spec, error) {
	id, err := s.resolve(ref)
	if err != nil {
		return nil, spec{}, err
	}
	st, sp, err := s.load(id)
	if err != nil {
		return nil, spec{}, err
	}
	if revision != 0 && revision != st.Revision {
		return nil, spec{}, stale("%s is at revision %d, not %d; look at it again before changing it", id, st.Revision, revision)
	}
	if st.Status == Completed {
		return nil, spec{}, refuse("%s is completed; record further changes as new work", id)
	}
	// Minimal depth has one unit, so it covers whatever the spec asks for.
	st.Units[0].Criteria = sp.criteria
	return st, sp, nil
}

// ApproveOptions are the inputs of Approve.
type ApproveOptions struct {
	Revision int
	By       string
	Reject   bool
	Reason   string
}

// Approve records a person's decision on the spec as it is now.
func (s *Service) Approve(ref string, o ApproveOptions) (*Report, error) {
	o.By, o.Reason = strings.TrimSpace(o.By), strings.TrimSpace(o.Reason)
	if o.By == "" {
		return nil, invalid("say who decided (--by)")
	}
	if o.Reject && o.Reason == "" {
		return nil, invalid("say why it's rejected (--reason)")
	}
	st, sp, err := s.open(ref, o.Revision)
	if err != nil {
		return nil, err
	}

	decision := Approved
	if o.Reject {
		decision = Rejected
	}
	st.Approvals = append(st.Approvals, Approval{
		Gate: "spec", Decision: decision, By: o.By, At: s.now(), Reason: o.Reason,
		Risks: append([]string{}, st.Risks...), SpecHash: sp.hash,
	})

	to := st.Status
	switch {
	case !o.Reject && (st.Status == Draft || st.Status == Blocked):
		to = Ready
	case o.Reject && st.Status == Ready:
		to = Draft
	case o.Reject && st.Status == Active:
		to = Blocked
	}
	if to != st.Status {
		if err := st.move(to, o.By, "spec "+decision, s.now()); err != nil {
			return nil, err
		}
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// Start begins work. Any risks given are recorded first; a risk found while
// the work is active stops it until it's approved.
func (s *Service) Start(ref string, revision int, newRisks []string) (*Report, error) {
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	risks, err := checkRisks(st.Risks, newRisks)
	if err != nil {
		return nil, err
	}
	by := s.repo.User()
	if len(risks) > len(st.Risks) {
		st.Risks = risks
		reason := "risk recorded: " + strings.Join(newRisks, ", ")
		switch st.Status {
		case Ready:
			err = st.move(Draft, by, reason, s.now())
		case Active:
			err = st.move(Blocked, by, reason, s.now())
		default: // already waiting for an approval
			st.History = append(st.History, Event{At: s.now(), By: by, From: st.Status, To: st.Status, Reason: reason})
		}
		if err != nil {
			return nil, err
		}
		if err := s.save(st); err != nil {
			return nil, err
		}
		return nil, refuse("recorded the risk on %s. It needs an approval before work goes on", st.ID)
	}

	if st.Status == Active {
		return nil, refuse("work on %s has already started", st.ID)
	}
	if ok, why := st.approval(sp.hash); !ok {
		return nil, refuse("%s needs an approval before work starts: %s", st.ID, why)
	}
	if err := st.move(Active, by, "work started", s.now()); err != nil {
		return nil, err
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// Verify runs the unit's checks and records how each went. The report comes
// back even when a check fails.
func (s *Service) Verify(ref string, revision int, output io.Writer) (*Report, error) {
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	if st.Status != Active {
		return nil, refuse("%s is %s; only active work can be verified", st.ID, st.Status)
	}
	unit := st.Units[0]
	for _, name := range unit.Checks {
		if _, ok := s.cfg.Check(name); !ok {
			return nil, invalid("%s needs the check %q, which isn't in %s", st.ID, name, project.ConfigFile)
		}
	}

	allPassed := true
	for _, name := range unit.Checks {
		check, _ := s.cfg.Check(name)
		head, cleanBefore, err := s.snapshot()
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(output, "→ %s: %s\n", name, check.Run)
		result := s.run(s.root, check.Run, output)
		headAfter, cleanAfter, err := s.snapshot()
		if err != nil {
			return nil, err
		}
		allPassed = allPassed && result == Passed
		st.Evidence = append(st.Evidence, Evidence{
			Unit: unit.ID, Check: name, Command: check.Run, Result: result, Commit: head,
			// A check that changes files or commits didn't test one fixed version.
			Clean:    cleanBefore && cleanAfter && head == headAfter,
			SpecHash: sp.hash, At: s.now(),
		})
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	// The spec may have been edited while the checks ran.
	_, sp, err = s.load(st.ID)
	if err != nil {
		return nil, err
	}
	rep, err := s.report(st, sp)
	if err == nil && !allPassed {
		err = &Error{Kind: KindChecks, Msg: "a check didn't pass"}
	}
	return rep, err
}

func (s *Service) snapshot() (head string, clean bool, err error) {
	if head, err = s.repo.Head(); err != nil {
		return "", false, invalid("%v", err)
	}
	dirty, err := s.repo.Dirty()
	return head, len(dirty) == 0, err
}

// Complete finishes the work, if every check passed on the code as it is now.
func (s *Service) Complete(ref string, revision int) (*Report, error) {
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	if st.Status != Active {
		return nil, refuse("%s is %s; only active work can be completed", st.ID, st.Status)
	}
	if ok, why := st.approval(sp.hash); !ok {
		return nil, refuse("%s needs an approval before it can be completed: %s", st.ID, why)
	}
	dirty, err := s.repo.Dirty()
	if err != nil {
		return nil, err
	}
	if len(dirty) > 0 {
		return nil, refuse("there are uncommitted changes (%s); commit them, then run \"layrgo spec verify %s\"", list(dirty), st.ID)
	}
	checks, err := s.checkReports(st, sp)
	if err != nil {
		return nil, err
	}
	for _, c := range checks {
		if c.State != Passed {
			return nil, refuse("%s can't be completed: the check %q %s", st.ID, c.Name, c.Why)
		}
	}
	if err := st.move(Completed, s.repo.User(), "every check passed", s.now()); err != nil {
		return nil, err
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// list shortens a list of files for a message.
func list(files []string) string {
	const most = 5
	if len(files) > most {
		return fmt.Sprintf("%s and %d more", strings.Join(files[:most], ", "), len(files)-most)
	}
	return strings.Join(files, ", ")
}
