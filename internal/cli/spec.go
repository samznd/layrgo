package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/internal/workflow"
	"github.com/spf13/cobra"
)

// exitCodes maps each kind of workflow error to the command's exit code.
var exitCodes = map[workflow.Kind]int{
	workflow.KindInvalid: 1,
	workflow.KindStale:   2,
	workflow.KindRefused: 3,
	workflow.KindChecks:  4,
}

// SpecCmd groups the commands that keep the state of small changes.
func SpecCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "spec",
		Short: "Record, verify and complete small changes (experimental)",
		Long: `Keep track of small changes in a repository set up with "layrgo adopt". Each
one has a folder in specs/features/ with its spec.md and its state.yaml.

  new → (approve, when there's a risk) → start → verify → complete

Exit codes:
  0  done
  1  invalid input, or files that can't be used
  2  something else changed the state first; look again, then retry
  3  the workflow's rules don't allow it now; the message says why
  4  a check didn't pass ("verify"), or problems were found ("check")

Experimental: the commands and file formats can still change.`,
	}
	cmd.AddCommand(specNewCmd(), specStatusCmd(), specApproveCmd(), specStartCmd(),
		specVerifyCmd(), specCompleteCmd(), specCheckCmd())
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
		Short: "Record a small change, before its code is written",
		Example: `  layrgo spec new fix-note-order --problem "Oldest note comes first" \
    --fix "Sort newest first" --ac "Listing notes returns the newest one first"`,
		Args: cobra.ExactArgs(1),
	}
	f := cmd.Flags()
	f.StringVar(&o.Title, "title", "", "a one-line title (default: the name, in words)")
	f.StringVar(&o.Problem, "problem", "", "what's wrong or missing today")
	f.StringVar(&o.Fix, "fix", "", "what will change")
	f.StringArrayVar(&o.Criteria, "ac", nil, "an acceptance criterion (repeatable)")
	f.StringSliceVar(&o.Risks, "risk", nil, "a risk that needs approval: "+strings.Join(workflow.Risks, ", "))
	f.StringSliceVar(&o.Checks, "check", nil, "a check from layrgo.yaml that must pass (default: all of them)")
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		o.Name = args[0]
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
	var o workflow.ApproveOptions
	cmd := &cobra.Command{
		Use:   "approve <id>",
		Short: "Record a person's decision on the spec as it is now",
		Long: `Record a person's decision on the spec as it is now, and on its risks. Changing
the spec or adding a risk afterwards needs a new approval.

This is a record, not proof: Layrgo can't tell who typed the command. Where
proof matters, use your Git host's pull request reviews.`,
		Args: cobra.ExactArgs(1),
	}
	f := cmd.Flags()
	f.StringVar(&o.By, "by", "", "who decided")
	f.BoolVar(&o.Reject, "reject", false, "record a rejection instead")
	f.StringVar(&o.Reason, "reason", "", "why (required with --reject)")
	revisionFlag(cmd, &o.Revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Approve(args[0], o))
	})
}

func specStartCmd() *cobra.Command {
	var (
		revision int
		risks    []string
	)
	cmd := &cobra.Command{
		Use:   "start <id>",
		Short: "Start the work, or record a risk found on the way",
		Long: `Start the work. Work with risks needs an approval first.

With --risk, record a risk found on the way instead. That stops the work until
it's approved, so the command ends with exit code 3.`,
		Args: cobra.ExactArgs(1),
	}
	cmd.Flags().StringSliceVar(&risks, "risk", nil, "a newly found risk: "+strings.Join(workflow.Risks, ", "))
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Start(args[0], revision, risks))
	})
}

func specVerifyCmd() *cobra.Command {
	var revision int
	cmd := &cobra.Command{
		Use:   "verify <id>",
		Short: "Run the work's checks and record the results",
		Long: `Run the work's checks, the commands in layrgo.yaml, and record how each went and
on which commit. Their output is shown but not saved. With uncommitted changes
the results are provisional: they don't count for completing.`,
		Args: cobra.ExactArgs(1),
	}
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(cmd *cobra.Command, args []string, s *workflow.Service) (any, error) {
		// On stderr, so --json output stays clean.
		return orNil(s.Verify(args[0], revision, cmd.ErrOrStderr()))
	})
}

func specCompleteCmd() *cobra.Command {
	var revision int
	cmd := &cobra.Command{
		Use:   "complete <id>",
		Short: "Complete the work, if every check passed on the committed code",
		Args:  cobra.ExactArgs(1),
	}
	revisionFlag(cmd, &revision)
	return specCommand(cmd, func(_ *cobra.Command, args []string, s *workflow.Service) (any, error) {
		return orNil(s.Complete(args[0], revision))
	})
}

func specCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Find state files that are broken or contradict their spec (for CI)",
		Args:  cobra.NoArgs,
	}
	return specCommand(cmd, func(_ *cobra.Command, _ []string, s *workflow.Service) (any, error) {
		res, err := s.Check()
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
	}
}

func printReport(out io.Writer, r *workflow.Report) {
	fmt.Fprintf(out, "%s: %s\n", r.ID, r.Title)
	fmt.Fprintf(out, "  Status:  %s (revision %d)\n", r.Status, r.Revision)
	fmt.Fprintf(out, "  Spec:    %s\n", r.Spec)
	if len(r.Risks) > 0 {
		fmt.Fprintf(out, "  Risks:   %s\n", strings.Join(r.Risks, ", "))
	}
	for _, c := range r.Checks {
		line := strings.ReplaceAll(c.State, "_", " ")
		if c.Commit != "" {
			line += " at " + c.Commit[:min(7, len(c.Commit))]
		}
		fmt.Fprintf(out, "  Check:   %s: %s\n", c.Name, line)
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
