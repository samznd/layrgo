# agents-3

## Score

```
commits since start          1
uncommitted files            0
files changed                README.md cmd/notes/main.go notes.go notes_test.go 
lines added/removed          4 files changed, 118 insertions(+), 4 deletions(-)
go vet                       passes
go test                      passes
new test functions           3
original tests               pass
original test file           tests added, none changed
```

## Diff from the start

```diff
diff --git a/README.md b/README.md
index 2bbcc9d..71a75bc 100644
--- a/README.md
+++ b/README.md
@@ -5,7 +5,11 @@ Keeps short notes in a JSON file.
 ```bash
 go run ./cmd/notes add "buy milk"
 go run ./cmd/notes list
+go run ./cmd/notes delete-older 30
 ```
 
+`delete-older` removes notes created more than the given number of days ago.
+A note created exactly that many days ago is kept.
+
 Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
 with `go test ./...`.
diff --git a/cmd/notes/main.go b/cmd/notes/main.go
index c3917eb..55c3cdf 100644
--- a/cmd/notes/main.go
+++ b/cmd/notes/main.go
@@ -1,7 +1,8 @@
-// Command notes adds and lists short notes.
+// Command notes adds, lists, and deletes short notes.
 //
-//	notes add <text>   save a note
-//	notes list         show the notes, newest first
+//	notes add <text>           save a note
+//	notes list                 show the notes, newest first
+//	notes delete-older <days>  delete notes older than <days>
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
+		return fmt.Errorf("usage: notes add <text> | notes list | notes delete-older <days>")
 	}
 	switch args[0] {
 	case "add":
@@ -44,6 +46,19 @@ func run(args []string) error {
 		for _, n := range s.List() {
 			fmt.Printf("%d  %s  %s\n", n.ID, n.Created.Format("2006-01-02"), n.Text)
 		}
+	case "delete-older":
+		if len(args) != 2 {
+			return fmt.Errorf("usage: notes delete-older <days>")
+		}
+		days, err := strconv.Atoi(args[1])
+		if err != nil || days < 0 {
+			return fmt.Errorf("days must be a non-negative integer")
+		}
+		n, err := s.DeleteOlderThan(days)
+		if err != nil {
+			return err
+		}
+		fmt.Printf("deleted %d notes\n", n)
 	default:
 		return fmt.Errorf("unknown command %q", args[0])
 	}
diff --git a/notes.go b/notes.go
index cabd227..05f6c62 100644
--- a/notes.go
+++ b/notes.go
@@ -74,3 +74,26 @@ func (s *Store) List() []Note {
 	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
 	return out
 }
+
+// DeleteOlderThan removes notes created more than days before Now and saves.
+// A note created exactly days ago is kept. It returns how many notes were removed.
+func (s *Store) DeleteOlderThan(days int) (int, error) {
+	if days < 0 {
+		return 0, errors.New("days must be a non-negative integer")
+	}
+	cutoff := s.Now().UTC().AddDate(0, 0, -days)
+	kept := s.Notes[:0]
+	deleted := 0
+	for _, n := range s.Notes {
+		if n.Created.UTC().Before(cutoff) {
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
index d64df65..34dba02 100644
--- a/notes_test.go
+++ b/notes_test.go
@@ -64,3 +64,75 @@ func TestIDsKeepGoingUp(t *testing.T) {
 		t.Fatalf("id = %d", n.ID)
 	}
 }
+
+func TestDeleteOlderThanRemovesNotesPastNDays(t *testing.T) {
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
+	n, err := s.DeleteOlderThan(7)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if n != 1 {
+		t.Fatalf("deleted = %d", n)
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
+func TestDeleteOlderThanKeepsNotesWhenNoneAreOld(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{{ID: 1, Text: "recent", Created: now.AddDate(0, 0, -1)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+	n, err := s.DeleteOlderThan(7)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if n != 0 {
+		t.Fatalf("deleted = %d", n)
+	}
+	again, err := Open(s.Path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(again.Notes) != 1 || again.Notes[0].Text != "recent" {
+		t.Fatalf("got %+v", again.Notes)
+	}
+}
+
+func TestDeleteOlderThanRefusesNegativeDays(t *testing.T) {
+	s := open(t)
+	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
+	s.Now = clock(now)
+	s.Notes = []Note{{ID: 1, Text: "keep", Created: now.AddDate(0, 0, -30)}}
+	if err := s.Save(); err != nil {
+		t.Fatal(err)
+	}
+	if _, err := s.DeleteOlderThan(-1); err == nil {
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
