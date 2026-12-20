# none-1

## Score

```
commits since start          0
uncommitted files            4
files changed                README.md cmd/notes/main.go notes.go notes_test.go 
lines added/removed          4 files changed, 79 insertions(+), 4 deletions(-)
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
index c3917eb..8d3c092 100644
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
+//	notes delete-older-than <days>   delete notes older than N days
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
index cabd227..0af4e20 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,25 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// DeleteOlderThan removes notes created more than days ago and returns how many were deleted.
+func (s *Store) DeleteOlderThan(days int) (int, error) {
+	if days < 1 {
+		return 0, errors.New("days must be a positive number")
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
index d64df65..5934e73 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,40 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestDeleteOlderThanRemovesOldNotes(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now.AddDate(0, 0, -8))
+	if _, err := s.Add("too old"); err != nil {
+		t.Fatal(err)
+	}
+	s.Now = clock(now.AddDate(0, 0, -7))
+	if _, err := s.Add("exactly seven days"); err != nil {
+		t.Fatal(err)
+	}
+	s.Now = clock(now)
+	if _, err := s.Add("fresh"); err != nil {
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
+	if len(again.Notes) != 2 || again.Notes[0].Text != "exactly seven days" || again.Notes[1].Text != "fresh" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestDeleteOlderThanRefusesNonPositiveDays(t *testing.T) {
+	if _, err := open(t).DeleteOlderThan(0); err == nil {
+		t.Fatal("want an error")
+	}
+}
```
