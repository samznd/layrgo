package notes

import (
	"context"
	"errors"
	"testing"
	"time"

	"sample/backend/internal/modules/notes/contract"
	"sample/backend/internal/platform/db"
)

func newTestRepo(t *testing.T) *Repository {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.Migrate(ctx, conn, Name, MigrationFiles()); err != nil {
		t.Fatal(err)
	}
	return NewRepository(conn)
}

func TestRepositoryRoundTripNewestFirst(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	older, err := repo.Create(ctx, contract.Note{Title: "older", CreatedAt: base})
	if err != nil {
		t.Fatal(err)
	}
	newer, err := repo.Create(ctx, contract.Note{Title: "newer", Body: "b", CreatedAt: base.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, older.ID)
	if err != nil || got.Title != "older" || !got.CreatedAt.Equal(base) {
		t.Fatalf("Get = %+v, %v", got, err)
	}

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != newer.ID || list[1].ID != older.ID {
		t.Fatalf("List order = %+v", list)
	}

	if _, err := repo.Get(ctx, 999); !errors.Is(err, contract.ErrNotFound) {
		t.Fatalf("missing: err = %v", err)
	}
}
