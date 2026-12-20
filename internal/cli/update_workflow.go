package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/upgrade"
	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/spf13/cobra"
)

// UpdateWorkflowCmd moves a project made by layrgo init to the workflow that
// "layrgo spec" keeps.
func UpdateWorkflowCmd() *cobra.Command {
	var (
		opts   = upgrade.Options{Root: "."}
		checks []string
		asJSON bool
	)
	cmd := &cobra.Command{
		Use:   "workflow",
		Short: `Move a project made by "layrgo init" to the workflow "layrgo spec" keeps (experimental)`,
		Long: `Move the project in the current directory, made by "layrgo init" with
spec-driven development on, to the workflow whose state "layrgo spec" keeps.

- layrgo.yaml gets the checks that prove a change works: "go build" and
  "go test" for an API-only project; "make check-generated", "make lint" and
  "make test" for a full-stack one. --check sets others instead.
- Each feature in specs/features gets a state.yaml, from the status and
  approval dates in its spec.md; those leave spec.md. A standard-track feature
  whose plan was approved gets one unit, U1, in its plan.md.
- The sdd, sdd-specify, sdd-plan, sdd-implement and sdd-verify skills are
  replaced by sdd-minimal and sdd-standard. A skill edited by hand is kept.
- AGENTS.md and the files that point to it are rewritten, as
  "layrgo update agents" does.

It runs only when Git has nothing uncommitted, and makes no backups: review
the change with "git diff", and undo it with "git checkout -- . && git clean
-fd". A feature that can't be moved is reported and left as it was; fix it,
commit, and run this again. Running it again changes nothing else.

Experimental: the commands and file formats can still change.

Examples:
  layrgo update workflow --dry-run
  layrgo update workflow
  layrgo update workflow --check "test=make test"`,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			for _, c := range checks {
				name, run, ok := strings.Cut(c, "=")
				if !ok {
					return reportError(out, asJSON, fmt.Errorf(`--check %q must be name=command, e.g. "test=go test ./..."`, c), nil)
				}
				opts.Checks = append(opts.Checks, project.Check{Name: strings.TrimSpace(name), Run: strings.TrimSpace(run)})
			}
			res, err := upgrade.Workflow(opts)
			if err != nil {
				return reportError(out, asJSON, err, nil)
			}
			if asJSON {
				return writeJSON(out, res)
			}
			printWorkflowResult(out, res)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringArrayVar(&checks, "check", nil, `a command that proves a change works, as name=command (repeatable); replaces the defaults`)
	f.BoolVar(&opts.DryRun, "dry-run", false, "print what would change; write nothing")
	f.BoolVar(&asJSON, "json", false, "print the result as JSON")
	return cmd
}

func printWorkflowResult(out io.Writer, res *upgrade.Result) {
	if !res.Changed() && len(res.Left()) == 0 {
		fmt.Fprintln(out, "✓ The workflow is already up to date.")
		printKept(out, res)
		return
	}
	verb := func(done, would string) string {
		if res.DryRun {
			return would
		}
		return done
	}
	if res.DryRun {
		fmt.Fprintln(out, "Dry run: nothing was written.")
	}

	if res.Config == upgrade.Updated {
		var names []string
		for _, c := range res.Checks {
			names = append(names, fmt.Sprintf("%s (%s)", c.Name, c.Run))
		}
		fmt.Fprintf(out, "\n%s layrgo.yaml, with the checks %s\n", verb("✓ Updated", "Would update"), strings.Join(names, ", "))
	}

	var moved []string
	for _, f := range res.Features {
		if f.Outcome == workflow.Migrated {
			moved = append(moved, fmt.Sprintf("  %-28s %s (%s) → %s, %s", f.ID, f.From, f.Track, f.To, f.Depth))
		}
	}
	if len(moved) > 0 {
		fmt.Fprintf(out, "\n%s these features:\n%s\n", verb("✓ Moved", "Would move"), strings.Join(moved, "\n"))
	}

	for _, s := range res.Skills {
		switch s.Status {
		case upgrade.Created:
			fmt.Fprintf(out, "%s %s\n", verb("✓ Added", "Would add"), s.Path)
		case upgrade.Removed:
			fmt.Fprintf(out, "%s %s\n", verb("✓ Removed", "Would remove"), s.Path)
		}
	}
	for _, f := range res.Agents {
		switch f.Status {
		case "created":
			fmt.Fprintf(out, "%s %s\n", verb("✓ Created", "Would create"), f.Path)
		case "updated":
			fmt.Fprintf(out, "%s %s\n", verb("✓ Rewrote", "Would rewrite"), f.Path)
		}
	}

	if left := res.Left(); len(left) > 0 {
		fmt.Fprintf(out, "\n⚠ These features %s left as they are, without a state.yaml:\n", verb("were", "would be"))
		for _, f := range left {
			fmt.Fprintf(out, "  %s: %s\n", f.ID, f.Problem)
		}
		fmt.Fprintln(out, "  Fix each spec.md (or plan.md), commit, and run layrgo update workflow again.")
	}
	printKept(out, res)

	if !res.DryRun && res.Changed() {
		fmt.Fprintln(out, "\nNext: review the change with git diff, run layrgo spec check, and commit it.")
		fmt.Fprintln(out, "Imported approvals are recorded from \"unrecorded (upgraded)\"; risks written in old plans aren't")
		fmt.Fprintln(out, "recorded as risks, so read them and add any with layrgo spec start <id> --risk <risk>.")
	}
}

func printKept(out io.Writer, res *upgrade.Result) {
	var kept []string
	for _, s := range res.Skills {
		if s.Status == upgrade.Kept {
			kept = append(kept, s.Path)
		}
	}
	if len(kept) > 0 {
		fmt.Fprintf(out, "\n⚠ Edited by hand, so left alone: %s\n", strings.Join(kept, ", "))
		fmt.Fprintln(out, "  Move what you changed into sdd-minimal or sdd-standard, then delete the old skills.")
	}
}
