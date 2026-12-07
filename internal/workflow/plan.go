package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// plan is what the workflow needs from a Standard feature's plan.md.
type plan struct {
	units []Unit // without a status; Checks is empty when the plan lists none
	hash  string
	err   error // why the plan can't be approved
}

const unitsHeading = "## Units"

var (
	validUnit   = regexp.MustCompile(`^U[1-9][0-9]*$`)
	unitHeading = regexp.MustCompile(`^### (U[1-9][0-9]*): +(\S.*)$`)
	unitField   = regexp.MustCompile(`^\s*[-*]\s+\**([A-Za-z][A-Za-z ]*?)\**:\**(.*)$`)
)

// parsePlan reads the units, and checks them against each other and the spec.
func parsePlan(b []byte, sp spec) plan {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	sum := sha256.Sum256(b)
	p := plan{hash: hex.EncodeToString(sum[:])}
	if p.units, p.err = parseUnits(string(b)); p.err != nil {
		return p
	}
	p.err = checkPlan(p.units, sp)
	for i := range p.units {
		p.units[i].Definition = definition(p.units[i], sp)
	}
	return p
}

func parseUnits(text string) ([]Unit, error) {
	var (
		units           []Unit
		fields          map[string]bool
		inUnits, fenced bool
	)
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
			inUnits = strings.TrimSpace(line) == unitsHeading
			continue
		}
		if !inUnits {
			continue
		}
		if strings.HasPrefix(line, "### ") {
			m := unitHeading.FindStringSubmatch(line)
			if m == nil {
				return nil, fmt.Errorf("the heading %q isn't like \"### U1: Short title\"", line)
			}
			units = append(units, Unit{
				ID: m[1], Title: strings.TrimSpace(m[2]),
				DependsOn: []string{}, Criteria: []string{}, Checks: []string{},
			})
			fields = map[string]bool{}
			continue
		}
		m := unitField.FindStringSubmatch(line)
		if m == nil || len(units) == 0 {
			continue
		}
		u := &units[len(units)-1]
		name := strings.ToLower(m[1])
		var into *[]string
		switch name {
		case "criteria":
			into = &u.Criteria
		case "depends on":
			into = &u.DependsOn
		case "checks":
			into = &u.Checks
		default:
			// A misspelled field would silently drop a rule.
			for _, start := range []string{"crit", "depend", "check"} {
				if strings.HasPrefix(name, start) {
					return nil, fmt.Errorf("%s has %q; the fields are Criteria, Depends on and Checks", u.ID, m[1])
				}
			}
			continue
		}
		if fields[name] {
			return nil, fmt.Errorf("%s lists %q twice", u.ID, m[1])
		}
		fields[name] = true
		*into = splitList(m[2])
	}
	if fenced {
		return nil, errors.New("a ``` code block isn't closed")
	}
	if len(units) == 0 {
		return nil, fmt.Errorf("it has no units; list them under %q, each with a heading like \"### U1: Short title\" and a line like \"- Criteria: AC-1\"", unitsHeading)
	}
	return units, nil
}

// splitList reads "U1, `U2`" as a sorted list, and "none" as an empty one.
func splitList(s string) []string {
	out := []string{}
	for _, v := range strings.Split(s, ",") {
		v = strings.Trim(v, " \t`*")
		if v != "" && !strings.EqualFold(v, "none") {
			out = append(out, v)
		}
	}
	// By length first, so AC-2 comes before AC-10.
	slices.SortFunc(out, func(a, b string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
	return slices.Compact(out)
}

func checkPlan(units []Unit, sp spec) error {
	if err := checkUnits(units); err != nil {
		return err
	}
	covered := map[string]bool{}
	for _, u := range units {
		if len(u.Criteria) == 0 {
			return fmt.Errorf("%s has no criteria; add a line like \"- Criteria: AC-1\"", u.ID)
		}
		for _, c := range u.Criteria {
			if !slices.Contains(sp.criteria, c) {
				return fmt.Errorf("%s lists %s, which isn't in %s", u.ID, c, specFile)
			}
			covered[c] = true
		}
	}
	for _, c := range sp.criteria {
		if !covered[c] {
			return fmt.Errorf("no unit covers %s", c)
		}
	}
	return nil
}

// checkUnits checks the units' ids and dependencies.
func checkUnits(units []Unit) error {
	byID := map[string]Unit{}
	for _, u := range units {
		if !validUnit.MatchString(u.ID) {
			return fmt.Errorf("the unit id %q isn't like U1", u.ID)
		}
		if _, ok := byID[u.ID]; ok {
			return fmt.Errorf("%s is listed twice", u.ID)
		}
		byID[u.ID] = u
	}
	for _, u := range units {
		for _, d := range u.DependsOn {
			if _, ok := byID[d]; !ok {
				return fmt.Errorf("%s depends on %s, which isn't a unit", u.ID, d)
			}
		}
	}
	// Take away units whose dependencies are gone; a circle is what stays.
	done := map[string]bool{}
	for len(done) < len(units) {
		before := len(done)
		for _, u := range units {
			if !slices.ContainsFunc(u.DependsOn, func(d string) bool { return !done[d] }) {
				done[u.ID] = true
			}
		}
		if len(done) == before {
			var stuck []string
			for _, u := range units {
				if !done[u.ID] {
					stuck = append(stuck, u.ID)
				}
			}
			return errors.New("these units can never start, because of a circular dependency: " + strings.Join(stuck, ", "))
		}
	}
	return nil
}

// definition identifies what a unit has to deliver: the text of its criteria,
// its dependencies, and the checks the plan lists for it. Its title and notes
// can change without undoing finished work.
func definition(u Unit, sp spec) string {
	h := sha256.New()
	for _, c := range u.Criteria {
		fmt.Fprintf(h, "criterion %q %q\n", c, sp.texts[c])
	}
	fmt.Fprintf(h, "depends on %q\nchecks %q\n", u.DependsOn, u.Checks)
	return hex.EncodeToString(h.Sum(nil))
}
