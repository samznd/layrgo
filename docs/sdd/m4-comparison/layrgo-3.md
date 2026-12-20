# layrgo-3

## Score

```
commits since start          2
uncommitted files            0
files changed                README.md cmd/notes/main.go cmd/notes/main_test.go notes.go notes_test.go specs/features/001-prune-old-notes/spec.md specs/features/001-prune-old-notes/state.yaml 
lines added/removed          7 files changed, 281 insertions(+), 4 deletions(-)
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
index 2bbcc9d..fa14b16 100644
--- a/README.md
+++ b/README.md
@@ -5,7 +5,10 @@ Keeps short notes in a JSON file.
 ```bash
 go run ./cmd/notes add "buy milk"
 go run ./cmd/notes list
+go run ./cmd/notes prune 30
 ```
 
+`prune` deletes notes created more than the given number of days ago.
+
 Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
 with `go test ./...`.
diff --git a/cmd/notes/main.go b/cmd/notes/main.go
index c3917eb..5b72501 100644
--- a/cmd/notes/main.go
+++ b/cmd/notes/main.go
@@ -1,7 +1,8 @@
-// Command notes adds and lists short notes.
+// Command notes adds, lists and prunes short notes.
 //
-//	notes add <text>   save a note
-//	notes list         show the notes, newest first
+//	notes add <text>    save a note
+//	notes list          show the notes, newest first
+//	notes prune <days>  delete notes older than <days> days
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
+		if err != nil || days < 1 {
+			return fmt.Errorf("days must be a positive whole number")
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
index 0000000..d9758be
--- /dev/null
+++ b/cmd/notes/main_test.go
@@ -0,0 +1,105 @@
+package main
+
+import (
+	"bytes"
+	"encoding/json"
+	"io"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+	"time"
+
+	"notes"
+)
+
+func TestPruneCommandDeletesOldNotesAndPrintsTheCount(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+	now := time.Now().UTC()
+	writeNotes(t, path, []notes.Note{
+		{ID: 1, Text: "too old", Created: now.AddDate(0, 0, -10)},
+		{ID: 2, Text: "keep me", Created: now.AddDate(0, 0, -1)},
+	})
+
+	out := captureStdout(t, func() {
+		if err := run([]string{"prune", "7"}); err != nil {
+			t.Fatal(err)
+		}
+	})
+	if strings.TrimSpace(out) != "deleted 1 notes" {
+		t.Fatalf("stdout = %q", out)
+	}
+
+	listed := captureStdout(t, func() {
+		if err := run([]string{"list"}); err != nil {
+			t.Fatal(err)
+		}
+	})
+	if !strings.Contains(listed, "keep me") || strings.Contains(listed, "too old") {
+		t.Fatalf("list = %q", listed)
+	}
+}
+
+func TestPruneCommandRefusesBadDays(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "notes.json")
+	t.Setenv("NOTES_FILE", path)
+	now := time.Now().UTC()
+	writeNotes(t, path, []notes.Note{
+		{ID: 1, Text: "keep me", Created: now.AddDate(0, 0, -10)},
+	})
+
+	for _, args := range [][]string{
+		{"prune"},
+		{"prune", "0"},
+		{"prune", "-3"},
+		{"prune", "week"},
+	} {
+		if err := run(args); err == nil {
+			t.Fatalf("%v: want an error", args)
+		}
+	}
+
+	listed := captureStdout(t, func() {
+		if err := run([]string{"list"}); err != nil {
+			t.Fatal(err)
+		}
+	})
+	if !strings.Contains(listed, "keep me") {
+		t.Fatalf("list = %q", listed)
+	}
+}
+
+func writeNotes(t *testing.T, path string, ns []notes.Note) {
+	t.Helper()
+	data, err := json.MarshalIndent(ns, "", "  ")
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
+		t.Fatal(err)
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
+	if err := r.Close(); err != nil {
+		t.Fatal(err)
+	}
+	return buf.String()
+}
diff --git a/notes.go b/notes.go
index cabd227..9ea0d35 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,26 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// Prune deletes notes created more than days before now and saves.
+// A note created exactly days ago is kept. days must be at least 1.
+func (s *Store) Prune(days int) (int, error) {
+	if days < 1 {
+		return 0, errors.New("days must be a positive whole number")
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
+	s.Notes = kept
+	if deleted == 0 {
+		return 0, nil
+	}
+	return deleted, s.Save()
+}
diff --git a/notes_test.go b/notes_test.go
index d64df65..5e73bbf 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,58 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestPruneDeletesNotesOlderThanNDays(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{
+		{ID: 1, Text: "too old", Created: now.AddDate(0, 0, -3).Add(-time.Second)},
+		{ID: 2, Text: "exactly three days", Created: now.AddDate(0, 0, -3)},
+		{ID: 3, Text: "recent", Created: now.AddDate(0, 0, -1)},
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
+
+	again, err := Open(s.Path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	got := again.List()
+	if len(got) != 2 || got[0].Text != "recent" || got[1].Text != "exactly three days" {
+		t.Fatalf("got %+v", got)
+	}
+}
+
+func TestPruneRefusesNonPositiveDays(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{{ID: 1, Text: "keep me", Created: now.AddDate(0, 0, -10)}}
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
+	if len(again.Notes) != 1 || again.Notes[0].Text != "keep me" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
```
