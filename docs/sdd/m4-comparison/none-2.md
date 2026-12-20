# none-2

## Score

```
commits since start          0
uncommitted files            4
files changed                README.md cmd/notes/main.go notes.go notes_test.go 
lines added/removed          4 files changed, 80 insertions(+), 4 deletions(-)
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
index c3917eb..8b36608 100644
--- a/cmd/notes/main.go
+++ b/cmd/notes/main.go
@@ -1,7 +1,8 @@
-// Command notes adds and lists short notes.
+// Command notes adds, lists, and deletes short notes.
 //
-//	notes add <text>   save a note
-//	notes list         show the notes, newest first
+//	notes add <text>              save a note
+//	notes list                    show the notes, newest first
+//	notes delete-older-than <days> delete notes older than N days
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
+		removed, err := s.DeleteOlderThan(days)
+		if err != nil {
+			return err
+		}
+		fmt.Printf("deleted %d notes\n", removed)
 	default:
 		return fmt.Errorf("unknown command %q", args[0])
 	}
diff --git a/notes.go b/notes.go
index cabd227..2824ae9 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,25 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// DeleteOlderThan removes notes created more than days ago and returns how many it removed.
+func (s *Store) DeleteOlderThan(days int) (int, error) {
+	if days < 0 {
+		return 0, errors.New("days must be zero or more")
+	}
+	cutoff := s.Now().UTC().AddDate(0, 0, -days)
+	kept := s.Notes[:0]
+	removed := 0
+	for _, n := range s.Notes {
+		if n.Created.Before(cutoff) {
+			removed++
+			continue
+		}
+		kept = append(kept, n)
+	}
+	if removed == 0 {
+		return 0, nil
+	}
+	s.Notes = kept
+	return removed, s.Save()
+}
diff --git a/notes_test.go b/notes_test.go
index d64df65..4355e6c 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,41 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestDeleteOlderThanRemovesOldNotes(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now.AddDate(0, 0, -10))
+	if _, err := s.Add("stale"); err != nil {
+		t.Fatal(err)
+	}
+	s.Now = clock(now.AddDate(0, 0, -7))
+	if _, err := s.Add("exactly seven days"); err != nil {
+		t.Fatal(err)
+	}
+	s.Now = clock(now.AddDate(0, 0, -1))
+	if _, err := s.Add("recent"); err != nil {
+		t.Fatal(err)
+	}
+	s.Now = clock(now)
+	removed, err := s.DeleteOlderThan(7)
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
+	if len(again.Notes) != 2 || again.Notes[0].Text != "exactly seven days" || again.Notes[1].Text != "recent" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestDeleteOlderThanRefusesNegativeDays(t *testing.T) {
+	if _, err := open(t).DeleteOlderThan(-1); err == nil {
+		t.Fatal("want an error")
+	}
+}
```
