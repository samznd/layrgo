package workflow

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// unitTransitions lists every allowed change of a Standard unit's status. A
// unit stays active while its feature is blocked, so that a new session knows
// which one to go on with.
var unitTransitions = map[Status][]Status{
	Pending:   {Active},
	Active:    {Completed, Pending},
	Completed: {Pending},
}

// unit returns the unit with this id.
func (s *State) unit(id string) (*Unit, error) {
	var ids []string
	for i := range s.Units {
		if s.Units[i].ID == id {
			return &s.Units[i], nil
		}
		ids = append(ids, s.Units[i].ID)
	}
	if len(ids) == 0 {
		return nil, refuse("%s has no units yet; they come from %s once it's approved", s.ID, planFile)
	}
	return nil, invalid("%s has no unit %q (it has %s)", s.ID, id, strings.Join(ids, ", "))
}

// activeUnit returns the unit being worked on, or nil.
func (s *State) activeUnit() *Unit {
	for i := range s.Units {
		if s.Units[i].Status == Active {
			return &s.Units[i]
		}
	}
	return nil
}

// openUnits lists the units that aren't completed.
func (s *State) openUnits() []string {
	var out []string
	for _, u := range s.Units {
		if u.Status != Completed {
			out = append(out, u.ID)
		}
	}
	return out
}

// waitsFor lists the units u depends on that aren't completed.
func (s *State) waitsFor(u Unit) []string {
	var out []string
	for _, o := range s.Units {
		if slices.Contains(u.DependsOn, o.ID) && o.Status != Completed {
			out = append(out, o.ID)
		}
	}
	return out
}

// eligible lists the units that can be started, if the feature allows work.
func (s *State) eligible() []string {
	out := []string{}
	if u := s.activeUnit(); u != nil {
		if s.Status == Ready { // it was stopped, and can go on
			out = append(out, u.ID)
		}
		return out
	}
	for _, u := range s.Units {
		if u.Status == Pending && len(s.waitsFor(u)) == 0 {
			out = append(out, u.ID)
		}
	}
	return out
}

func (s *State) moveUnit(u *Unit, to Status, by, reason string, at time.Time) error {
	if !slices.Contains(unitTransitions[u.Status], to) {
		return refuse("%s is %s; it can't become %s", u.ID, u.Status, to)
	}
	s.History = append(s.History, Event{At: at, By: by, Unit: u.ID, From: u.Status, To: to, Reason: reason})
	u.Status = to
	return nil
}

// settle reopens every unit that was started on top of one that isn't
// completed any more.
func (s *State) settle(by string, at time.Time) error {
	for again := true; again; {
		again = false
		for i := range s.Units {
			u := &s.Units[i]
			if waits := s.waitsFor(*u); u.Status != Pending && len(waits) > 0 {
				if err := s.moveUnit(u, Pending, by, "it depends on "+strings.Join(waits, ", "), at); err != nil {
					return err
				}
				again = true
			}
		}
	}
	return nil
}

// takePlan makes the approved plan's units the feature's units. Finished work
// stays finished, unless what the unit has to deliver changed.
func (s *State) takePlan(p plan, allChecks []string, by string, at time.Time) error {
	for i := range s.Units {
		old := &s.Units[i]
		if slices.ContainsFunc(p.units, func(u Unit) bool { return u.ID == old.ID }) {
			continue
		}
		switch old.Status {
		case Completed:
			return refuse("the plan drops %s, which is completed; reopen it first, or keep it in the plan", old.ID)
		case Active:
			if err := s.moveUnit(old, Pending, by, "dropped from the plan", at); err != nil {
				return err
			}
		}
	}

	units := make([]Unit, 0, len(p.units))
	var changed []string
	for _, u := range p.units {
		u.Status = Pending
		if len(u.Checks) == 0 {
			u.Checks = slices.Clone(allChecks)
		}
		if i := slices.IndexFunc(s.Units, func(o Unit) bool { return o.ID == u.ID }); i >= 0 {
			old := s.Units[i]
			u.Status = old.Status
			if old.Status == Completed {
				if old.Definition == u.Definition {
					u.Checks = old.Checks // the ones it was completed with
				} else {
					changed = append(changed, u.ID)
				}
			}
		}
		units = append(units, u)
	}
	s.Units = units
	for _, id := range changed {
		u, err := s.unit(id)
		if err != nil {
			return err
		}
		if err := s.moveUnit(u, Pending, by, "its criteria, dependencies or checks changed", at); err != nil {
			return err
		}
	}
	return s.settle(by, at)
}

// allChecks lists every check the feature's units need, once each.
func (s *State) allChecks() []string {
	var out []string
	for _, u := range s.Units {
		for _, c := range u.Checks {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// validateUnits checks the units of a Standard feature.
func (s *State) validateUnits(add func(format string, args ...any)) {
	if len(s.Units) == 0 {
		if s.Status != Draft && s.Status != Cancelled {
			add("it's %s without any units", s.Status)
		}
		return
	}
	if err := checkUnits(s.Units); err != nil {
		add("%v", err)
		return
	}
	active := 0
	for _, u := range s.Units {
		if u.Status == Active {
			active++
		}
		if _, known := unitTransitions[u.Status]; !known {
			add("unit %s has the unknown status %q", u.ID, u.Status)
		}
		if waits := s.waitsFor(u); u.Status != Pending && len(waits) > 0 {
			add("unit %s is %s, but it depends on %s", u.ID, u.Status, strings.Join(waits, ", "))
		}
		at := Pending
		for i, h := range s.History {
			if h.Unit != u.ID {
				continue
			}
			if h.From != at || !slices.Contains(unitTransitions[h.From], h.To) {
				add("history entry %d takes unit %s from %q to %q, which isn't allowed there", i+1, u.ID, h.From, h.To)
			}
			at = h.To
		}
		if at != u.Status {
			add("unit %s is %q, but its history ends at %q", u.ID, u.Status, at)
		}
	}
	if active > 1 {
		add("%d units are active; only one can be", active)
	}
	if open := s.openUnits(); s.Status == Completed && len(open) > 0 {
		add("it's completed, but %s isn't", strings.Join(open, ", "))
	}
}

// Cancel ends work that won't be finished. It leaves the code alone.
func (s *Service) Cancel(ref string, revision int, reason string) (*Report, error) {
	if reason = strings.TrimSpace(reason); reason == "" {
		return nil, invalid("say why it's cancelled (--reason)")
	}
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	by := s.repo.User()
	if u := st.activeUnit(); u != nil && st.Depth == DepthStandard {
		if err := st.moveUnit(u, Pending, by, "the feature was cancelled", s.now()); err != nil {
			return nil, err
		}
	}
	if err := st.move(Cancelled, by, reason, s.now()); err != nil {
		return nil, err
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

// Reopen takes back a unit's completion, and that of every unit built on it.
func (s *Service) Reopen(ref, unit string, revision int, reason string) (*Report, error) {
	if reason = strings.TrimSpace(reason); reason == "" {
		return nil, invalid("say why it's reopened (--reason)")
	}
	st, sp, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	if err := needsUnits(st); err != nil {
		return nil, err
	}
	u, err := st.unit(unit)
	if err != nil {
		return nil, err
	}
	if u.Status != Completed {
		return nil, refuse("%s is %s; only a completed unit can be reopened", u.ID, u.Status)
	}
	by := s.repo.User()
	if err := st.moveUnit(u, Pending, by, reason, s.now()); err != nil {
		return nil, err
	}
	if err := st.settle(by, s.now()); err != nil {
		return nil, err
	}
	if err := s.save(st); err != nil {
		return nil, err
	}
	return s.report(st, sp)
}

func needsUnits(st *State) error {
	if st.Depth != DepthStandard {
		return invalid("%s is %s work, without separate units; leave the unit out", st.ID, st.Depth)
	}
	return nil
}

// target names a feature, or one of its units, in a command.
func target(id, unit string) string {
	return strings.TrimSpace(fmt.Sprintf("%s %s", id, unit))
}
