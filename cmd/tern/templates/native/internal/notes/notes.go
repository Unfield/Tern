// Package notes keeps notes in memory, with a few to start with. Swap it
// for a database when you need one; the pages stay the same.
package notes

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// Note is one note.
type Note struct {
	ID      int64     `json:"id"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
	Created time.Time `json:"created"`
}

// ErrNotFound is returned for unknown IDs.
var ErrNotFound = errors.New("note not found")

var (
	mu    sync.Mutex
	next  int64 = 1
	notes []Note
)

func init() {
	for _, n := range [][2]string{
		{"Welcome", "This app runs in a browser and as an iOS and Android app, from the same Svelte pages and Go code."},
		{"Groceries", "Bread, coffee, apples."},
		{"Ideas", "Add a field to notes, then show it on the note's page."},
	} {
		Add(n[0], n[1])
	}
}

// List returns the notes, newest first.
func List() []Note {
	mu.Lock()
	defer mu.Unlock()
	out := slices.Clone(notes)
	slices.Reverse(out)
	return out
}

// Add creates a note.
func Add(title, body string) Note {
	mu.Lock()
	defer mu.Unlock()
	n := Note{ID: next, Title: title, Body: body, Created: time.Now()}
	next++
	notes = append(notes, n)
	return n
}

// Get returns one note.
func Get(id int64) (Note, error) {
	mu.Lock()
	defer mu.Unlock()
	if i := slices.IndexFunc(notes, func(n Note) bool { return n.ID == id }); i >= 0 {
		return notes[i], nil
	}
	return Note{}, ErrNotFound
}

// Delete removes a note.
func Delete(id int64) error {
	mu.Lock()
	defer mu.Unlock()
	i := slices.IndexFunc(notes, func(n Note) bool { return n.ID == id })
	if i < 0 {
		return ErrNotFound
	}
	notes = slices.Delete(notes, i, i+1)
	return nil
}
