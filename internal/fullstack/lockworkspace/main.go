// Command lockworkspace writes the files that the monorepo's lockfile template
// is made from. scripts/update-frontend.sh runs it, then has pnpm make the
// lockfile there.
//
// Usage: go run ./internal/fullstack/lockworkspace <empty folder>
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/samznd/layrgo/v2/internal/fileutil"
	"github.com/samznd/layrgo/v2/internal/fullstack"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: lockworkspace <folder>")
		os.Exit(2)
	}
	files, err := fullstack.LockfileWorkspace()
	for _, f := range files {
		if err == nil {
			err = fileutil.CreateFile(filepath.Join(os.Args[1], filepath.FromSlash(f.Rel)), f.Content)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
