// Package trash holds deleted files for 30 days. The copy is written and
// checked first; only then may the caller remove the original.
package trash

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"sort"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

// MaxAge is how long a deleted file can come back.
const MaxAge = 30 * 24 * time.Hour

// ErrGone means the item is no longer in the trash.
var ErrGone = errors.New("this file is no longer in the trash")

// Item is one deleted file.
type Item struct {
	ID      string    `json:"id"`
	Path    string    `json:"path"` // where it was
	Name    string    `json:"name"`
	Deleted time.Time `json:"deleted"`
	Size    int64     `json:"size"`
	Unsaved bool      `json:"unsaved,omitempty"` // text whose file was gone when Najm started
}

// Store keeps deleted files in Najm's own folder.
type Store struct {
	dir *appdata.Dir
	now func() time.Time
}

// New uses dir\trash.
func New(dir *appdata.Dir) *Store { return &Store{dir: dir, now: time.Now} }

var idRe = regexp.MustCompile(`^[0-9a-f]{24}$`)

// NewID makes the ID of an item before it is stored.
func NewID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

// Put stores a copy and reads it back to be sure.
func (s *Store) Put(path, name string, data []byte, unsaved bool) (Item, error) {
	return s.Store(Item{ID: NewID(), Path: path, Name: name, Deleted: s.now().UTC(), Unsaved: unsaved}, data)
}

// Store is Put for an item that has its ID and time already.
func (s *Store) Store(it Item, data []byte) (Item, error) {
	if !idRe.MatchString(it.ID) {
		return Item{}, ErrGone
	}
	it.Size = int64(len(data))
	f := "trash/" + it.ID
	fail := func(err error) (Item, error) {
		_ = s.Remove(it.ID)
		return Item{}, err
	}
	if err := s.dir.Write(f+"/data", data); err != nil {
		return fail(err)
	}
	if got, err := s.dir.Read(f + "/data"); err != nil || !bytes.Equal(got, data) {
		return fail(errors.New("the copy in the trash could not be checked"))
	}
	if err := s.dir.WriteJSON(f+"/info.json", it); err != nil {
		return fail(err)
	}
	return it, nil
}

// List returns what can be restored, newest first.
func (s *Store) List() []Item {
	out := []Item{}
	for _, e := range s.dir.List("trash") {
		if it, ok := s.info(e.Name); ok {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Deleted.After(out[j].Deleted) })
	return out
}

func (s *Store) info(id string) (Item, bool) {
	var it Item
	if !idRe.MatchString(id) || s.dir.ReadJSON("trash/"+id+"/info.json", &it) != nil || it.ID != id {
		return Item{}, false
	}
	return it, true
}

// Read returns a deleted file.
func (s *Store) Read(id string) (Item, []byte, error) {
	it, ok := s.info(id)
	if !ok {
		return Item{}, nil, ErrGone
	}
	b, err := s.dir.Read("trash/" + id + "/data")
	if err != nil {
		return Item{}, nil, ErrGone
	}
	return it, b, nil
}

// Remove deletes an item for good.
func (s *Store) Remove(id string) error {
	if !idRe.MatchString(id) {
		return ErrGone
	}
	f := "trash/" + id
	err := errors.Join(s.dir.Remove(f+"/info.json"), s.dir.Remove(f+"/data"))
	return errors.Join(err, s.dir.Remove(f))
}

// Prune removes items older than MaxAge. Run it once at start.
func (s *Store) Prune() {
	for _, it := range s.List() {
		if s.now().Sub(it.Deleted) > MaxAge {
			_ = s.Remove(it.ID)
		}
	}
}
