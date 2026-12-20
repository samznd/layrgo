package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/samznd/layrgo/v2/internal/adopt"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/spf13/cobra"
)

// AdoptCmd sets up an existing repository for the Layrgo workflow.
func AdoptCmd() *cobra.Command {
	var (
		opts   = adopt.Options{Root: ".", LayrgoRef: layrgoRef()}
		checks []string
		agents []string
		asJSON bool
		noHook bool
		noTry  bool
	)
	cmd := &cobra.Command{
		Use:   "adopt",
		Short: "Set up an existing repository for tracked changes (experimental)",
		Long: `Set up the Git repository in the current directory, in any language, so that
each change is recorded, checked on committed code and completed with
"layrgo done", whether a developer or a coding agent makes it.

It only adds files: layrgo.yaml, specs/constitution.md, and the sdd-minimal and
sdd-standard skills. An existing AGENTS.md or CLAUDE.md gains a marked section at the end.
Nothing that exists is overwritten, and running it again changes nothing.

It also adds a Git hook that ends each commit message with the work it's part
of ("Layrgo-Work: <id>"), when one piece of work is in progress. The hook isn't
committed; each clone adds it with "layrgo spec hook". Skip it with --no-hook.

Each check given with --check is then run once, to show whether it works
before any work depends on it. A check that fails is still added; fix it, or
change it in layrgo.yaml. Skip this with --no-try.

Experimental: the commands and file formats can still change.

Examples:
  layrgo adopt --check "test=go test ./..." --dry-run
  layrgo adopt --check "lint=npm run lint" --check "test=npm test"`,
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
			for _, a := range agents {
				opts.Agents = append(opts.Agents, strings.ToLower(strings.TrimSpace(a)))
			}
			res, err := adopt.Adopt(opts)
			if err != nil {
				return reportError(out, asJSON, err, nil)
			}
			if !noHook && !opts.DryRun {
				path, status, err := workflow.InstallHook(opts.Root)
				if err != nil {
					return reportError(out, asJSON, err, res)
				}
				res.Hook = &adopt.File{Path: hookName(opts.Root, path), Status: status}
			}
			if !noTry && !opts.DryRun && len(opts.Checks) > 0 {
				if !asJSON {
					printAdoptResult(out, res)
					fmt.Fprintln(out, "\nTrying each check once:")
				}
				for _, c := range opts.Checks {
					r := workflow.RunShell(opts.Root, c.Run, io.Discard)
					res.Tried = append(res.Tried, adopt.Tried{Name: c.Name, Result: r})
					if !asJSON {
						printTried(out, c, r)
					}
				}
				if asJSON {
					return writeJSON(out, res)
				}
				printNext(out, res)
				return nil
			}
			if asJSON {
				return writeJSON(out, res)
			}
			printAdoptResult(out, res)
			printNext(out, res)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringArrayVar(&checks, "check", nil, `a command that proves a change works, as name=command (repeatable)`)
	f.StringVar(&opts.Name, "name", "", "the project's name (default: the folder's name)")
	f.StringSliceVar(&agents, "agents", project.Agents, "coding agents to set up: codex, claude, cursor")
	f.BoolVar(&opts.DryRun, "dry-run", false, "print what would change; write nothing")
	f.BoolVar(&noHook, "no-hook", false, "don't add the Git hook that ties commits to work")
	f.BoolVar(&noTry, "no-try", false, "don't run each check once after setting up")
	f.BoolVar(&asJSON, "json", false, "print the result as JSON")
	return cmd
}

func printAdoptResult(out io.Writer, res *adopt.Result) {
	if res.DryRun {
		fmt.Fprintln(out, "Dry run: nothing was written.")
	}
	for _, f := range res.Files {
		switch f.Status {
		case adopt.Kept:
			fmt.Fprintf(out, "• %s: kept yours, which is different from Layrgo's\n", f.Path)
		case adopt.Unchanged:
			fmt.Fprintf(out, "✓ %s: already set up\n", f.Path)
		case adopt.Extended:
			fmt.Fprintf(out, "✓ %s: section added at the end\n", f.Path)
		default:
			fmt.Fprintf(out, "✓ %s: %s\n", f.Path, f.Status)
		}
		if f.Diff != "" {
			fmt.Fprintf(out, "\n%s\n", f.Diff)
		}
	}
	if h := res.Hook; h != nil {
		switch h.Status {
		case workflow.HookKept:
			fmt.Fprintf(out, "• %s: kept yours; add a \"%s: <id>\" line to commit messages yourself\n", h.Path, workflow.WorkTrailer)
		default:
			fmt.Fprintf(out, "✓ %s: %s\n", h.Path, h.Status)
		}
	}
}

func printTried(out io.Writer, c project.Check, result string) {
	switch result {
	case workflow.Passed:
		fmt.Fprintf(out, "✓ %s: passed\n", c.Name)
	case workflow.Failed:
		fmt.Fprintf(out, "✗ %s: failed (%s). Every piece of work needs it to pass, so fix it, or change it in layrgo.yaml\n", c.Name, c.Run)
	default:
		fmt.Fprintf(out, "? %s: couldn't be run (%s). Check the command, or change it in layrgo.yaml\n", c.Name, c.Run)
	}
}

func printNext(out io.Writer, res *adopt.Result) {
	if !res.DryRun && res.Changed() {
		fmt.Fprintln(out, "\nNext: review and commit these files. Then, after each change you commit, run \"layrgo done\", or ask your coding agent for a fix or a feature.")
	}
}
