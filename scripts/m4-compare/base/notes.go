// Package notes keeps short notes in a JSON file.
package notes

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"sort"
	"strings"
	"time"
)

// Note is one saved note.
type Note struct {
	ID      int       `json:"id"`
	Text    string    `json:"text"`
	Created time.Time `json:"created"`
}

// Store holds the notes in memory and saves them to Path.
type Store struct {
	Path  string
	Notes []Note
	// Now is the clock; tests set it.
	Now func() time.Time
}

// Open reads the notes at path. A missing file is an empty store.
func Open(path string) (*Store, error) {
	s := &Store{Path: path, Now: time.Now}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.Notes); err != nil {
		return nil, err
	}
	return s, nil
}

// Save writes the notes to Path.
func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.Notes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, append(data, '\n'), 0o644)
}

// Add saves a new note and returns it.
func (s *Store) Add(text string) (Note, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Note{}, errors.New("a note needs some text")
	}
	id := 1
	for _, n := range s.Notes {
		if n.ID >= id {
			id = n.ID + 1
		}
	}
	n := Note{ID: id, Text: text, Created: s.Now().UTC()}
	s.Notes = append(s.Notes, n)
	return n, s.Save()
}

// List returns the notes, newest first.
func (s *Store) List() []Note {
	out := append([]Note(nil), s.Notes...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}
