// Package workflow is the deterministic core of the AI-driven lifecycle: the
// state of each piece of work, the rules for changing it, and the evidence
// that it's done. The CLI is one way in; the rules live here, so every way in
// follows the same ones.
//
// Minimal depth has one unit of work per feature. Standard depth has several,
// defined in plan.md, which can depend on each other.
package workflow

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// StateVersion is the state.yaml format this Layrgo reads and writes.
const StateVersion = 1

// Workflow depths: how much process a piece of work gets.
const (
	DepthMinimal  = "minimal"
	DepthStandard = "standard"
)

// Depths lists the supported ones.
var Depths = []string{DepthMinimal, DepthStandard}

// Status is where a feature, or a unit of work in it, stands.
type Status string

const (
	Draft     Status = "draft"   // features only: waiting for an approval
	Pending   Status = "pending" // units only: not started
	Ready     Status = "ready"
	Active    Status = "active"
	Blocked   Status = "blocked" // was active, now waiting for an approval
	Completed Status = "completed"
	Cancelled Status = "cancelled"
)

// final reports whether the work is over.
func (s Status) final() bool { return s == Completed || s == Cancelled }

// transitions lists every allowed change of a feature's status. Completed
// and Cancelled are final: further changes are a new feature.
var transitions = map[Status][]Status{
	Draft:   {Ready, Cancelled},
	Ready:   {Active, Draft, Cancelled},
	Active:  {Completed, Blocked, Cancelled},
	Blocked: {Ready, Cancelled},
}

// unitStatus is the status of the one unit in a Minimal feature.
var unitStatus = map[Status]Status{
	Draft: Pending, Ready: Ready, Active: Active, Blocked: Blocked, Completed: Completed, Cancelled: Cancelled,
}

// Risks are the kinds of change that need an approval before work starts.
var Risks = []string{"logins", "payments", "personal-data", "data-change", "api-contract", "dependency"}

// Decisions and results.
const (
	Approved = "approved"
	Rejected = "rejected"

	Passed       = "passed"
	Failed       = "failed"
	Inconclusive = "inconclusive" // the check couldn't run to an answer
)

// State is the content of a feature's state.yaml.
type State struct {
	Version   int        `yaml:"version" json:"version"`
	ID        string     `yaml:"id" json:"id"`
	Revision  int        `yaml:"revision" json:"revision"` // goes up on every write
	Depth     string     `yaml:"depth" json:"depth"`
	Status    Status     `yaml:"status" json:"status"`
	Risks     []string   `yaml:"risks,flow" json:"risks"`
	Units     []Unit     `yaml:"units" json:"units"`
	Approvals []Approval `yaml:"approvals" json:"approvals"`
	Evidence  []Evidence `yaml:"evidence" json:"evidence"`
	History   []Event    `yaml:"history" json:"history"`
	// Upgraded is set on work whose status came from its spec.md, when
	// "layrgo update workflow" moved the project to this workflow.
	Upgraded *Upgrade `yaml:"upgraded,omitempty" json:"upgraded,omitempty"`
}

// Upgrade says where upgraded work stood before.
type Upgrade struct {
	From  string    `yaml:"from" json:"from"`   // its status in spec.md
	Track string    `yaml:"track" json:"track"` // light or standard
	At    time.Time `yaml:"at" json:"at"`
}

// Unit is a unit of work.
type Unit struct {
	ID        string   `yaml:"id" json:"id"`
	Title     string   `yaml:"title" json:"title"`
	Status    Status   `yaml:"status" json:"status"`
	DependsOn []string `yaml:"depends_on,flow" json:"depends_on"`
	Criteria  []string `yaml:"criteria,flow" json:"criteria"` // defined in spec.md
	Checks    []string `yaml:"checks,flow" json:"checks"`     // defined in layrgo.yaml
	// Definition identifies what a Standard unit has to deliver.
	Definition string `yaml:"definition,omitempty" json:"-"`
}

// Approval is a decision on one version of the spec, the plan if there is one,
// and the risks known then.
// It records what was said; it can't prove that a person said it.
type Approval struct {
	Gate     string    `yaml:"gate" json:"gate"`
	Decision string    `yaml:"decision" json:"decision"`
	By       string    `yaml:"by" json:"by"`
	At       time.Time `yaml:"at" json:"at"`
	Reason   string    `yaml:"reason,omitempty" json:"reason,omitempty"`
	// Review is the pull request whose approving review this was.
	Review   string   `yaml:"review,omitempty" json:"review,omitempty"`
	Risks    []string `yaml:"risks,flow" json:"risks"`
	SpecHash string   `yaml:"spec_hash" json:"spec_hash"`
	PlanHash string   `yaml:"plan_hash,omitempty" json:"plan_hash,omitempty"`
}

// Evidence is one run of a check. The output isn't kept: it could hold
// secrets.
type Evidence struct {
	Unit     string    `yaml:"unit" json:"unit"` // empty: for the whole feature
	Check    string    `yaml:"check" json:"check"`
	Command  string    `yaml:"command" json:"command"`
	Result   string    `yaml:"result" json:"result"`
	Commit   string    `yaml:"commit" json:"commit"`
	Clean    bool      `yaml:"clean" json:"clean"` // false: uncommitted changes, so provisional
	SpecHash string    `yaml:"spec_hash" json:"spec_hash"`
	At       time.Time `yaml:"at" json:"at"`
}

// Event is one change of status, or a newly recorded risk. With a Unit, it's
// about that unit of a Standard feature.
type Event struct {
	At     time.Time `yaml:"at" json:"at"`
	By     string    `yaml:"by" json:"by"`
	Unit   string    `yaml:"unit,omitempty" json:"unit,omitempty"`
	From   Status    `yaml:"from,omitempty" json:"from,omitempty"`
	To     Status    `yaml:"to" json:"to"`
	Reason string    `yaml:"reason" json:"reason"`
}

// move changes the feature's status, if the rules allow it, and records it.
func (s *State) move(to Status, by, reason string, at time.Time) error {
	if !slices.Contains(transitions[s.Status], to) {
		return refuse("%s is %s; it can't become %s", s.ID, s.Status, to)
	}
	s.History = append(s.History, Event{At: at, By: by, From: s.Status, To: to, Reason: reason})
	s.Status = to
	if s.Depth == DepthStandard {
		return nil // its units have their own status
	}
	for i := range s.Units {
		s.Units[i].Status = unitStatus[to]
	}
	return nil
}

// standingApproval returns by's latest approval at gate if it's the last
// decision, covers this spec and plan, and still lets the work go on.
func (s *State) standingApproval(sp spec, gate, by string) *Approval {
	if len(s.Approvals) == 0 || s.Status == Draft || s.Status == Blocked {
		return nil
	}
	last := s.Approvals[len(s.Approvals)-1]
	if last.Decision != Approved || last.Gate != gate || last.By != by ||
		last.SpecHash != sp.hash || last.PlanHash != sp.plan.hash {
		return nil
	}
	if ok, _ := s.approval(sp, true); !ok {
		return nil
	}
	return &last
}

// approval reports whether work may go on with this version of the spec, and
// why not. Minimal work needs an approval only for its risks, unless always is
// set (guided mode); Standard work always needs one, for its plan too.
func (s *State) approval(sp spec, always bool) (ok bool, why string) {
	standard := s.Depth == DepthStandard
	always = always || standard
	if len(s.Approvals) > 0 {
		last := s.Approvals[len(s.Approvals)-1]
		if last.Decision == Rejected {
			return false, "the last decision was a rejection"
		}
		if len(s.Risks) == 0 && !always {
			return true, ""
		}
		if last.SpecHash != sp.hash {
			return false, "the spec changed after it was approved"
		}
		if standard && last.PlanHash != sp.plan.hash {
			return false, "the plan changed after it was approved"
		}
		for _, r := range s.Risks {
			if !slices.Contains(last.Risks, r) {
				return false, fmt.Sprintf("the risk %q was recorded after the approval", r)
			}
		}
		return true, ""
	}
	switch {
	case standard:
		return false, "the spec and the plan aren't approved yet"
	case always:
		return false, "in guided mode, a person approves every piece of work before it starts"
	}
	if len(s.Risks) == 0 {
		return true, ""
	}
	return false, "it has risks to approve: " + strings.Join(s.Risks, ", ")
}

// newest returns the newest evidence for a check, whichever unit it ran for:
// the same command on the same code gives the same answer.
func (s *State) newest(check string) (Evidence, bool) {
	for i := len(s.Evidence) - 1; i >= 0; i-- {
		if s.Evidence[i].Check == check {
			return s.Evidence[i], true
		}
	}
	return Evidence{}, false
}

// latest returns the newest evidence for a unit's check.
func (s *State) latest(unit, check string) (Evidence, bool) {
	for i := len(s.Evidence) - 1; i >= 0; i-- {
		if e := s.Evidence[i]; e.Unit == unit && e.Check == check {
			return e, true
		}
	}
	return Evidence{}, false
}

const stateHeader = "# Written by layrgo. Change it with \"layrgo spec\" commands, not by hand.\n"

func (s *State) marshal() ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(stateHeader)
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}

// parseState reads state.yaml strictly: an unknown key is an error, since a
// file that only Layrgo writes shouldn't have one.
func parseState(b []byte) (*State, error) {
	var head struct {
		Version int `yaml:"version"`
	}
	if err := yaml.Unmarshal(b, &head); err != nil {
		return nil, err
	}
	if head.Version > StateVersion {
		return nil, fmt.Errorf("it has version %d, and this Layrgo reads version %d; upgrade Layrgo", head.Version, StateVersion)
	}

	var s State
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("it is empty")
		}
		return nil, err
	}
	if err := s.validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

// workIDPattern is a piece of work's id, such as 003-note-tags. The
// commit-msg hook checks it too, with grep -E, so it stays plain ERE.
const workIDPattern = `[0-9]{3,}-[a-z0-9]+(-[a-z0-9]+)*`

var (
	validID     = regexp.MustCompile(`^` + workIDPattern + `$`)
	validCommit = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

// validate checks the state on its own, without the spec or the config.
func (s *State) validate() error {
	var bad []string
	add := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }

	if s.Version != StateVersion {
		add("version %d is not supported", s.Version)
	}
	if !validID.MatchString(s.ID) {
		add("id %q is not like 001-short-name", s.ID)
	}
	if s.Revision < 1 {
		add("revision must be 1 or more")
	}
	if !slices.Contains(Depths, s.Depth) {
		add("depth %q is not supported (only %s)", s.Depth, strings.Join(Depths, " and "))
	}
	wantUnit, known := unitStatus[s.Status]
	if !known {
		add("unknown status %q", s.Status)
	}
	for _, r := range s.Risks {
		if !slices.Contains(Risks, r) {
			add("unknown risk %q", r)
		}
	}

	standard := s.Depth == DepthStandard
	if standard {
		s.validateUnits(add)
	} else if len(s.Units) != 1 {
		add("%s depth has exactly one unit, not %d", DepthMinimal, len(s.Units))
	}
	for _, u := range s.Units {
		if u.ID == "" {
			add("a unit has no id")
		}
		if !standard && known && u.Status != wantUnit {
			add("unit %s is %q while the feature is %q", u.ID, u.Status, s.Status)
		}
		if !standard && len(u.DependsOn) > 0 {
			add("unit %s has dependencies, which %s work can't have", u.ID, DepthMinimal)
		}
		if len(u.Criteria) == 0 {
			add("unit %s has no acceptance criteria", u.ID)
		}
		if len(u.Checks) == 0 {
			add("unit %s has no checks", u.ID)
		}
	}
	for _, a := range s.Approvals {
		if a.Decision != Approved && a.Decision != Rejected {
			add("unknown decision %q", a.Decision)
		}
		if strings.TrimSpace(a.By) == "" {
			add("an approval doesn't say who made it")
		}
	}
	for _, e := range s.Evidence {
		if !slices.Contains([]string{Passed, Failed, Inconclusive}, e.Result) {
			add("unknown check result %q", e.Result)
		}
		if !validCommit.MatchString(e.Commit) {
			add("%q is not a commit", e.Commit)
		}
	}

	// The history has to lead to the status, one allowed step at a time.
	if len(s.History) == 0 {
		add("history is empty")
	} else {
		at := Status("")
		first := true
		for i, h := range s.History {
			if h.Unit != "" && standard {
				continue // checked with the units
			}
			switch {
			case h.Unit != "":
				add("history entry %d is about a unit, which %s work doesn't track", i+1, DepthMinimal)
			case h.From != at:
				add("history entry %d starts from %q, not %q", i+1, h.From, at)
			case first && h.To != Draft && h.To != Ready && s.Upgraded == nil:
				add("history starts at %q", h.To)
			case !first && h.From != h.To && !slices.Contains(transitions[h.From], h.To):
				add("history entry %d goes from %q to %q, which isn't allowed", i+1, h.From, h.To)
			}
			at, first = h.To, false
		}
		if at != s.Status {
			add("status is %q, but the history ends at %q", s.Status, at)
		}
	}

	if len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	return nil
}
