# none-3

## Score

```
commits since start          0
uncommitted files            4
files changed                README.md cmd/notes/main.go notes.go notes_test.go 
lines added/removed          4 files changed, 82 insertions(+), 4 deletions(-)
go vet                       passes
go test                      passes
new test functions           2
original tests               pass
original test file           tests added, none changed
```

## Diff from the start

```diff
diff --git a/README.md b/README.md
index 2bbcc9d..596752e 100644
--- a/README.md
+++ b/README.md
@@ -5,6 +5,7 @@ Keeps short notes in a JSON file.
 ```bash
 go run ./cmd/notes add "buy milk"
 go run ./cmd/notes list
+go run ./cmd/notes delete-older-than 30
 ```
 
 Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
diff --git a/cmd/notes/main.go b/cmd/notes/main.go
index c3917eb..f691230 100644
--- a/cmd/notes/main.go
+++ b/cmd/notes/main.go
@@ -1,7 +1,8 @@
-// Command notes adds and lists short notes.
+// Command notes adds, lists, and deletes short notes.
 //
-//	notes add <text>   save a note
-//	notes list         show the notes, newest first
+//	notes add <text>                 save a note
+//	notes list                       show the notes, newest first
+//	notes delete-older-than <days>   delete notes older than days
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
+		return fmt.Errorf("usage: notes add <text> | notes list | notes delete-older-than <days>")
 	}
 	switch args[0] {
 	case "add":
@@ -44,6 +46,19 @@ func run(args []string) error {
 		for _, n := range s.List() {
 			fmt.Printf("%d  %s  %s\n", n.ID, n.Created.Format("2006-01-02"), n.Text)
 		}
+	case "delete-older-than":
+		if len(args) != 2 {
+			return fmt.Errorf("usage: notes delete-older-than <days>")
+		}
+		days, err := strconv.Atoi(args[1])
+		if err != nil {
+			return fmt.Errorf("days must be a number")
+		}
+		deleted, err := s.DeleteOlderThan(days)
+		if err != nil {
+			return err
+		}
+		fmt.Printf("deleted %d notes\n", deleted)
 	default:
 		return fmt.Errorf("unknown command %q", args[0])
 	}
diff --git a/notes.go b/notes.go
index cabd227..9ec6266 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,26 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// DeleteOlderThan removes notes created more than days ago and saves.
+// It returns how many notes were deleted.
+func (s *Store) DeleteOlderThan(days int) (int, error) {
+	if days < 1 {
+		return 0, errors.New("days must be at least 1")
+	}
+	cutoff := s.Now().UTC().AddDate(0, 0, -days)
+	kept := s.Notes[:0]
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
index d64df65..eff2e17 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,42 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestDeleteOlderThanRemovesOldNotes(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{
+		{ID: 1, Text: "too old", Created: now.AddDate(0, 0, -8)},
+		{ID: 2, Text: "exactly seven", Created: now.AddDate(0, 0, -7)},
+		{ID: 3, Text: "recent", Created: now.AddDate(0, 0, -1)},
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
+	if len(again.Notes) != 2 || again.Notes[0].Text != "exactly seven" || again.Notes[1].Text != "recent" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestDeleteOlderThanRefusesInvalidDays(t *testing.T) {
+	s := open(t)
+	s.Notes = []Note{{ID: 1, Text: "keep", Created: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}}
+	if _, err := s.DeleteOlderThan(0); err == nil {
+		t.Fatal("want an error")
+	}
+	if len(s.Notes) != 1 {
+		t.Fatalf("got %+v", s.Notes)
+	}
+}
```
