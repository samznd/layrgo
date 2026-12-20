package agents

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/samznd/layrgo/v2/internal/fileutil"
	"github.com/samznd/layrgo/v2/internal/textdiff"
	"github.com/samznd/layrgo/v2/skills"
)

// Kept is a skill file edited by hand, so left alone.
const Kept = "kept"

// isShipped reports whether a skill file is an unedited copy from a release.
// Tests replace it.
var isShipped = skills.Shipped

// skillsDir is where projects keep their skills; .claude/skills links to it.
const skillsDir = ".agents/skills"

// refreshSkills brings the workflow skills in root up to this version: each
// file that is an unedited copy from an earlier release is replaced, one that
// is missing from a skill the project has is created, and one edited by hand
// is kept. A skill the project doesn't have is left out; adopt and init add
// them. The old copies are in Git, so nothing is backed up.
func refreshSkills(root string, dryRun bool) ([]File, error) {
	var out []File
	for _, name := range skills.Adopted {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path.Join(skillsDir, name)))); err != nil {
			continue
		}
		err := fs.WalkDir(skills.FS(), name, func(rel string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			want, err := fs.ReadFile(skills.FS(), rel)
			if err != nil {
				return err
			}
			target := path.Join(skillsDir, rel)
			abs := filepath.Join(root, filepath.FromSlash(target))
			change := File{Path: target}
			old, err := os.ReadFile(abs)
			switch {
			case errors.Is(err, os.ErrNotExist):
				change.Status = Created
			case err != nil:
				return fmt.Errorf("read %s: %w", target, err)
			case bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), want):
				change.Status = Unchanged
			case isShipped(rel, old):
				change.Status = Updated
			default:
				change.Status = Kept
			}
			if change.Status == Created || change.Status == Updated {
				if dryRun {
					change.Diff = textdiff.Unified(target, string(old), string(want))
				} else if err := fileutil.CreateFile(abs, string(want)); err != nil {
					return err
				}
			}
			out = append(out, change)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
