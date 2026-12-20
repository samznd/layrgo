package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/spf13/cobra"
)

func specCurrentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "current",
		Short: "Print the id of the one piece of work in progress",
		Long: `Print the id of the one piece of work in progress, for scripts and the Git
hook. It fails when there's none, or more than one.`,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := workflow.Open(".")
			if err == nil {
				var id string
				if id, err = s.Current(); err == nil {
					fmt.Fprintln(cmd.OutOrStdout(), id)
					return nil
				}
			}
			return reportError(cmd.ErrOrStderr(), false, err, nil)
		},
	}
	return cmd
}

func specHookCmd() *cobra.Command {
	var remove bool
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Add the Git hook that ties each commit to the work in progress",
		Long: `Add a commit-msg hook to this repository. When one piece of work is in
progress, it ends each commit message with a "` + workflow.WorkTrailer + `: <id>" line, unless
the message names its work already. "layrgo spec check --base" uses those lines
to see that each changed file is part of completed work.

Hooks aren't committed, so each clone adds its own. A commit-msg hook that
isn't Layrgo's is left alone; then write the line yourself when it matters.`,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			do := workflow.InstallHook
			if remove {
				do = workflow.RemoveHook
			}
			path, status, err := do(".")
			if err != nil {
				return reportError(out, false, err, nil)
			}
			mark := "✓"
			if status == workflow.HookKept {
				mark = "•"
				status += ", which isn't Layrgo's"
			}
			fmt.Fprintf(out, "%s %s: %s\n", mark, hookName(".", path), status)
			return nil
		},
	}
	cmd.Flags().BoolVar(&remove, "remove", false, "remove Layrgo's hook instead")
	return cmd
}

// hookName gives path relative to root, when it's inside it.
func hookName(root, path string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return path
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if rel, err := filepath.Rel(abs, path); err == nil && !filepath.IsAbs(rel) && rel != ".." && (len(rel) < 3 || rel[:3] != ".."+string(os.PathSeparator)) {
		return rel
	}
	return path
}
