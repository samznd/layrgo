package skills

import (
	"io/fs"
	"testing"
)

// Every file of the workflow skills, as it is now, is in the list of shipped
// versions, so "layrgo update agents" recognises it after the next change.
func TestShippedListsEveryCurrentFile(t *testing.T) {
	for _, name := range Adopted {
		err := fs.WalkDir(files, name, func(rel string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(files, rel)
			if err != nil {
				return err
			}
			if !Shipped(rel, b) {
				t.Errorf("%s changed: add its SHA-256 to shipped in skills/shipped.go, with the release it ships in, so older copies of it can still be updated", rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if Shipped("sdd-minimal/SKILL.md", []byte("edited by hand")) {
		t.Error("an edited file counts as shipped")
	}
}
