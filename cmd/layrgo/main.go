package main

import (
	"fmt"
	"os"

	"github.com/samznd/layrgo/v2/internal/cli"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "layrgo",
		Short: "Keep a checked record of every change, whoever writes the code",
		Long: `Layrgo keeps a record of each change in a repository, whether you or a
coding agent writes the code. Commit the code and run "layrgo done": it runs
your checks on the committed code and completes the work only when they
pass. Work that touches something risky waits for a person's approval, and a
check in CI fails a pull request with code that isn't part of checked work.

Set up a repository you already have with "layrgo adopt", or start a Go and
React project with "layrgo init".`,
	}

	root.SetHelpCommand(&cobra.Command{Hidden: true})
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		fmt.Printf("❌ %v\n\n", err)
		_ = cmd.Usage()
		os.Exit(1)
		return nil
	})

	root.AddCommand(cli.InitCmd, cli.UpdateCmd, cli.AdoptCmd(), cli.SpecCmd(), cli.DoneCmd(), cli.VersionCmd)

	if err := root.Execute(); err != nil {
		if code, ok := cli.ExitCode(err); ok {
			os.Exit(code)
		}
		fmt.Println(err)
		os.Exit(1)
	}
}
