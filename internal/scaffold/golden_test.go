package scaffold_test

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/samznd/layrgo/internal/scaffold"
)

var update = flag.Bool("update", false, "rewrite testdata/sdd-off.golden from the current output")

const goldenFile = "testdata/sdd-off.golden"

// TestOutputWithoutSDDMatchesGolden guards the promise that a project made
// without SDD is byte-for-byte what Layrgo generated before SDD existed. The
// golden file lists the SHA-256 of every file for every stack; it was recorded
// from the last release's code and must only change on purpose, with -update.
func TestOutputWithoutSDDMatchesGolden(t *testing.T) {
	got := snapshotAllStacks(t)

	if *update {
		if err := os.MkdirAll(filepath.Dir(goldenFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenFile, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", goldenFile)
		return
	}

	want, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatalf("read %s (run go test ./internal/scaffold/ -run Golden -update to create it): %v", goldenFile, err)
	}
	if got == string(want) {
		return
	}

	gotLines, wantLines := lineSet(got), lineSet(string(want))
	var diffs []string
	for l := range wantLines {
		if !gotLines[l] {
			diffs = append(diffs, "- "+l)
		}
	}
	for l := range gotLines {
		if !wantLines[l] {
			diffs = append(diffs, "+ "+l)
		}
	}
	sort.Strings(diffs)
	if len(diffs) > 40 {
		diffs = append(diffs[:40], fmt.Sprintf("... and %d more", len(diffs)-40))
	}
	t.Fatalf("output without SDD changed (- golden, + now):\n%s", strings.Join(diffs, "\n"))
}

// snapshotAllStacks generates every framework x database x ORM stack and
// returns one line per file: "<stack> <path> <sha256>", sorted.
func snapshotAllStacks(t *testing.T) string {
	t.Helper()
	var lines []string
	for _, fw := range []string{"Fiber", "Gin", "Echo", "Chi", "Iris", "stdlib"} {
		for _, db := range []string{"Postgres", "MySQL", "SQLite"} {
			for _, orm := range []string{"none", "GORM", "XORM", "Ent"} {
				stack := fw + "_" + db + "_" + orm
				root := filepath.Join(t.TempDir(), "goldenapp")
				cfg := scaffold.Config{
					ProjectName: "goldenapp",
					ProjectPath: root,
					Framework:   fw,
					Database:    db,
					ORM:         orm,
				}
				if err := scaffold.WriteFiles(cfg); err != nil {
					t.Fatalf("%s: WriteFiles: %v", stack, err)
				}
				err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					rel, _ := filepath.Rel(root, path)
					rel = filepath.ToSlash(rel)
					switch {
					case d.Type()&fs.ModeSymlink != 0:
						target, err := os.Readlink(path)
						if err != nil {
							return err
						}
						lines = append(lines, fmt.Sprintf("%s %s symlink:%s", stack, rel, filepath.ToSlash(target)))
					case d.IsDir():
						if rel != "." {
							lines = append(lines, fmt.Sprintf("%s %s/ dir", stack, rel))
						}
					default:
						b, err := os.ReadFile(path)
						if err != nil {
							return err
						}
						sum := sha256.Sum256(b)
						lines = append(lines, fmt.Sprintf("%s %s %s", stack, rel, hex.EncodeToString(sum[:])))
					}
					return nil
				})
				if err != nil {
					t.Fatalf("%s: walk: %v", stack, err)
				}
			}
		}
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n"
}

func lineSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		m[l] = true
	}
	return m
}
