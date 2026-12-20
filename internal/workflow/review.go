package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"slices"
	"strings"
	"time"
)

// Review is an approving review of the pull request for the current branch,
// the latest decision of its author.
type Review struct {
	PR       int    // the pull request's number
	URL      string // the pull request's address
	By       string // the reviewer's login
	Commit   string // the commit the review approved
	CanWrite bool   // the reviewer can push to the repository
}

// Reviews finds the approving reviews of the pull request for the branch
// checked out at root. An error says why there are none to count.
type Reviews func(root string) ([]Review, error)

// GitHubReviews asks GitHub, with the gh command, for the approving reviews
// of the branch's pull request, and whether each reviewer has write access.
func GitHubReviews(root string) ([]Review, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return nil, errors.New("pull request reviews count on GitHub, with the gh command installed and signed in")
	}
	gh := func(args ...string) ([]byte, error) {
		cmd := exec.Command("gh", args...)
		cmd.Dir = root
		out, err := cmd.Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			err = errors.New(strings.TrimSpace(string(exit.Stderr)))
		}
		return out, err
	}
	out, err := gh("pr", "view", "--json", "number,url,reviews")
	if err != nil {
		return nil, fmt.Errorf("no pull request found for this branch (%v)", err)
	}
	var pr struct {
		Number  int
		URL     string
		Reviews []struct {
			Author      struct{ Login string }
			State       string
			SubmittedAt time.Time
			Commit      struct{ OID string }
		}
	}
	if err := json.Unmarshal(out, &pr); err != nil {
		return nil, fmt.Errorf("can't read the pull request's reviews: %v", err)
	}
	// Each reviewer's latest decision counts; a comment isn't one.
	type decision struct {
		state, commit string
		at            time.Time
	}
	latest := map[string]decision{}
	for _, r := range pr.Reviews {
		switch r.State {
		case "APPROVED", "CHANGES_REQUESTED", "DISMISSED":
		default:
			continue
		}
		if d, ok := latest[r.Author.Login]; !ok || !r.SubmittedAt.Before(d.at) {
			latest[r.Author.Login] = decision{r.State, r.Commit.OID, r.SubmittedAt}
		}
	}
	var reviews []Review
	for login, d := range latest {
		if d.state != "APPROVED" {
			continue
		}
		perm, err := gh("api", "repos/{owner}/{repo}/collaborators/"+login+"/permission", "--jq", ".permission")
		p := strings.TrimSpace(string(perm))
		reviews = append(reviews, Review{
			PR: pr.Number, URL: pr.URL, By: login, Commit: d.commit,
			CanWrite: err == nil && (p == "admin" || p == "maintain" || p == "write"),
		})
	}
	slices.SortFunc(reviews, func(a, b Review) int { return strings.Compare(a.By, b.By) })
	return reviews, nil
}

// reviewApproval finds an approving review, by someone who can write to the
// repository, of the spec and plan as they are now. It returns why there's
// none otherwise.
func (s *Service) reviewApproval(st *State) (Review, string) {
	if s.reviews == nil {
		return Review{}, ""
	}
	reviews, err := s.reviews(s.root)
	if err != nil {
		return Review{}, err.Error()
	}
	if len(reviews) == 0 {
		return Review{}, "the pull request has no approving review"
	}
	files := []string{path.Join(FeaturesDir, st.ID, specFile), path.Join(FeaturesDir, st.ID, planFile)}
	g := Git{Root: s.root}
	var why []string
	for _, r := range reviews {
		switch {
		case !r.CanWrite:
			why = append(why, fmt.Sprintf("%s approved, but can't write to the repository", r.By))
		case r.Commit == "":
			why = append(why, fmt.Sprintf("%s's review doesn't say which commit it approved", r.By))
		default:
			if _, err := g.run("cat-file", "-e", r.Commit+"^{commit}"); err != nil {
				why = append(why, fmt.Sprintf("%s approved %s, which isn't here; run \"git fetch\"", r.By, short(r.Commit)))
				continue
			}
			if _, err := g.run("cat-file", "-e", r.Commit+":"+files[0]); err != nil {
				why = append(why, fmt.Sprintf("%s approved %s, which doesn't have the spec; commit and push it, and ask for a new review", r.By, short(r.Commit)))
				continue
			}
			if _, err := g.run(append([]string{"diff", "--quiet", r.Commit, "HEAD", "--"}, files...)...); err != nil {
				why = append(why, fmt.Sprintf("the spec or plan changed after %s's review; ask for a new one", r.By))
				continue
			}
			return r, ""
		}
	}
	return Review{}, strings.Join(why, "; ")
}

// ApproveFromReview records the approval of an approving review of the
// branch's pull request, by someone who can write to the repository.
func (s *Service) ApproveFromReview(ref string, revision int) (*Report, error) {
	st, _, err := s.open(ref, revision)
	if err != nil {
		return nil, err
	}
	r, why := s.reviewApproval(st)
	if r.By == "" {
		if why == "" {
			why = "pull request reviews aren't available here"
		}
		return nil, refuse("no review approves %s: %s", st.ID, why)
	}
	return s.Approve(st.ID, ApproveOptions{Revision: st.Revision, By: r.By, Review: r.URL})
}

func short(commit string) string { return commit[:min(7, len(commit))] }
