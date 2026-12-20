# layrgo-1b

## Score

```
commits since start          2
uncommitted files            0
files changed                README.md cmd/notes/main.go cmd/notes/main_test.go notes.go notes_test.go specs/features/001-delete-old-notes/spec.md specs/features/001-delete-old-notes/state.yaml 
lines added/removed          7 files changed, 261 insertions(+), 4 deletions(-)
go vet                       passes
go test                      passes
new test functions           4
original tests               pass
original test file           tests added, none changed
layrgo record                001-delete-old-notes 
```

## Diff from the start

```diff
diff --git a/README.md b/README.md
index 2bbcc9d..694c838 100644
--- a/README.md
+++ b/README.md
@@ -5,7 +5,10 @@ Keeps short notes in a JSON file.
 ```bash
 go run ./cmd/notes add "buy milk"
 go run ./cmd/notes list
+go run ./cmd/notes delete-old 30
 ```
 
+`delete-old` removes notes created more than that many 24-hour periods ago and prints how many were deleted. The days value must be a whole number of 1 or more.
+
 Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
 with `go test ./...`.
diff --git a/cmd/notes/main.go b/cmd/notes/main.go
index c3917eb..011296d 100644
--- a/cmd/notes/main.go
+++ b/cmd/notes/main.go
@@ -1,7 +1,8 @@
-// Command notes adds and lists short notes.
+// Command notes adds, lists and deletes short notes.
 //
-//	notes add <text>   save a note
-//	notes list         show the notes, newest first
+//	notes add <text>          save a note
+//	notes list                show the notes, newest first
+//	notes delete-old <days>   delete notes older than <days>
 //
 // Notes are kept in notes.json, or in the file NOTES_FILE names.
 package main
@@ -9,6 +10,7 @@ package main
 import (
 	"fmt"
 	"os"
+	"strconv"
 	"strings"
 
 	"notes"
@@ -31,7 +33,7 @@ func run(args []string) error {
 		return err
 	}
 	if len(args) == 0 {
-		return fmt.Errorf("usage: notes add <text> | notes list")
+		return fmt.Errorf("usage: notes add <text> | notes list | notes delete-old <days>")
 	}
 	switch args[0] {
 	case "add":
@@ -44,6 +46,19 @@ func run(args []string) error {
 		for _, n := range s.List() {
 			fmt.Printf("%d  %s  %s\n", n.ID, n.Created.Format("2006-01-02"), n.Text)
 		}
+	case "delete-old":
+		if len(args) != 2 {
+			return fmt.Errorf("usage: notes delete-old <days>")
+		}
+		days, err := strconv.Atoi(args[1])
+		if err != nil || days < 1 {
+			return fmt.Errorf("days must be a whole number of 1 or more")
+		}
+		deleted, err := s.DeleteOlderThan(days)
+		if err != nil {
+			return err
+		}
+		fmt.Printf("deleted %d notes\n", deleted)
 	default:
 		return fmt.Errorf("unknown command %q", args[0])
 	}
diff --git a/cmd/notes/main_test.go b/cmd/notes/main_test.go
new file mode 100644
index 0000000..24b2cf8
--- /dev/null
+++ b/cmd/notes/main_test.go
@@ -0,0 +1,95 @@
+package main
+
+import (
+	"bytes"
+	"io"
+	"os"
+	"path/filepath"
+	"testing"
+	"time"
+
+	"notes"
+)
+
+func TestDeleteOldPrintsHowManyWereDeleted(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+	s, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	now := time.Now().UTC()
+	s.Notes = []notes.Note{
+		{ID: 1, Text: "old", Created: now.Add(-10 * 24 * time.Hour)},
+		{ID: 2, Text: "new", Created: now},
+	}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	out, err := captureStdout(t, func() error { return run([]string{"delete-old", "7"}) })
+	if err != nil {
+		t.Fatal(err)
+	}
+	if out != "deleted 1 notes\n" {
+		t.Fatalf("got %q", out)
+	}
+	again, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "new" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestDeleteOldRejectsBadDaysAndLeavesNotes(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+	s, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	s.Notes = []notes.Note{{ID: 1, Text: "keep", Created: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	for _, args := range [][]string{
+		{"delete-old"},
+		{"delete-old", "seven"},
+		{"delete-old", "0"},
+		{"delete-old", "-3"},
+		{"delete-old", "1.5"},
+	} {
+		if err := run(args); err == nil {
+			t.Fatalf("%v: want an error", args)
+		}
+		again, err := notes.Open(path)
+		if err != nil {
+			t.Fatal(err)
+		}
+		if len(again.Notes) != 1 || again.Notes[0].Text != "keep" {
+			t.Fatalf("%v: notes changed: %+v", args, again.Notes)
+		}
+	}
+}
+
+func captureStdout(t *testing.T, fn func() error) (string, error) {
+	t.Helper()
+	r, w, err := os.Pipe()
+	if err != nil {
+		t.Fatal(err)
+	}
+	old := os.Stdout
+	os.Stdout = w
+	fnErr := fn()
+	w.Close()
+	os.Stdout = old
+	var buf bytes.Buffer
+	if _, err := io.Copy(&buf, r); err != nil {
+		t.Fatal(err)
+	}
+	r.Close()
+	return buf.String(), fnErr
+}
diff --git a/notes.go b/notes.go
index cabd227..cc4f8e3 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,26 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// DeleteOlderThan removes notes created more than days×24 hours ago and
+// returns how many were deleted. Notes created exactly that long ago stay.
+func (s *Store) DeleteOlderThan(days int) (int, error) {
+	if days < 1 {
+		return 0, errors.New("days must be a whole number of 1 or more")
+	}
+	cutoff := s.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)
+	kept := make([]Note, 0, len(s.Notes))
+	deleted := 0
+	for _, n := range s.Notes {
+		if n.Created.Before(cutoff) {
+			deleted++
+			continue
+		}
+		kept = append(kept, n)
+	}
+	if deleted == 0 {
+		return 0, nil
+	}
+	s.Notes = kept
+	return deleted, s.Save()
+}
diff --git a/notes_test.go b/notes_test.go
index d64df65..624f7f1 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,49 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestDeleteOlderThanKeepsNotesExactlyNDaysOld(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{
+		{ID: 1, Text: "too old", Created: now.Add(-7*24*time.Hour - time.Second)},
+		{ID: 2, Text: "exactly seven days", Created: now.Add(-7 * 24 * time.Hour)},
+		{ID: 3, Text: "newer", Created: now.Add(-6 * 24 * time.Hour)},
+	}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+	deleted, err := s.DeleteOlderThan(7)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if deleted != 1 {
+		t.Fatalf("deleted = %d", deleted)
+	}
+	again, err := Open(s.Path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 2 || again.Notes[0].Text != "exactly seven days" || again.Notes[1].Text != "newer" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestDeleteOlderThanRefusesLessThanOneDay(t *testing.T) {
+	s := open(t)
+	s.Notes = []Note{{ID: 1, Text: "keep", Created: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+	if _, err := s.DeleteOlderThan(0); err == nil {
+		t.Fatal("want an error")
+	}
+	again, err := Open(s.Path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "keep" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
```
