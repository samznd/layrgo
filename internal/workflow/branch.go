package workflow

import (
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/samznd/layrgo/v2/internal/project"
)

// BranchProblem is the Problem.ID of a problem with the branch as a whole,
// rather than with one feature.
const BranchProblem = "(branch)"

// CheckBranch is Check, plus the rules a pull request must follow, when the
// branch changes files since it left base:
//
//   - a change completed on the branch was checked on exactly those files;
//   - each changed file is part of work completed on the branch, once its
//     commits say which work they're part of (see branchLinks).
//
// Files under specs/, and those matching a glob under allow in layrgo.yaml
// or one of allow (such as "docs/**" or "*.md"), don't count as changes.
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
	if dirty, untracked, err := g.status(); err == nil {
		for _, f := range append(dirty, untracked...) {
			if !strings.HasPrefix(f, "specs/") {
				res.Uncommitted = append(res.Uncommitted, f)
			}
		}
	}

	changed, err := g.changedFiles(from, append(slices.Clone(s.cfg.Allow), allow...))
	if err != nil {
		return nil, err
	}
	links, linked, setup, err := s.branchLinks(g, from)
	if err != nil {
		return nil, err
	}
	// Files that only the commit adopting Layrgo changed are its setup, not
	// part of any work.
	changed = slices.DeleteFunc(changed, func(f string) bool { return setup[f] })
	res.Changed = changed
	res.Covered = []string{}
	if len(changed) == 0 {
		return res, nil
	}

	ids, err := s.folders()
	if err != nil {
		return nil, err
	}
	var stale, merged []string
	missing := map[string]string{} // work checked at a commit this branch doesn't have
	completed := map[string]bool{} // work with a unit completed on the branch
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
			completed[id] = true
			name := id
			if st.Depth == DepthStandard {
				name = id + "/" + u.ID
			}
			ok, gone, err := s.checkedOnHead(st, u)
			if err != nil {
				return nil, err
			}
			switch {
			case ok:
				res.Covered = append(res.Covered, name)
			case gone != "":
				missing[name] = gone
			case s.checkedBeforeMerge(st, u):
				merged = append(merged, name)
			default:
				stale = append(stale, name)
			}
		}
		if s.ReviewOnly() && completed[id] && (len(st.Risks) > 0 || st.Depth == DepthStandard) {
			if n := len(st.Approvals); n == 0 || st.Approvals[n-1].Review == "" {
				res.Problems = append(res.Problems, Problem{ID: id, Problem: fmt.Sprintf(
					"%s was approved without a pull request review, and approvals here count only from reviews (approval: review in %s). Approve the pull request, run \"layrgo done %s\" so it records the review, and push", id, project.ConfigFile, id)})
			}
		}
	}
	if len(res.Covered) == 0 {
		msg := fmt.Sprintf("this branch changes %s, and no work completed on it was checked on those changes", listFiles(changed))
		for _, name := range slices.Sorted(maps.Keys(missing)) {
			msg += fmt.Sprintf(". %s was checked at commit %s, which isn't in this branch; that happens when commits are copied, rebased or squashed. Merge the branch that has %s into this one, or push it", name, short(missing[name]), short(missing[name]))
		}
		if len(merged) > 0 {
			msg += fmt.Sprintf(". %s was completed, but this is GitHub's merge of the pull request with %s, not the commit its checks ran on. Check out the pull request's own commit: in the workflow, give actions/checkout \"ref: ${{ github.event.pull_request.head.sha }}\"", strings.Join(merged, ", "), base)
		} else if len(stale) > 0 {
			msg += fmt.Sprintf(". %s was completed, but the code changed after its checks ran; commit, and record the change with \"layrgo done --new\"", strings.Join(stale, ", "))
		} else if len(missing) == 0 {
			msg += `. Once the code is committed, record and complete it with "layrgo done --new"; work with a risk is recorded with "layrgo spec new" first`
		}
		res.Problems = append(res.Problems, Problem{ID: BranchProblem, Problem: msg})
	}

	if !linked {
		return res, nil // no commit says which work it's part of
	}
	var outside []string
	for _, f := range changed {
		if !slices.ContainsFunc(links[f], func(id string) bool { return completed[id] }) {
			outside = append(outside, f)
		}
	}
	if len(outside) > 0 {
		res.Problems = append(res.Problems, Problem{ID: BranchProblem, Problem: fmt.Sprintf(
			"%s changed in commits that aren't part of any work completed on this branch. Complete the work they're part of with \"layrgo done\", or name it in a commit message line \"%s: <id>\"",
			listFiles(outside), WorkTrailer)})
	}
	return res, nil
}

// branchLinks says which work each file changed since from is part of.
// A commit is part of the work its "Layrgo-Work:" lines name, and of the
// work whose record under specs/features it changes. A commit with neither
// is part of the work of the next commit that has one: the code comes
// first, then "layrgo done" records or completes it. linked is false when
// no commit on the branch says which work it's part of.
//
// The commit that adds layrgo.yaml adopts Layrgo. It isn't part of any work,
// and setup holds the files it changed that no later commit changes.
func (s *Service) branchLinks(g Git, from string) (links map[string][]string, linked bool, setup map[string]bool, err error) {
	out, err := g.run("-c", "core.quotePath=false", "log", "--reverse", "--no-merges", "--no-renames", "--format=%x1e%H%x1d%B%x1f", "--name-only", from+"..HEAD")
	if err != nil {
		return nil, false, nil, err
	}
	links, setup = map[string][]string{}, map[string]bool{}
	var pending []string
	for _, rec := range strings.Split(out, "\x1e") {
		head, names, ok := strings.Cut(rec, "\x1f")
		if !ok {
			continue
		}
		hash, msg, _ := strings.Cut(head, "\x1d")
		var files []string
		for _, f := range strings.Split(names, "\n") {
			if f = strings.TrimSpace(f); f != "" {
				files = append(files, f)
			}
		}
		if slices.Contains(files, project.ConfigFile) && !g.hasFile(hash+"^", project.ConfigFile) {
			for _, f := range files {
				setup[f] = true
			}
			continue
		}
		for _, f := range files {
			delete(setup, f) // changed again, so it's a change like any other
		}
		var work []string
		for _, ref := range workTrailers(msg) {
			if id, err := s.resolve(ref); err == nil {
				work = append(work, id)
			}
		}
		for _, f := range files {
			if id := recordOf(f); id != "" {
				work = append(work, id)
			}
		}
		if len(work) == 0 {
			pending = append(pending, files...)
			continue
		}
		linked = true
		for _, f := range append(pending, files...) {
			links[f] = append(links[f], work...)
		}
		pending = nil
	}
	return links, linked, setup, nil
}

// hasFile reports whether rel exists at commit; a commit with no parent has
// no files.
func (g Git) hasFile(commit, rel string) bool {
	_, err := g.run("cat-file", "-e", commit+":"+rel)
	return err == nil
}

// recordOf returns the work whose folder under specs/features holds file,
// or "".
func recordOf(file string) string {
	_, rest, ok := strings.Cut("/"+file, "/"+FeaturesDir+"/")
	if !ok {
		return ""
	}
	id, _, ok := strings.Cut(rest, "/")
	if !ok {
		return ""
	}
	return id
}

// checkedBeforeMerge reports whether a unit's checks ran on the pull request's
// own code, when this runs in GitHub Actions on the commit GitHub makes by
// merging the pull request into its base. That commit's code is the branch's
// and the base's together, so results from the branch don't match it once the
// base has moved on.
func (s *Service) checkedBeforeMerge(st *State, u Unit) bool {
	ref := os.Getenv("GITHUB_REF")
	if !strings.HasPrefix(ref, "refs/pull/") || !strings.HasSuffix(ref, "/merge") || len(u.Checks) == 0 {
		return false
	}
	for _, name := range u.Checks {
		e, ok := st.latest(u.ID, name)
		if !ok {
			e, ok = st.latest("", name)
		}
		if !ok || e.Result != Passed || !e.Clean {
			return false
		}
		// The merge's second parent is the pull request's own commit.
		if _, err := (Git{Root: s.root}).run("diff", "--quiet", "--no-ext-diff", e.Commit, "HEAD^2", "--", ".", recordFiles); err != nil {
			return false
		}
	}
	return true
}

// checkedOnHead reports whether every check of a completed unit passed, on
// committed code, at a commit whose files are the current ones.
// gone is set when a check ran at a commit this repository doesn't have.
func (s *Service) checkedOnHead(st *State, u Unit) (ok bool, gone string, err error) {
	if len(u.Checks) == 0 {
		return false, "", nil
	}
	for _, name := range u.Checks {
		e, ok := st.latest(u.ID, name)
		if !ok {
			e, ok = st.latest("", name)
		}
		if !ok || e.Result != Passed || !e.Clean {
			return false, "", nil
		}
		if _, err := (Git{Root: s.root}).run("rev-parse", "--verify", "--quiet", e.Commit+"^{commit}"); err != nil {
			return false, e.Commit, nil
		}
		changed, err := s.repo.ChangedSince(e.Commit)
		if err != nil || changed {
			return false, "", err
		}
	}
	return true, "", nil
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
