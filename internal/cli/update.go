package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/v2/internal/agents"
	"github.com/spf13/cobra"
)

var (
	flagUpdateDryRun bool
	flagUpdateJSON   bool
)

// UpdateCmd groups the "update" subcommands.
var UpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Bring files in an existing Layrgo project up to date",
}

// UpdateAgentsCmd rewrites the instruction files for AI coding agents.
var UpdateAgentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "Bring AGENTS.md, the files that point to it, and the workflow skills up to this version",
	Long: `Rewrite the instructions for AI coding agents in the Layrgo project in the
current directory: AGENTS.md, CLAUDE.md, GEMINI.md and
.github/copilot-instructions.md, written for the project's database and
frontend.

Run it after upgrading Layrgo, so agents learn what changed. Each file it
changes is backed up first (AGENTS.md.bak); copy anything you added by hand
from the backup, then delete it. Layered projects need Layrgo v1.9.0.

It also updates the workflow skills in .agents/skills, in these projects and
in repositories set up with "layrgo adopt", where they're all it updates. A
skill file an earlier Layrgo wrote and nobody edited is replaced; Git has
the old one. A file edited by hand is kept, and named.

Examples:
  layrgo update agents --dry-run   # show the diff, write nothing
  layrgo update agents
  layrgo update agents --json`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		res, err := agents.Update(agents.Options{Root: ".", DryRun: flagUpdateDryRun})
		if err != nil {
			if flagUpdateJSON {
				_ = writeJSON(out, map[string]any{"error": err.Error(), "exit_code": 1})
			} else {
				fmt.Fprintf(out, "❌ %v\n", err)
			}
			return exitError{code: 1}
		}

		if flagUpdateJSON {
			return writeJSON(out, res)
		}
		printUpdateResult(out, res)
		return nil
	},
}

func init() {
	f := UpdateAgentsCmd.Flags()
	f.BoolVar(&flagUpdateDryRun, "dry-run", false, "print what would change, with diffs; write nothing")
	f.BoolVar(&flagUpdateJSON, "json", false, "print the result as JSON")

	UpdateCmd.AddCommand(UpdateAgentsCmd, UpdateWorkflowCmd())
}

func printUpdateResult(out io.Writer, res *agents.Result) {
	var kept []string
	for _, f := range res.Files {
		if f.Status == agents.Kept {
			kept = append(kept, f.Path)
		}
	}
	defer func() {
		if len(kept) > 0 {
			fmt.Fprintf(out, "\n! %s %s edited by hand, so %s left alone. Compare with Layrgo's version at https://github.com/samznd/layrgo/tree/master/skills and bring over what you need.\n",
				strings.Join(kept, ", "), plural(len(kept), "is", "are"), plural(len(kept), "it's", "they're"))
		}
	}()
	if !res.Changed() {
		fmt.Fprintln(out, "✓ The agent files are already up to date.")
		return
	}

	if res.DryRun {
		fmt.Fprintln(out, "Dry run: nothing was written.")
		for _, f := range res.Files {
			switch f.Status {
			case agents.Created:
				fmt.Fprintf(out, "\nWould create %s\n", f.Path)
			case agents.Updated:
				if strings.HasPrefix(f.Path, ".agents/") {
					fmt.Fprintf(out, "\nWould update %s:\n\n%s", f.Path, f.Diff)
				} else {
					fmt.Fprintf(out, "\nWould update %s (backing up the current one):\n\n%s", f.Path, f.Diff)
				}
			}
		}
		return
	}

	var backups []string
	for _, f := range res.Files {
		switch f.Status {
		case agents.Created:
			fmt.Fprintf(out, "✓ Created %s\n", f.Path)
		case agents.Updated:
			if f.Backup == "" {
				fmt.Fprintf(out, "✓ Updated %s\n", f.Path)
				break
			}
			fmt.Fprintf(out, "✓ Updated %s (the old one is in %s)\n", f.Path, f.Backup)
			backups = append(backups, f.Backup)
		case agents.Unchanged:
			fmt.Fprintf(out, "✓ %s is up to date\n", f.Path)
		}
	}
	if len(backups) > 0 {
		fmt.Fprintf(out, "\nNext: copy anything you added by hand from %s, then delete the backup.\n", strings.Join(backups, ", "))
	}
}

// plural is one when n is 1, else many.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
