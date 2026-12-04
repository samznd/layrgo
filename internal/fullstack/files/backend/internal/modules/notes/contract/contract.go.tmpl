// Package contract is everything other modules may use from the notes module:
// its types, its errors and the interface they call. Other modules import
// this package and nothing else from notes; internal/archtest enforces it.
package contract

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound means no note has the given id.
	ErrNotFound = errors.New("note not found")
	// ErrInvalid wraps validation failures, e.g. an empty title.
	ErrInvalid = errors.New("invalid note")
)

// Note is a stored note.
type Note struct {
	ID        int64
	Title     string
	Body      string
	CreatedAt time.Time
}

// Reader is how other modules read notes.
type Reader interface {
	Get(ctx context.Context, id int64) (Note, error)
}
