// Package drafts keeps text that was typed but not saved, so a crash, a
// power cut or a silent update of Najm never loses it. A draft is removed
// when its file is saved or the user discards the changes.
package drafts

import (
	"sync"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

// MaxAge is how long a draft nobody came back for is kept.
const MaxAge = 90 * 24 * time.Hour

// Draft is the unsaved text of one file.
type Draft struct {
	Path string    `json:"path"`
	Time time.Time `json:"time"`
	Base string    `json:"base"` // SHA-256 of the file the text was typed over
	Text string    `json:"text,omitempty"`
	// Sealed is the text of a locked file: a complete .md.enc file under
	// that file's password. Text is empty then.
	Sealed []byte `json:"sealed,omitempty"`
}

// Store keeps drafts in Najm's own folder. When one can't be written (a full
// disk) it stays in memory, so locking a file still doesn't lose its text.
type Store struct {
	dir  *appdata.Dir
	mu   sync.Mutex
	held map[string]Draft // by file name
}

// New uses dir\drafts.
func New(dir *appdata.Dir) *Store { return &Store{dir: dir, held: map[string]Draft{}} }

func file(path string) string { return "drafts/" + appdata.Key(path) + ".json" }

// Save replaces the file's draft. After an error the draft is kept in memory.
func (s *Store) Save(d Draft) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := file(d.Path)
	if err := s.dir.WriteJSON(n, d); err != nil {
		s.held[n] = d
		return err
	}
	delete(s.held, n)
	return nil
}

// Load returns the file's draft, if there is one.
func (s *Store) Load(path string) (Draft, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.held[file(path)]; ok {
		return d, true
	}
	var d Draft
	if err := s.dir.ReadJSON(file(path), &d); err != nil || d.Path == "" {
		return Draft{}, false
	}
	return d, true
}

// Remove deletes the file's draft.
func (s *Store) Remove(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.held, file(path))
	return s.dir.Remove(file(path))
}

// Flush tries once more to write the drafts that are only in memory.
func (s *Store) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for n, d := range s.held {
		if s.dir.WriteJSON(n, d) == nil {
			delete(s.held, n)
		}
	}
}

// Move follows a renamed file.
func (s *Store) Move(from, to string) error {
	d, ok := s.Load(from)
	if !ok {
		return nil
	}
	d.Path = to
	if err := s.Save(d); err != nil {
		return err
	}
	if file(from) == file(to) {
		return nil
	}
	return s.Remove(from)
}

// All returns every draft and removes the ones older than MaxAge.
func (s *Store) All(now time.Time) []Draft {
	var out []Draft
	for _, it := range s.dir.List("drafts") {
		var d Draft
		if it.IsDir || s.dir.ReadJSON("drafts/"+it.Name, &d) != nil || d.Path == "" {
			continue
		}
		if now.Sub(d.Time) > MaxAge {
			_ = s.dir.Remove("drafts/" + it.Name)
			continue
		}
		out = append(out, d)
	}
	return out
}
