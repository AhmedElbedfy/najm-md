// Package history keeps earlier versions of the files Najm saves. Before a
// save the old content is stored if history doesn't have it yet, and after
// it the new content, so every version can come back.
package history

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

// Limits.
const (
	MaxAge      = 30 * 24 * time.Hour // counted from when a version was replaced
	MaxVersions = 200                 // for one file
	MaxBytes    = 64 << 20            // for one file
)

// ErrNoVersion means the version was removed or never existed.
var ErrNoVersion = errors.New("this version is no longer in history")

// Version is one stored copy.
type Version struct {
	ID   string    `json:"id"`
	Time time.Time `json:"time"`
	Size int64     `json:"size"`
	sum  string
}

// Store keeps versions in Najm's own folder.
type Store struct {
	mu  sync.Mutex
	dir *appdata.Dir
	now func() time.Time
}

// New uses dir\history.
func New(dir *appdata.Dir) *Store { return &Store{dir: dir, now: time.Now} }

// A version's file name: time in milliseconds, then part of its SHA-256.
var idRe = regexp.MustCompile(`^(\d{13})-([0-9a-f]{16})$`)

func folder(path string) string { return "history/" + appdata.Key(path) }

func sumOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

// Add stores data as the newest version, unless it already is.
func (s *Store) Add(path string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	vs := s.list(folder(path))
	ms := s.now().UnixMilli()
	if len(vs) > 0 {
		if vs[0].sum == sumOf(data) {
			return nil
		}
		if last := vs[0].Time.UnixMilli(); ms <= last { // two saves in one millisecond, or the clock went back
			ms = last + 1
		}
	}
	id := fmt.Sprintf("%013d-%s", ms, sumOf(data))
	if err := s.dir.Write(folder(path)+"/"+id+".md", data); err != nil {
		return err
	}
	s.prune(folder(path))
	return nil
}

// List returns the file's versions, newest first.
func (s *Store) List(path string) []Version {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list(folder(path))
}

func (s *Store) list(f string) []Version {
	out := []Version{}
	for _, it := range s.dir.List(f) {
		if it.IsDir || len(it.Name) < 4 {
			continue
		}
		id := it.Name[:len(it.Name)-3]
		m := idRe.FindStringSubmatch(id)
		if m == nil {
			continue
		}
		ms, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			continue
		}
		out = append(out, Version{ID: id, Time: time.UnixMilli(ms).UTC(), Size: it.Size, sum: m[2]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

// Read returns one version and checks that it is what was stored.
func (s *Store) Read(path, id string) ([]byte, error) {
	m := idRe.FindStringSubmatch(id)
	if m == nil {
		return nil, ErrNoVersion
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := s.dir.Read(folder(path) + "/" + id + ".md")
	if err != nil {
		return nil, ErrNoVersion
	}
	if sumOf(b) != m[2] {
		return nil, errors.New("this version is damaged")
	}
	return b, nil
}

// Move follows a renamed file. If the new name has history of its own, both
// are kept together.
func (s *Store) Move(from, to string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, b := folder(from), folder(to)
	if a == b || !s.dir.Exists(a) {
		return nil
	}
	if !s.dir.Exists(b) {
		return s.dir.Rename(a, b)
	}
	for _, v := range s.list(a) {
		if err := s.dir.Rename(a+"/"+v.ID+".md", b+"/"+v.ID+".md"); err != nil {
			return err
		}
	}
	return s.dir.Remove(a)
}

// Clear removes every version of a file.
func (s *Store) Clear(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := folder(path)
	for _, v := range s.list(f) {
		if err := s.dir.Remove(f + "/" + v.ID + ".md"); err != nil {
			return err
		}
	}
	return s.dir.Remove(f)
}

// Prune applies the limits to every file. Run it once at start.
func (s *Store) Prune() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, it := range s.dir.List("history") {
		if it.IsDir {
			s.prune("history/" + it.Name)
		}
	}
}

func (s *Store) prune(f string) {
	vs := s.list(f)
	var total int64
	left := 0
	for i, v := range vs {
		total += v.Size
		// A version ages from the moment the next one replaced it: a file
		// last changed a year ago must still have its old text tomorrow if
		// it is saved today.
		since := v.Time
		if i > 0 {
			since = vs[i-1].Time
		}
		if s.now().Sub(since) > MaxAge || i >= MaxVersions || (i > 1 && total > MaxBytes) {
			_ = s.dir.Remove(f + "/" + v.ID + ".md")
			continue
		}
		left++
	}
	if left == 0 {
		_ = s.dir.Remove(f)
	}
}
