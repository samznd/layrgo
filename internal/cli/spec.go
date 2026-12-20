package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/spf13/cobra"
)

// exitCodes maps each kind of workflow error to the command's exit code.
var exitCodes = map[workflow.Kind]int{
	workflow.KindInvalid: 1,
	workflow.KindStale:   2,
	workflow.KindRefused: 3,
	workflow.KindChecks:  4,
}

// SpecCmd groups the commands that keep the state of tracked work.
func SpecCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "spec",
		Short: "Record, verify and complete changes",
		Long: `Keep track of changes in a repository set up with "layrgo adopt". Each one has a
folder in specs/features/ with its spec.md and its state.yaml.

A small change (minimal depth), once its code is committed:
  layrgo done --new <short-name> ...    records, checks and completes it
With a risk, it's recorded and approved first:
  new --risk ... → approve → (code, commit) → layrgo done

Larger work (standard depth) has a plan.md that splits it into units:
  new --depth standard → write plan.md → approve
  → for each unit: code, commit, layrgo done (the last one completes the whole)

start, verify and complete do those steps one at a time, for scripts.

When something goes wrong: cancel, reopen and unlock.

Exit codes:
  0  done
  1  invalid input, or files that can't be used
  2  something else changed the state first; look again, then retry
  3  the workflow's rules don't allow it now; the message says why
  4  a check didn't pass ("verify"), or problems were found ("check")

Experimental: the commands and file formats can still change.`,
	}
	cmd.AddCommand(specNewCmd(), specStatusCmd(), specApproveCmd(), specStartCmd(),
		specVerifyCmd(), specCompleteCmd(), specCancelCmd(), specReopenCmd(), specUnlockCmd(), specCheckCmd(),
		specCurrentCmd(), specHookCmd())
	return cmd
}

// specCommand fills in what every spec command shares: --json, and opening the
// repository.
func specCommand(cmd *cobra.Command, run func(cmd *cobra.Command, args []string, s *workflow.Service) (any, error)) *cobra.Command {
	var asJSON bool
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as JSON")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		s, err := workflow.Open(".")
		if err != nil {
			return reportError(out, asJSON, err, nil)
		}
		res, err := run(cmd, args, s)
		if err != nil {
			return reportError(out, asJSON, err, res)
		}
		if asJSON {
			return writeJSON(out, res)
		}
		printSpecResult(out, res)
		return nil
	}
	return cmd
}

func revisionFlag(cmd *cobra.Command, revision *int) {
	cmd.Flags().IntVar(revision, "revision", 0, "refuse if the state isn't at this revision any more")
}

func specNewCmd() *cobra.Command {
	var o workflow.NewOptions
	cmd := &cobra.Command{
		Use:   "new <short-name>",
		Short: "Record a change, before its code is written",
		Example: `  layrgo spec new fix-note-order --problem "Oldest note comes first" \
    --fix "Sort newest first" --ac "Listing notes returns the newest one first"`,
		Args: cobra.ExactArgs(1),
	}
	f := cmd.Flags()
	f.StringVar(&o.Depth, "depth", workflow.DepthMinimal, "minimal for a small change, standard for work in several units")
	f.StringVar(&o.Title, "title", "", "a one-line title (default: the name, in words)")
	f.StringVar(&o.Problem, "problem", "", "what's wrong or missing today")
	f.StringVar(&o.Fix, "fix", "", "what will change")
	f.StringArrayVar(&o.Criteria, "ac", nil, "an acceptance criterion (repeatable)")
	f.StringSliceVar(&o.Risks, "risk", nil, "a risk that needs approval: "+strings.Join(workflow.Risks, ", "))
	f.StringSliceVar(&o.Checks, "check", nil, "a check from layrgo.yaml that must pass (default: all of them; minimal depth only)")
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		o.Name = args[0]
		if mayAsk(cmd) {
			if err := askNewWork(&o, false); err != nil {
				return nil, cancelErr(err)
			}
		}
		return orNil(s.New(o))
	})
}

func specStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [id]",
		Short: "Say where the work stands and what comes next",
		Args:  cobra.MaximumNArgs(1),
	}
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		if len(args) == 1 {
			return orNil(s.Status(args[0]))
		}
		return s.List()
	})
}

func specApproveCmd() *cobra.Command {
	var (
		o          workflow.ApproveOptions
		fromReview bool
	)
	cmd := &cobra.Command{
		Use:   "approve <id>",
		Short: "Record a person's decision on the spec and plan as they are now",
		Long: `Record a person's decision on the spec as it is now, on its risks, and on the
plan if it's standard work. Changing any of them afterwards needs a new approval.

Approving a plan makes its units the ones to work on. A completed unit stays
completed, unless its criteria, dependencies or checks changed.

It works only at a terminal: it shows what's being approved and asks you to
confirm, so a coding agent running commands can't approve its own work.
"layrgo done" asks the same question when it reaches work waiting for approval.
The name is yours from Git unless --by gives another.

Where proof of who approved matters, use pull request reviews: on GitHub, with
the gh command signed in, --from-review records the approval of an approving
review of this branch's pull request, by someone who can write to the
repository, of the spec and plan as they are now. "layrgo done" counts such a
review by itself, and "approval: review" in layrgo.yaml makes it the only way.`,
		Args: cobra.ExactArgs(1),
	}
	f := cmd.Flags()
	f.StringVar(&o.By, "by", "", "who decided (default: your name in Git)")
	f.BoolVar(&o.Reject, "reject", false, "record a rejection instead")
	f.StringVar(&o.Reason, "reason", "", "why (required with --reject)")
	f.BoolVar(&fromReview, "from-review", false, "record the approval of the branch's pull request review, on GitHub")
	revisionFlag(cmd, &o.Revision)
	return specCommand(cmd, func(c *cobra.Command, args []string, s *workflow.Service) (any, error) {
		if fromReview {
			if o.By != "" || o.Reject {
				return nil, &workflow.Error{Kind: workflow.KindInvalid, Msg: "--from-review takes who decided from the review; leave out --by and --reject"}
			}
			return orNil(s.ApproveFromReview(args[0], o.Revision))
		}
		if s.ReviewOnly() && !o.Reject {
			return nil, &workflow.Error{Kind: workflow.KindRefused, Msg: "approvals here count only from pull request reviews (approval: review in layrgo.yaml); approve the branch's pull request, then run \"layrgo done\" or \"layrgo spec approve " + args[0] + " --from-review\""}
		}
		if !atTerminal() {
			return nil, &workflow.Error{Kind: workflow.KindRefused, Msg: atTerminalOnly}
		}
		if o.By == "" {
			o.By = s.User()
		}
		rep, err := s.Status(args[0])
		if err != nil {
			return nil, err
		}
		yes, err := confirmApproval(c.ErrOrStderr(), rep, o.By, o.Reject)
		if err != nil {
			return nil, cancelErr(err)
		}
		if !yes {
			return nil, &workflow.Error{Kind: workflow.KindRefused, Msg: "nothing was recorded"}
		}
		return orNil(s.Approve(args[0], o))
	})
}

func specStartCmd() *cobra.Command {
	var (
		revision int
		risks    []string
	)
	cmd := &cobra.Command{
		Use:   "start <id> [unit]",
		Short: "Start the work, or record a risk found on the way",
		Long: `Start the work. Work with risks needs an approval first. Standard work always
does, and starts one unit at a time, after the units it depends on.

With --risk, record a risk found on the way instead. That stops the work until
it's approved, so the command ends with exit code 3.`,
		Args: cobra.RangeArgs(1, 2),
	}
	cmd.Flags().StringSliceVar(&risks, "risk", nil, "a newly found risk: "+strings.Join(workflow.Risks, ", "))
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Start(args[0], unitArg(args), revision, risks))
	})
}

func specVerifyCmd() *cobra.Command {
	var revision int
	cmd := &cobra.Command{
		Use:   "verify <id> [unit]",
		Short: "Run the work's checks and record the results",
		Long: `Run the work's checks, the commands in layrgo.yaml, and record how each went and
on which commit. Their output is shown but not saved. With uncommitted changes
the results are provisional: they don't count for completing.

In standard work, name the active unit. Without one, it runs every check the
whole work needs, once all units are completed.`,
		Args: cobra.RangeArgs(1, 2),
	}
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(cmd *cobra.Command, args []string, s *workflow.Service) (any, error) {
		// On stderr, so --json output stays clean.
		return orNil(s.Verify(args[0], unitArg(args), revision, cmd.ErrOrStderr()))
	})
}

func specCompleteCmd() *cobra.Command {
	var revision int
	cmd := &cobra.Command{
		Use:   "complete <id> [unit]",
		Short: "Complete the work or a unit, if every check passed on the committed code",
		Args:  cobra.RangeArgs(1, 2),
	}
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Complete(args[0], unitArg(args), revision))
	})
}

func specCancelCmd() *cobra.Command {
	var (
		revision int
		reason   string
	)
	cmd := &cobra.Command{
		Use:   "cancel <id>",
		Short: "End work that won't be finished",
		Long: `End work that won't be finished, and record why. This is final: to take it up
again, record new work. The code stays as it is; undo it with Git if you need to.`,
		Args: cobra.ExactArgs(1),
	}
	cmd.Flags().StringVar(&reason, "reason", "", "why (required)")
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Cancel(args[0], revision, reason))
	})
}

func specReopenCmd() *cobra.Command {
	var (
		revision int
		reason   string
	)
	cmd := &cobra.Command{
		Use:   "reopen <id> <unit>",
		Short: "Take back a unit's completion, while its work isn't completed",
		Long: `Take back a unit's completion, when it turns out not to be right. Units that
were started or completed on top of it go back too. The whole work must not be
completed or cancelled.`,
		Args: cobra.ExactArgs(2),
	}
	cmd.Flags().StringVar(&reason, "reason", "", "why (required)")
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Reopen(args[0], args[1], revision, reason))
	})
}

func specUnlockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unlock <id>",
		Short: "Remove a lock that a crashed command left behind",
		Args:  cobra.ExactArgs(1),
	}
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Unlock(args[0]))
	})
}

// unitArg returns the optional unit after the id.
func unitArg(args []string) string {
	if len(args) > 1 {
		return args[1]
	}
	return ""
}

func specCheckCmd() *cobra.Command {
	var base string
	var allow []string
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Find state files that are broken or contradict their spec (for CI)",
		Long: `Find state files that are broken or contradict their spec.

With --base, also check the branch as a pull request, if it changes files
since it left the base branch:
  - a piece of work completed on the branch passed its checks on exactly
    those files;
  - each changed file is part of work completed on the branch. A commit is
    part of the work its "Layrgo-Work: <id>" lines name (the hook from
    "layrgo spec hook" adds them), or else of the next commit that records
    or completes work, as "layrgo done" does.
Files under specs/, and those matching a glob under allow in layrgo.yaml or
--allow, don't count. Globs start at the repository root, and * doesn't
cross a /: "*.md" is Markdown at the root, "**/*.md" is all of it. It needs
the branch's history (in GitHub
Actions, actions/checkout with fetch-depth: 0).

Examples:
  layrgo spec check
  layrgo spec check --base origin/main
  layrgo spec check --base origin/main --allow 'docs/**' --allow '*.md'`,
		Args: cobra.NoArgs,
	}
	cmd.Flags().StringVar(&base, "base", "", "also check the branch against this base, e.g. origin/main")
	cmd.Flags().StringArrayVar(&allow, "allow", nil, "with --base, a glob of files that may change without tracked work, on top of allow in layrgo.yaml (repeatable)")
	return specCommand(cmd, func(_ *cobra.Command, _ []string, s *workflow.Service) (any, error) {
		check := s.Check
		if base != "" {
			check = func() (*workflow.CheckResult, error) { return s.CheckBranch(base, allow) }
		} else if len(allow) > 0 {
			return nil, &workflow.Error{Kind: workflow.KindInvalid, Msg: "--allow only applies with --base"}
		}
		res, err := check()
		if err != nil {
			return nil, err
		}
		if n := len(res.Problems); n > 0 {
			return res, &workflow.Error{Kind: workflow.KindChecks, Msg: fmt.Sprintf("problems found: %d", n)}
		}
		return res, nil
	})
}

// orNil keeps a nil *Report from becoming a non-nil any.
func orNil(r *workflow.Report, err error) (any, error) {
	if r == nil {
		return nil, err
	}
	return r, err
}

// reportError prints err, and the result it came with, if any. It returns an
// exitError, so main exits with the matching code.
func reportError(out io.Writer, asJSON bool, err error, res any) error {
	kind := workflow.KindInvalid
	var werr *workflow.Error
	if errors.As(err, &werr) {
		kind = werr.Kind
	}
	code := exitCodes[kind]

	if asJSON {
		v := map[string]any{"error": err.Error(), "kind": kind, "exit_code": code}
		if res != nil {
			v["result"] = res
		}
		_ = writeJSON(out, v)
		return exitError{code: code}
	}
	if res != nil {
		printSpecResult(out, res)
	}
	fmt.Fprintf(out, "❌ %v\n", err)
	return exitError{code: code}
}

func printSpecResult(out io.Writer, res any) {
	switch r := res.(type) {
	case *workflow.Report:
		printReport(out, r)
	case []*workflow.Report:
		if len(r) == 0 {
			fmt.Fprintln(out, "No work is recorded yet.")
		}
		for _, rep := range r {
			fmt.Fprintf(out, "%-10s %s: %s (next: %s)\n", rep.Status, rep.ID, rep.Title, rep.Next.Action)
		}
	case *workflow.CheckResult:
		for _, p := range r.Problems {
			fmt.Fprintf(out, "✗ %s: %s\n", p.ID, p.Problem)
		}
		if len(r.Problems) == 0 {
			fmt.Fprintf(out, "✓ No problems found (checked: %d)\n", len(r.Checked))
		}
		if r.Base != "" && len(r.Problems) == 0 {
			if len(r.Changed) == 0 {
				fmt.Fprintf(out, "✓ The branch changes no code since %s\n", r.Base)
			} else {
				files := "files were"
				if len(r.Changed) == 1 {
					files = "file was"
				}
				fmt.Fprintf(out, "✓ The branch's %d changed %s checked by %s\n", len(r.Changed), files, strings.Join(r.Covered, ", "))
			}
		}
		if n := len(r.Uncommitted); n > 0 {
			files := "files have"
			if n == 1 {
				files = "file has"
			}
			fmt.Fprintf(out, "! %d %s changes that aren't committed, which this check doesn't look at: %s\n", n, files, listNames(r.Uncommitted))
		}
	}
}

func printReport(out io.Writer, r *workflow.Report) {
	fmt.Fprintf(out, "%s: %s\n", r.ID, r.Title)
	if r.Note != "" {
		fmt.Fprintf(out, "  Note:    %s\n", r.Note)
	}
	fmt.Fprintf(out, "  Status:  %s (revision %d)\n", r.Status, r.Revision)
	fmt.Fprintf(out, "  Spec:    %s\n", r.Spec)
	if len(r.Risks) > 0 {
		fmt.Fprintf(out, "  Risks:   %s\n", strings.Join(r.Risks, ", "))
	}
	if r.Plan != "" {
		fmt.Fprintf(out, "  Plan:    %s\n", r.Plan)
	}
	unitsOpen := false
	for _, u := range r.Units {
		line := string(u.Status)
		if len(u.DependsOn) > 0 {
			line += ", after " + strings.Join(u.DependsOn, ", ")
		}
		fmt.Fprintf(out, "  Unit:    %s %s (%s)\n", u.ID, u.Title, line)
		if u.Status == workflow.Active {
			printChecks(out, u.Checks)
		}
		unitsOpen = unitsOpen || u.Status != workflow.Completed
	}
	if !unitsOpen { // until then, the whole work can't be verified
		printChecks(out, r.Checks)
	}
	next := r.Next.Action
	if r.Next.Who == "person" {
		next += " (a person decides)"
	}
	fmt.Fprintf(out, "  Next:    %s: %s\n", next, r.Next.Why)
	if r.Next.Command != "" {
		fmt.Fprintf(out, "           %s\n", r.Next.Command)
	}
}

func printChecks(out io.Writer, checks []workflow.CheckReport) {
	for _, c := range checks {
		line := strings.ReplaceAll(c.State, "_", " ")
		if c.Commit != "" {
			line += " at " + c.Commit[:min(7, len(c.Commit))]
		}
		fmt.Fprintf(out, "  Check:   %s: %s\n", c.Name, line)
	}
}

// listNames lists up to three names, then how many more there are.
func listNames(names []string) string {
	if len(names) <= 3 {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:3], ", "), len(names)-3)
}
