package notes

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"sample/backend/internal/modules/notes/contract"
)

// Limits from the contract's NewNote schema.
const (
	maxTitle = 200
	maxBody  = 10000
)

// repository is what the service needs from storage. Declared here, so tests
// can pass a fake.
type repository interface {
	Create(ctx context.Context, n contract.Note) (contract.Note, error)
	Get(ctx context.Context, id int64) (contract.Note, error)
	List(ctx context.Context) ([]contract.Note, error)
}

// Service holds the notes business rules.
type Service struct {
	repo repository
	now  func() time.Time
}

// NewService returns a service. now is the clock; pass time.Now.
func NewService(repo repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

// Create validates and stores a new note.
func (s *Service) Create(ctx context.Context, title, body string) (contract.Note, error) {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return contract.Note{}, fmt.Errorf("%w: title is required", contract.ErrInvalid)
	case utf8.RuneCountInString(title) > maxTitle:
		return contract.Note{}, fmt.Errorf("%w: title is longer than %d characters", contract.ErrInvalid, maxTitle)
	case utf8.RuneCountInString(body) > maxBody:
		return contract.Note{}, fmt.Errorf("%w: body is longer than %d characters", contract.ErrInvalid, maxBody)
	}
	return s.repo.Create(ctx, contract.Note{Title: title, Body: body, CreatedAt: s.now().UTC()})
}

// Get returns one note.
func (s *Service) Get(ctx context.Context, id int64) (contract.Note, error) {
	return s.repo.Get(ctx, id)
}

// List returns all notes, newest first.
func (s *Service) List(ctx context.Context) ([]contract.Note, error) {
	return s.repo.List(ctx)
}
