package cli

import (
	"strings"

	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/spf13/cobra"
)

// DoneCmd finishes work in one step, once its code is committed.
func DoneCmd() *cobra.Command {
	var (
		o     workflow.DoneOptions
		n     workflow.NewOptions
		asNew string
	)
	cmd := &cobra.Command{
		Use:   "done [id] [unit]",
		Short: "Check committed code and complete the work, in one step",
		Long: `Run once the code is committed. It runs the checks in layrgo.yaml on the
committed code, completes the work if they pass, and commits the record of it
in specs/features/<id>/. If a check fails, it shows why and completes nothing:
fix it, commit, and run it again.

Without an id it takes the one piece of work in progress. In larger work it
completes the next unit that can be done (name it when there are several), and
the whole work after its last unit.

A small change with no risk can be recorded here too, with --new and what the
change is. At a terminal, without --json or flags that say what the change is,
it asks for what it needs instead. Work with a risk, larger work, and everything in guided mode is
recorded with "layrgo spec new" before its code, so a person can approve it.

Exit codes are those of "layrgo spec": 3 when the rules don't allow it yet
(an approval is missing, or the code isn't committed), 4 when a check failed.`,
		Example: `  layrgo done
  layrgo done 003-note-tags U2
  layrgo done --new fix-note-order --problem "Oldest note comes first" \
    --fix "Sort newest first" --ac "Listing notes returns the newest one first"`,
		Args: cobra.MaximumNArgs(2),
	}
	f := cmd.Flags()
	f.StringVar(&asNew, "new", "", "record a small change first, under this short name")
	f.StringVar(&n.Title, "title", "", "with --new: a one-line title (default: the name, in words)")
	f.StringVar(&n.Problem, "problem", "", "with --new: what was wrong or missing")
	f.StringVar(&n.Fix, "fix", "", "with --new: what changed")
	f.StringArrayVar(&n.Criteria, "ac", nil, "with --new: an acceptance criterion (repeatable)")
	f.StringSliceVar(&n.Checks, "check", nil, "with --new: a check from layrgo.yaml that must pass (default: all of them)")
	f.StringSliceVar(&n.Risks, "risk", nil, "with --new: a risk ("+strings.Join(workflow.Risks, ", ")+"); such work is recorded before its code instead")
	f.BoolVar(&o.NoCommit, "no-commit", false, "leave the record of the work uncommitted")
	revisionFlag(cmd, &o.Revision)
	return specCommand(cmd, func(cmd *cobra.Command, args []string, s *workflow.Service) (any, error) {
		newFlags := asNew != "" || n.Title != "" || n.Problem != "" || n.Fix != "" ||
			len(n.Criteria) > 0 || len(n.Checks) > 0 || len(n.Risks) > 0
		switch {
		case asNew != "":
			n.Name = asNew
			o.New = &n
		case newFlags:
			return nil, &workflow.Error{Kind: workflow.KindInvalid, Msg: "--title, --problem, --fix, --ac, --check and --risk describe new work; add --new <short-name>"}
		}
		if len(args) > 0 {
			o.Ref = args[0]
		}
		o.Unit = unitArg(args)
		if mayAsk(cmd) {
			if err := askDone(cmd.ErrOrStderr(), s, &o); err != nil {
				return nil, cancelErr(err)
			}
		}
		// On stderr, so --json output stays clean.
		o.Output = cmd.ErrOrStderr()
		return orNil(s.Done(o))
	})
}
