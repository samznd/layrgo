package notes

import (
	"path/filepath"
	"testing"
	"time"
)

func clock(t time.Time) func() time.Time { return func() time.Time { return t } }

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAddSavesTheNote(t *testing.T) {
	s := open(t)
	s.Now = clock(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if _, err := s.Add("  buy milk "); err != nil {
		t.Fatal(err)
	}
	again, err := Open(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Notes) != 1 || again.Notes[0].Text != "buy milk" || again.Notes[0].ID != 1 {
		t.Fatalf("got %+v", again.Notes)
	}
}

func TestAddRefusesEmptyText(t *testing.T) {
	if _, err := open(t).Add("   "); err == nil {
		t.Fatal("want an error")
	}
}

func TestListIsNewestFirst(t *testing.T) {
	s := open(t)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, text := range []string{"first", "second", "third"} {
		s.Now = clock(day.AddDate(0, 0, i))
		if _, err := s.Add(text); err != nil {
			t.Fatal(err)
		}
	}
	got := s.List()
	if got[0].Text != "third" || got[2].Text != "first" {
		t.Fatalf("got %+v", got)
	}
}

func TestIDsKeepGoingUp(t *testing.T) {
	s := open(t)
	s.Notes = []Note{{ID: 7, Text: "old"}}
	n, err := s.Add("new")
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != 8 {
		t.Fatalf("id = %d", n.ID)
	}
}
