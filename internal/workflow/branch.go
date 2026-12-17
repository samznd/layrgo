package workflow

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// BranchProblem is the Problem.ID of a problem with the branch as a whole,
// rather than with one feature.
const BranchProblem = "(branch)"

// CheckBranch is Check, plus the rule a pull request must follow: when the
// branch changes files since it left base, a change completed on the branch
// was checked on exactly those files. Files under specs/, and those matching
// one of allow (globs such as "docs/**" or "*.md"), don't count as changes.
//
// It needs the history back to where the branch left base; in a shallow CI
// checkout, fetch it first.
func (s *Service) CheckBranch(base string, allow []string) (*CheckResult, error) {
	res, err := s.Check()
	if err != nil {
		return nil, err
	}
	g := Git{Root: s.root}
	from, err := g.run("merge-base", base, "HEAD")
	if err != nil {
		return nil, invalid("can't find where this branch left %s (%v). In CI, check out the full history, e.g. actions/checkout with fetch-depth: 0", base, err)
	}
	from = strings.TrimSpace(from)
	res.Base = base

	changed, err := g.changedFiles(from, allow)
	if err != nil {
		return nil, err
	}
	res.Changed = changed
	res.Covered = []string{}
	if len(changed) == 0 {
		return res, nil
	}

	ids, err := s.folders()
	if err != nil {
		return nil, err
	}
	var stale []string
	for _, id := range ids {
		if !s.hasState(id) {
			continue
		}
		st, _, err := s.load(id)
		if err != nil {
			continue // Check has reported it
		}
		before := g.stateAt(from, id)
		for _, u := range st.Units {
			if u.Status != Completed || before != nil && before.unitStatus(u.ID) == Completed {
				continue
			}
			name := id
			if st.Depth == DepthStandard {
				name = id + "/" + u.ID
			}
			ok, err := s.checkedOnHead(st, u)
			if err != nil {
				return nil, err
			}
			if ok {
				res.Covered = append(res.Covered, name)
			} else {
				stale = append(stale, name)
			}
		}
	}
	if len(res.Covered) == 0 {
		msg := fmt.Sprintf("this branch changes %s, and no work completed on it was checked on those changes", listFiles(changed))
		if len(stale) > 0 {
			msg += fmt.Sprintf(". %s was completed, but the code changed after its checks ran; commit, and run \"layrgo done\" again", strings.Join(stale, ", "))
		} else {
			msg += `. Once the code is committed, record and complete it with "layrgo done --new"; work with a risk is recorded with "layrgo spec new" first`
		}
		res.Problems = append(res.Problems, Problem{ID: BranchProblem, Problem: msg})
	}
	return res, nil
}

// checkedOnHead reports whether every check of a completed unit passed, on
// committed code, at a commit whose files are the current ones.
func (s *Service) checkedOnHead(st *State, u Unit) (bool, error) {
	if len(u.Checks) == 0 {
		return false, nil
	}
	for _, name := range u.Checks {
		e, ok := st.latest(u.ID, name)
		if !ok {
			e, ok = st.latest("", name)
		}
		if !ok || e.Result != Passed || !e.Clean {
			return false, nil
		}
		changed, err := s.repo.ChangedSince(e.Commit)
		if err != nil || changed {
			return false, err
		}
	}
	return true, nil
}

func (st *State) unitStatus(id string) Status {
	for _, u := range st.Units {
		if u.ID == id {
			return u.Status
		}
	}
	return ""
}

// changedFiles lists the files that differ between commit and HEAD, without
// specs/ and the allowed ones.
func (g Git) changedFiles(commit string, allow []string) ([]string, error) {
	args := []string{"diff", "--name-only", "-z", "--no-renames", commit, "HEAD", "--", ".", ":(exclude)specs"}
	for _, a := range allow {
		args = append(args, ":(exclude,glob)"+a)
	}
	out, err := g.run(args...)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	slices.Sort(files)
	return files, nil
}

// stateAt returns a feature's state at commit, or nil when it had none or it
// can't be read.
func (g Git) stateAt(commit, id string) *State {
	out, err := g.run("show", commit+":"+path.Join(FeaturesDir, id, stateFile))
	if err != nil {
		return nil
	}
	st, err := parseState([]byte(out))
	if err != nil {
		return nil
	}
	return st
}

// listFiles names up to three files, then says how many more.
func listFiles(files []string) string {
	if len(files) <= 3 {
		return strings.Join(files, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(files[:3], ", "), len(files)-3)
}
