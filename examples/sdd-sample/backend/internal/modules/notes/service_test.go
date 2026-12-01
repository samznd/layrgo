package notes

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"sample/backend/internal/modules/notes/contract"
)

// fakeRepo is an in-memory repository.
type fakeRepo struct {
	notes []contract.Note
}

func (f *fakeRepo) Create(_ context.Context, n contract.Note) (contract.Note, error) {
	n.ID = int64(len(f.notes) + 1)
	f.notes = append(f.notes, n)
	return n, nil
}

func (f *fakeRepo) Get(_ context.Context, id int64) (contract.Note, error) {
	for _, n := range f.notes {
		if n.ID == id {
			return n, nil
		}
	}
	return contract.Note{}, contract.ErrNotFound
}

func (f *fakeRepo) List(context.Context) ([]contract.Note, error) {
	return f.notes, nil
}

var fixedNow = func() time.Time { return time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC) }

func TestCreateTrimsTitleAndSetsTime(t *testing.T) {
	svc := NewService(&fakeRepo{}, fixedNow)

	n, err := svc.Create(context.Background(), "  Groceries  ", "milk")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if n.Title != "Groceries" || n.Body != "milk" || n.ID != 1 || !n.CreatedAt.Equal(fixedNow()) {
		t.Fatalf("got %+v", n)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	tests := map[string]struct{ title, body string }{
		"empty title":    {"", ""},
		"blank title":    {"   ", ""},
		"title too long": {strings.Repeat("a", maxTitle+1), ""},
		"body too long":  {"ok", strings.Repeat("b", maxBody+1)},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			svc := NewService(&fakeRepo{}, fixedNow)
			_, err := svc.Create(context.Background(), tc.title, tc.body)
			if !errors.Is(err, contract.ErrInvalid) {
				t.Fatalf("err = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestGetMissingNote(t *testing.T) {
	svc := NewService(&fakeRepo{}, fixedNow)
	if _, err := svc.Get(context.Background(), 42); !errors.Is(err, contract.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
