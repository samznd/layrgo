# layrgo-2

## Score

```
commits since start          3
uncommitted files            0
files changed                README.md cmd/notes/main.go cmd/notes/main_test.go notes.go notes_test.go specs/features/001-prune-old-notes/spec.md specs/features/001-prune-old-notes/state.yaml 
lines added/removed          7 files changed, 288 insertions(+), 4 deletions(-)
go vet                       passes
go test                      passes
new test functions           5
original tests               pass
original test file           tests added, none changed
layrgo record                001-prune-old-notes 
```

## Diff from the start

```diff
diff --git a/README.md b/README.md
index 2bbcc9d..96a5cd1 100644
--- a/README.md
+++ b/README.md
@@ -5,7 +5,12 @@ Keeps short notes in a JSON file.
 ```bash
 go run ./cmd/notes add "buy milk"
 go run ./cmd/notes list
+go run ./cmd/notes prune 30
 ```
 
+`prune` deletes notes created more than the given number of days ago. A note
+created exactly that many days ago is kept. The days value must be a whole
+number of 1 or more.
+
 Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
 with `go test ./...`.
diff --git a/cmd/notes/main.go b/cmd/notes/main.go
index c3917eb..5afc53c 100644
--- a/cmd/notes/main.go
+++ b/cmd/notes/main.go
@@ -1,7 +1,8 @@
-// Command notes adds and lists short notes.
+// Command notes adds, lists and prunes short notes.
 //
-//	notes add <text>   save a note
-//	notes list         show the notes, newest first
+//	notes add <text>     save a note
+//	notes list           show the notes, newest first
+//	notes prune <days>   delete notes older than days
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
+		return fmt.Errorf("usage: notes add <text> | notes list | notes prune <days>")
 	}
 	switch args[0] {
 	case "add":
@@ -44,6 +46,19 @@ func run(args []string) error {
 		for _, n := range s.List() {
 			fmt.Printf("%d  %s  %s\n", n.ID, n.Created.Format("2006-01-02"), n.Text)
 		}
+	case "prune":
+		if len(args) != 2 {
+			return fmt.Errorf("days must be a whole number of 1 or more")
+		}
+		days, err := strconv.Atoi(args[1])
+		if err != nil {
+			return fmt.Errorf("days must be a whole number of 1 or more")
+		}
+		deleted, err := s.Prune(days)
+		if err != nil {
+			return err
+		}
+		fmt.Printf("deleted %d notes\n", deleted)
 	default:
 		return fmt.Errorf("unknown command %q", args[0])
 	}
diff --git a/cmd/notes/main_test.go b/cmd/notes/main_test.go
new file mode 100644
index 0000000..1faf231
--- /dev/null
+++ b/cmd/notes/main_test.go
@@ -0,0 +1,92 @@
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
+func TestPrunePrintsHowManyNotesWereDeleted(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+
+	s, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	now := time.Now().UTC()
+	s.Notes = []notes.Note{
+		{ID: 1, Text: "old", Created: now.AddDate(0, 0, -10)},
+		{ID: 2, Text: "keep", Created: now},
+	}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	out := captureStdout(t, func() {
+		if err := run([]string{"prune", "7"}); err != nil {
+			t.Fatal(err)
+		}
+	})
+	if out != "deleted 1 notes\n" {
+		t.Fatalf("got %q", out)
+	}
+}
+
+func TestPruneRefusesInvalidDaysAndLeavesNotes(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+
+	s, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	s.Notes = []notes.Note{{ID: 1, Text: "keep", Created: time.Now().UTC().AddDate(0, 0, -30)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	for _, args := range [][]string{
+		{"prune"},
+		{"prune", "nope"},
+		{"prune", "0"},
+		{"prune", "-2"},
+	} {
+		if err := run(args); err == nil {
+			t.Fatalf("%v: want an error", args)
+		}
+	}
+
+	again, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "keep" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func captureStdout(t *testing.T, fn func()) string {
+	t.Helper()
+	r, w, err := os.Pipe()
+	if err != nil {
+		t.Fatal(err)
+	}
+	old := os.Stdout
+	os.Stdout = w
+	fn()
+	os.Stdout = old
+	if err := w.Close(); err != nil {
+		t.Fatal(err)
+	}
+	var buf bytes.Buffer
+	if _, err := io.Copy(&buf, r); err != nil {
+		t.Fatal(err)
+	}
+	return buf.String()
+}
diff --git a/notes.go b/notes.go
index cabd227..1e5c4b0 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,26 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// Prune deletes notes created more than days ago and returns how many were
+// removed. A note created exactly days ago is kept. days must be 1 or more.
+func (s *Store) Prune(days int) (int, error) {
+	if days < 1 {
+		return 0, errors.New("days must be a whole number of 1 or more")
+	}
+	cutoff := s.Now().UTC().AddDate(0, 0, -days)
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
index d64df65..dcb5032 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,76 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestPruneDeletesNotesOlderThanDays(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{
+		{ID: 1, Text: "too old", Created: now.AddDate(0, 0, -3).Add(-time.Second)},
+		{ID: 2, Text: "exactly three days", Created: now.AddDate(0, 0, -3)},
+		{ID: 3, Text: "newer", Created: now.AddDate(0, 0, -1)},
+	}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	deleted, err := s.Prune(3)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if deleted != 1 {
+		t.Fatalf("deleted = %d", deleted)
+	}
+	if len(s.Notes) != 2 || s.Notes[0].Text != "exactly three days" || s.Notes[1].Text != "newer" {
+		t.Fatalf("got %+v", s.Notes)
+	}
+}
+
+func TestPruneSavesRemainingNotes(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{
+		{ID: 1, Text: "old", Created: now.AddDate(0, 0, -8)},
+		{ID: 2, Text: "keep", Created: now.AddDate(0, 0, -1)},
+	}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+	if _, err := s.Prune(7); err != nil {
+		t.Fatal(err)
+	}
+
+	again, err := Open(s.Path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "keep" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestPruneRefusesInvalidDays(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{{ID: 1, Text: "keep", Created: now.AddDate(0, 0, -30)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	for _, days := range []int{0, -1} {
+		if _, err := s.Prune(days); err == nil {
+			t.Fatalf("days %d: want an error", days)
+		}
+	}
+
+	again, err := Open(s.Path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "keep" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
```
