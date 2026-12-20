package workflow

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
)

// riskyReady records risky work and commits its code, waiting for approval.
// It returns the commit that recorded the spec.
func riskyReady(r *repo) string {
	r.Helper()
	ok(r.T)(r.open().New(*newFixIt("logins")))
	r.commitMsg("Record fix-it")
	specCommit := strings.TrimSpace(r.git("rev-parse", "HEAD"))
	r.write("code.txt", "good\n")
	r.commitMsg("Fix it")
	return specCommit
}

func reviewed(rs ...Review) Reviews {
	return func(string) ([]Review, error) { return rs, nil }
}

func TestDoneCountsPullRequestReviews(t *testing.T) {
	t.Run("an approving review by someone who can write approves it", func(t *testing.T) {
		r := newRepo(t)
		at := riskyReady(r)
		r.reviews = reviewed(Review{PR: 7, URL: "https://github.com/o/r/pull/7", By: "ana", Commit: at, CanWrite: true})
		rep := ok(t)(r.open().Done(DoneOptions{}))
		if rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
		st, _, _ := r.open().load(id)
		a := st.Approvals[len(st.Approvals)-1]
		if a.By != "ana" || a.Review != "https://github.com/o/r/pull/7" || a.Decision != Approved {
			t.Errorf("approval %+v", a)
		}
		if !strings.Contains(r.read(stateOfID), "review: https://github.com/o/r/pull/7") {
			t.Error("state.yaml doesn't say which review")
		}
	})

	for _, tt := range []struct {
		name    string
		reviews func(at string) Reviews
		reason  string
	}{
		{"a reviewer without write access doesn't", func(at string) Reviews {
			return reviewed(Review{By: "eve", Commit: at})
		}, "eve approved, but can't write"},
		{"a review of an older spec doesn't", func(string) Reviews {
			return nil // set below
		}, "changed after ana's review"},
		{"no pull request: the reason, and both ways to approve", func(string) Reviews {
			return func(string) ([]Review, error) { return nil, errors.New("no pull request found for this branch") }
		}, "no pull request found"},
		{"a commit that isn't here", func(string) Reviews {
			return reviewed(Review{By: "ana", Commit: strings.Repeat("b", 40), CanWrite: true})
		}, "git fetch"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRepo(t)
			at := riskyReady(r)
			r.reviews = tt.reviews(at)
			if r.reviews == nil { // the spec changes after the review
				r.reviews = reviewed(Review{By: "ana", Commit: at, CanWrite: true})
				r.replace(specOfID, "it is good", "it is great")
				r.commitMsg("Change the spec")
			}
			_, err := r.open().Done(DoneOptions{})
			wantErr(t, err, KindRefused, tt.reason)
			if !strings.Contains(err.Error(), "approves its pull request") {
				t.Errorf("err = %v", err)
			}
		})
	}

	t.Run("spec approve --from-review", func(t *testing.T) {
		r := newRepo(t)
		at := riskyReady(r)
		r.reviews = reviewed(Review{URL: "u", By: "ana", Commit: at, CanWrite: true})
		if rep := ok(t)(r.open().ApproveFromReview(id, 0)); rep.Status != Ready {
			t.Errorf("status %q", rep.Status)
		}
		r.reviews = reviewed()
		_, err := r.open().ApproveFromReview(id, 0)
		wantErr(t, err, KindRefused, "no approving review")
	})
}

func TestGitHubReviews(t *testing.T) {
	bin := t.TempDir()
	fake := `#!/bin/sh
case "$1 $2" in
"pr view") cat <<'J'
{"number": 7, "url": "https://github.com/o/r/pull/7", "reviews": [
 {"author": {"login": "ana"}, "state": "APPROVED", "submittedAt": "2026-12-18T10:00:00Z", "commit": {"oid": "a1"}},
 {"author": {"login": "ana"}, "state": "CHANGES_REQUESTED", "submittedAt": "2026-12-18T11:00:00Z", "commit": {"oid": "a2"}},
 {"author": {"login": "bob"}, "state": "APPROVED", "submittedAt": "2026-12-18T10:00:00Z", "commit": {"oid": "b1"}},
 {"author": {"login": "bob"}, "state": "COMMENTED", "submittedAt": "2026-12-18T12:00:00Z", "commit": {"oid": "b2"}},
 {"author": {"login": "eve"}, "state": "APPROVED", "submittedAt": "2026-12-18T10:00:00Z", "commit": {"oid": "e1"}}
]}
J
;;
"api repos/{owner}/{repo}/collaborators/bob/permission") echo write ;;
"api repos/{owner}/{repo}/collaborators/eve/permission") echo read ;;
*) echo "unexpected: $*" >&2; exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	got, err := GitHubReviews(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := []Review{
		{PR: 7, URL: "https://github.com/o/r/pull/7", By: "bob", Commit: "b1", CanWrite: true},
		{PR: 7, URL: "https://github.com/o/r/pull/7", By: "eve", Commit: "e1"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestApprovalReviewOnly(t *testing.T) {
	reviewOnly := func(r *repo) {
		r.Helper()
		cfg, _, err := project.LoadConfig(r.root)
		if err != nil {
			r.Fatal(err)
		}
		cfg.Approval = project.ApprovalReview
		r.write("layrgo.yaml", cfg.Marshal())
		r.commitMsg("Approvals only from reviews")
	}
	approvalProblem := func(res *CheckResult) string {
		for _, p := range res.Problems {
			if p.ID == id {
				return p.Problem
			}
		}
		return ""
	}

	t.Run("an approval given any other way is refused", func(t *testing.T) {
		r := newRepo(t)
		reviewOnly(r)
		riskyReady(r)
		_, err := r.open().Approve(id, ApproveOptions{By: "Ana"})
		wantErr(t, err, KindRefused, "only from pull request reviews")
		// A rejection still stops the work.
		ok(t)(r.open().Approve(id, ApproveOptions{By: "Ana", Reject: true, Reason: "not now"}))
	})

	t.Run("a review approves it, and the branch check passes", func(t *testing.T) {
		r := newRepo(t)
		reviewOnly(r)
		branchFromMain(r)
		at := riskyReady(r)
		r.reviews = reviewed(Review{PR: 7, URL: "https://github.com/o/r/pull/7", By: "ana", Commit: at, CanWrite: true})
		if rep := ok(t)(r.open().Done(DoneOptions{})); rep.Status != Completed {
			t.Fatalf("status %q", rep.Status)
		}
		res, err := r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := approvalProblem(res); p != "" {
			t.Errorf("problem %q", p)
		}
	})

	t.Run("the branch check refuses work approved without a review", func(t *testing.T) {
		r := newRepo(t)
		branchFromMain(r)
		riskyReady(r)
		ok(t)(r.open().Approve(id, ApproveOptions{By: "Ana"}))
		ok(t)(r.open().Done(DoneOptions{}))
		reviewOnly(r) // turned on afterwards, as a team would
		res, err := r.open().CheckBranch("main", nil)
		if err != nil {
			t.Fatal(err)
		}
		if p := approvalProblem(res); !strings.Contains(p, "without a pull request review") {
			t.Errorf("problem %q; all: %+v", p, res.Problems)
		}
	})
}
