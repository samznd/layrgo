package workflow

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/samznd/layrgo/v2/internal/project"
)

// Service runs the workflow's use cases on one repository.
type Service struct {
	root string
	cfg  project.Config
	repo Repo
	run  Runner
	now  func() time.Time
	// reviews, when set, finds pull request reviews that can approve work.
	reviews Reviews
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
	if !cfg.Tracked() {
		// Its skills keep the status in spec.md; a second one would disagree.
		return nil, invalid("this project keeps each feature's status in its spec.md. To have \"layrgo spec\" keep it, run \"layrgo update workflow\" first")
	}
	return &Service{
		root:    root,
		cfg:     cfg,
		repo:    Git{Root: root},
		run:     RunShell,
		now:     func() time.Time { return time.Now().UTC().Truncate(time.Second) },
		reviews: GitHubReviews,
	}, nil
}

// NewOptions describe a new piece of work.
type NewOptions struct {
	Name     string // short-name, for the id
	Depth    string // defaults to minimal
	Title    string // defaults to the name in words
	Problem  string
	Fix      string
	Criteria []string
	Risks    []string
	Checks   []string // Minimal only; defaults to every check in layrgo.yaml
}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// New records a piece of work. Minimal work without risks is ready to start;
// anything else waits for an approval.
func (s *Service) New(o NewOptions) (*Report, error) {
	for _, p := range []*string{&o.Title, &o.Problem, &o.Fix} {
		*p = strings.TrimSpace(*p)
	}
	if o.Depth == "" {
		o.Depth = DepthMinimal
	}
	if !slices.Contains(Depths, o.Depth) {
		return nil, invalid("unknown depth %q (allowed: %s)", o.Depth, strings.Join(Depths, ", "))
	}
	if o.Depth == DepthStandard && len(o.Checks) > 0 {
		return nil, invalid("%s work lists the checks for each unit in %s; leave out --check", o.Depth, planFile)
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
		o.Checks = s.configChecks()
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
	if len(risks) > 0 || o.Depth == DepthStandard || s.guided() {
		status = Draft
	}
	st := &State{
		Version: StateVersion, ID: id, Revision: 1, Depth: o.Depth, Status: status, Risks: risks,
		Units: []Unit{{
			ID: "U1", Title: o.Title, Status: unitStatus[status],
			DependsOn: []string{}, Criteria: sp.criteria, Checks: o.Checks,
		}},
		Approvals: []Approval{}, Evidence: []Evidence{},
		History: []Event{{At: s.now(), By: s.repo.User(), To: status, Reason: "created"}},
	}
	if o.Depth == DepthStandard {
		st.Units = []Unit{} // they come from the plan
		if sp.plan, err = s.loadPlan(id, sp); err != nil {
			return nil, err
		}
	}
	if err := st.validate(); err != nil {
		return nil, invalid("%v", err)
	}
	if err := s.create(st, text); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// guided reports whether the project is in guided mode, where every piece of
// work waits for a person's approval.
func (s *Service) guided() bool { return s.cfg.SDD.Mode == "guided" }

func (s *Service) approval(st *State, sp spec) (bool, string) {
	return st.approval(sp, s.guided())
}

// configChecks lists the names of the checks in layrgo.yaml, sorted.
func (s *Service) configChecks() []string {
	var out []string
	for _, c := range s.cfg.Checks {
		out = append(out, c.Name)
	}
	slices.Sort(out)
	return out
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
	if st.Status.final() {
		return nil, spec{}, refuse("%s is %s; record further changes as new work", id, st.Status)
	}
	if st.Depth == DepthMinimal {
		// Its one unit covers whatever the spec asks for.
		st.Units[0].Criteria = sp.criteria
	}
	return st, sp, nil
}

// ApproveOptions are the inputs of Approve.
type ApproveOptions struct {
	Revision int
	By       string
	Reject   bool
	Reason   string
	Review   string // the pull request whose review this is, if it is one
}

// Approve records a person's decision on the spec, and for Standard work the
// plan, as they are now.
func (s *Service) Approve(ref string, o ApproveOptions) (*Report, error) {
	o.By, o.Reason = strings.TrimSpace(o.By), strings.TrimSpace(o.Reason)
	if o.By == "" {
		return nil, invalid("say who decided (--by)")
	}
	if o.Reject && o.Reason == "" {
		return nil, invalid("say why it's rejected (--reason)")
	}
	if s.ReviewOnly() && !o.Reject && o.Review == "" {
		return nil, refuse("%s: approvals here count only from pull request reviews (approval: review in %s); approve the branch's pull request, then run \"layrgo done\"", ref, project.ConfigFile)
	}
	st, sp, err := s.open(ref, o.Revision)
	if err != nil {
		return nil, err
	}

	decision, gate := Approved, "spec"
	if o.Reject {
		decision = Rejected
	}
	if st.Depth == DepthStandard {
		gate = "plan"
		if !o.Reject {
			if sp.plan.err != nil {
				return nil, refuse("%s can't be approved, because of its %s: %v", st.ID, planFile, sp.plan.err)
			}
			if err := st.takePlan(sp.plan, s.configChecks(), o.By, s.now()); err != nil {
				return nil, err
			}
		}
	}
	// The same person approving the same spec, plan and risks again, while
	// that approval still stands, changes nothing.
	if prev := st.standingApproval(sp, gate, o.By); !o.Reject && prev != nil {
		rep, err := s.report(st, sp)
		if err != nil {
			return nil, err
		}
		rep.Note = fmt.Sprintf("already approved by %s at %s; nothing new was recorded", prev.By, prev.At.Format(time.RFC3339))
		return rep, nil
	}
	st.Approvals = append(st.Approvals, Approval{
		Gate: gate, Decision: decision, By: o.By, At: s.now(), Reason: o.Reason, Review: o.Review,
		Risks: append([]string{}, st.Risks...), SpecHash: sp.hash, PlanHash: sp.plan.hash,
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
		if err := st.move(to, o.By, gate+" "+decision, s.now()); err != nil {
			return nil, err
		}
	}
	// With every unit completed there's none to start; only finishing is left.
	if st.Depth == DepthStandard && st.Status == Ready && len(st.openUnits()) == 0 {
		if err := st.move(Active, o.By, "every unit is completed", s.now()); err != nil {
			return nil, err
		}
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// Start begins work, on one unit if it's Standard. Any risks given are recorded first; a risk found while
// the work is active stops it until it's approved.
func (s *Service) Start(ref, unit string, revision int, newRisks []string) (*Report, error) {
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

	if unit != "" {
		if err := needsUnits(st); err != nil {
			return nil, err
		}
	}
	if st.Depth == DepthMinimal && st.Status == Active {
		return nil, refuse("work on %s has already started", st.ID)
	}
	if ok, why := s.approval(st, sp); !ok {
		return nil, refuse("%s needs an approval before work starts: %s", st.ID, why)
	}
	if st.Depth == DepthStandard {
		if err := s.startUnit(st, unit, by); err != nil {
			return nil, err
		}
	}
	if st.Status != Active {
		if err := st.move(Active, by, "work started", s.now()); err != nil {
			return nil, err
		}
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

func (s *Service) startUnit(st *State, id, by string) error {
	if id == "" {
		if can := st.eligible(); len(can) > 0 {
			return invalid("say which unit to start; %s can be", strings.Join(can, ", "))
		}
		return refuse("%s has no unit to start now", st.ID)
	}
	u, err := st.unit(id)
	if err != nil {
		return err
	}
	if a := st.activeUnit(); a != nil && a.ID != u.ID {
		return refuse("%s is active; complete it before starting %s", a.ID, u.ID)
	}
	switch {
	case u.Status == Completed:
		return refuse("%s is completed; to change it, run \"layrgo spec reopen %s --reason ...\"", u.ID, target(st.ID, u.ID))
	case u.Status == Active && st.Status == Active:
		return refuse("work on %s has already started", u.ID)
	case u.Status == Active:
		return nil // it was stopped, and goes on
	}
	if waits := st.waitsFor(*u); len(waits) > 0 {
		return refuse("%s can't start yet: it depends on %s", u.ID, strings.Join(waits, ", "))
	}
	return st.moveUnit(u, Active, by, "work started", s.now())
}

// scope returns the checks that verify and complete are about: a unit's, or
// the whole feature's.
func (s *Service) scope(st *State, unit string) (*Unit, []string, error) {
	if unit == "" {
		if open := st.openUnits(); st.Depth == DepthStandard && len(open) > 0 {
			return nil, nil, refuse("%s still has units to complete: %s. Name the unit you mean, or complete them first", st.ID, strings.Join(open, ", "))
		}
		return nil, st.allChecks(), nil
	}
	if err := needsUnits(st); err != nil {
		return nil, nil, err
	}
	u, err := st.unit(unit)
	if err != nil {
		return nil, nil, err
	}
	if u.Status != Active {
		return nil, nil, refuse("%s is %s; only an active unit can be verified or completed", u.ID, u.Status)
	}
	return u, u.Checks, nil
}

// Verify runs the checks of a unit, or of the whole feature, and records how
// each went. The report comes back even when a check fails.
func (s *Service) Verify(ref, unit string, revision int, output io.Writer) (*Report, error) {
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	if st.Status != Active {
		return nil, refuse("%s is %s; only active work can be verified", st.ID, st.Status)
	}
	_, checks, err := s.scope(st, unit)
	if err != nil {
		return nil, err
	}
	if st.Depth == DepthMinimal {
		unit = st.Units[0].ID
	}
	for _, name := range checks {
		if _, ok := s.cfg.Check(name); !ok {
			return nil, invalid("%s needs the check %q, which isn't in %s", st.ID, name, project.ConfigFile)
		}
	}

	// Where the checks run: here, unless untracked files could take part.
	// Then a clean checkout of the commit, so only committed code counts.
	dir, inCheckout := s.root, false
	head, clean, err := s.snapshot()
	if err != nil {
		return nil, err
	}
	if clean && s.cfg.Untracked != project.UntrackedIgnore {
		untracked, err := s.repo.Untracked()
		if err != nil {
			return nil, err
		}
		if len(untracked) > 0 {
			d, remove, err := (Git{Root: s.root}).checkout(head)
			if err != nil {
				return nil, invalid("can't make a clean checkout to run the checks in (%v); commit or remove the untracked files (%s), or set \"untracked: ignore\" in %s", err, list(untracked), project.ConfigFile)
			}
			defer remove()
			dir, inCheckout = d, true
			fmt.Fprintf(output, "Running the checks in a clean checkout of %s, because of untracked files (%s)\n", head[:min(7, len(head))], list(untracked))
		}
	}

	allPassed := true
	for _, name := range checks {
		check, _ := s.cfg.Check(name)
		head, cleanBefore, err := s.snapshot()
		if err != nil {
			return nil, err
		}
		untrackedBefore, err := s.repo.Untracked()
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(output, "→ %s: %s\n", name, check.Run)
		result := s.run(dir, check.Run, output)
		headAfter, cleanAfter, err := s.snapshot()
		if err != nil {
			return nil, err
		}
		untrackedAfter, err := s.repo.Untracked()
		if err != nil {
			return nil, err
		}
		// New files from the check, read by the check, aren't committed code.
		cleanAfter = cleanAfter && slices.Equal(untrackedBefore, untrackedAfter)
		allPassed = allPassed && result == Passed
		// A check that changes files or commits didn't test one fixed version.
		// In a checkout, what happens here doesn't reach it.
		ok := cleanBefore && cleanAfter && head == headAfter
		if inCheckout {
			ok = head == headAfter
		}
		st.Evidence = append(st.Evidence, Evidence{
			Unit: unit, Check: name, Command: check.Run, Result: result, Commit: head,
			Clean: ok, SpecHash: sp.hash, At: s.now(),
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

// Complete finishes a unit, or the whole feature, if every check it needs
// passed on the code as it is now.
func (s *Service) Complete(ref, unit string, revision int) (*Report, error) {
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	if st.Status != Active {
		return nil, refuse("%s is %s; only active work can be completed", st.ID, st.Status)
	}
	if ok, why := s.approval(st, sp); !ok {
		return nil, refuse("%s needs an approval before it can be completed: %s", st.ID, why)
	}
	u, _, err := s.scope(st, unit)
	if err != nil {
		return nil, err
	}
	what := target(st.ID, unit)
	dirty, err := s.repo.Dirty()
	if err != nil {
		return nil, err
	}
	if len(dirty) > 0 {
		return nil, refuse("there are uncommitted changes (%s); commit them, then run \"layrgo done %s\"", list(dirty), what)
	}
	checks, err := s.checkReports(st, u, sp)
	if err != nil {
		return nil, err
	}
	for _, c := range checks {
		if c.State != Passed {
			return nil, refuse("%s can't be completed: the check %q %s", what, c.Name, c.Why)
		}
	}
	if u != nil {
		err = st.moveUnit(u, Completed, s.repo.User(), "every check passed", s.now())
	} else {
		err = st.move(Completed, s.repo.User(), "every check passed", s.now())
	}
	if err != nil {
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
