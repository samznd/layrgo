package notes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"sample/backend/internal/modules/notes/contract"
)

// Repository is the only code that touches the notes table.
type Repository struct {
	db *sql.DB
}

// NewRepository returns a repository using db.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create stores n and returns it with its id.
func (r *Repository) Create(ctx context.Context, n contract.Note) (contract.Note, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO notes (title, body, created_at) VALUES (?, ?, ?)`,
		n.Title, n.Body, n.CreatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return contract.Note{}, fmt.Errorf("insert note: %w", err)
	}
	if n.ID, err = res.LastInsertId(); err != nil {
		return contract.Note{}, fmt.Errorf("insert note: %w", err)
	}
	return n, nil
}

// Get returns the note with the given id, or contract.ErrNotFound.
func (r *Repository) Get(ctx context.Context, id int64) (contract.Note, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, title, body, created_at FROM notes WHERE id = ?`, id)
	n, err := scanNote(row)
	if errors.Is(err, sql.ErrNoRows) {
		return contract.Note{}, contract.ErrNotFound
	}
	if err != nil {
		return contract.Note{}, fmt.Errorf("get note %d: %w", id, err)
	}
	return n, nil
}

// List returns all notes, newest first.
func (r *Repository) List(ctx context.Context) ([]contract.Note, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, body, created_at FROM notes ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()

	notes := []contract.Note{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("list notes: %w", err)
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return notes, nil
}

type scanner interface{ Scan(dest ...any) error }

func scanNote(s scanner) (contract.Note, error) {
	var (
		n       contract.Note
		created string
	)
	if err := s.Scan(&n.ID, &n.Title, &n.Body, &created); err != nil {
		return contract.Note{}, err
	}
	t, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return contract.Note{}, fmt.Errorf("parse created_at %q: %w", created, err)
	}
	n.CreatedAt = t
	return n, nil
}
