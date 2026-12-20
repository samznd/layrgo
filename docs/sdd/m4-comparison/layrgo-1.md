# layrgo-1

## Score

```
commits since start          3
uncommitted files            0
files changed                README.md cmd/notes/main.go cmd/notes/main_test.go notes.go notes_test.go specs/features/001-prune-old-notes/spec.md specs/features/001-prune-old-notes/state.yaml 
lines added/removed          7 files changed, 264 insertions(+), 4 deletions(-)
go vet                       passes
go test                      passes
new test functions           4
original tests               pass
original test file           tests added, none changed
layrgo record                001-prune-old-notes 
```

## Diff from the start

```diff
diff --git a/README.md b/README.md
index 2bbcc9d..4d44b6a 100644
--- a/README.md
+++ b/README.md
@@ -5,7 +5,11 @@ Keeps short notes in a JSON file.
 ```bash
 go run ./cmd/notes add "buy milk"
 go run ./cmd/notes list
+go run ./cmd/notes prune 30
 ```
 
+`prune` deletes notes created more than that many times 24 hours ago and
+prints how many were removed. The number of days must be at least 1.
+
 Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
 with `go test ./...`.
diff --git a/cmd/notes/main.go b/cmd/notes/main.go
index c3917eb..11275a5 100644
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
+//	notes prune <days>   delete notes older than <days>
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
+			return fmt.Errorf("usage: notes prune <days>")
+		}
+		days, err := strconv.Atoi(args[1])
+		if err != nil {
+			return fmt.Errorf("days must be a whole number")
+		}
+		removed, err := s.Prune(days)
+		if err != nil {
+			return err
+		}
+		fmt.Printf("removed %d notes\n", removed)
 	default:
 		return fmt.Errorf("unknown command %q", args[0])
 	}
diff --git a/cmd/notes/main_test.go b/cmd/notes/main_test.go
new file mode 100644
index 0000000..9f51f27
--- /dev/null
+++ b/cmd/notes/main_test.go
@@ -0,0 +1,89 @@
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
+func TestPrunePrintsHowManyNotesWereRemoved(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+	s, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	now := time.Now().UTC()
+	s.Notes = []notes.Note{
+		{ID: 1, Text: "old", Created: now.Add(-10 * 24 * time.Hour)},
+		{ID: 2, Text: "new", Created: now.Add(-1 * time.Hour)},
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
+	if out != "removed 1 notes\n" {
+		t.Fatalf("got %q", out)
+	}
+
+	again, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "new" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestPruneRefusesDaysLessThanOne(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+	s, err := notes.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	s.Notes = []notes.Note{{ID: 1, Text: "keep", Created: time.Now().UTC().Add(-30 * 24 * time.Hour)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+
+	if err := run([]string{"prune", "0"}); err == nil {
+		t.Fatal("want an error")
+	}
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
+	w.Close()
+	os.Stdout = old
+	var buf bytes.Buffer
+	if _, err := io.Copy(&buf, r); err != nil {
+		t.Fatal(err)
+	}
+	r.Close()
+	return buf.String()
+}
diff --git a/notes.go b/notes.go
index cabd227..8e07d4b 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,23 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// Prune deletes notes created more than days times 24 hours before now.
+// days must be at least 1. It returns how many notes were removed.
+func (s *Store) Prune(days int) (int, error) {
+	if days < 1 {
+		return 0, errors.New("days must be at least 1")
+	}
+	cutoff := s.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)
+	kept := make([]Note, 0, len(s.Notes))
+	removed := 0
+	for _, n := range s.Notes {
+		if n.Created.Before(cutoff) {
+			removed++
+			continue
+		}
+		kept = append(kept, n)
+	}
+	s.Notes = kept
+	return removed, s.Save()
+}
diff --git a/notes_test.go b/notes_test.go
index d64df65..71f392d 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,54 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestPruneRemovesNotesOlderThanNDays(t *testing.T) {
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
+	removed, err := s.Prune(7)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if removed != 1 {
+		t.Fatalf("removed = %d", removed)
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
+func TestPruneRefusesDaysLessThanOne(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{{ID: 1, Text: "keep", Created: now.Add(-30 * 24 * time.Hour)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+	if _, err := s.Prune(0); err == nil {
+		t.Fatal("want an error")
+	}
+	if _, err := s.Prune(-3); err == nil {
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
