// Package history keeps earlier versions of the files Najm saves. Before a
// save the old content is stored if history doesn't have it yet, and after
// it the new content, so every version can come back.
//
// A version is stored as the file was on disk: the text of a plain file, and
// the encrypted bytes of a locked one, which are a complete .md.enc file.
package history

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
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

	Locked bool `json:"locked"` // stored encrypted
	sum    string
}

func (v Version) file() string { return name(v.ID, v.Locked) }

func name(id string, locked bool) string {
	if locked {
		return id + lockedExt
	}
	return id + plainExt
}

const (
	plainExt  = ".md"
	lockedExt = ".md.enc"
)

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

// Add stores data as the newest version, unless it already is. locked says
// that data is encrypted.
func (s *Store) Add(path string, data []byte, locked bool) error {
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
	if err := s.dir.Write(folder(path)+"/"+name(id, locked), data); err != nil {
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
		if it.IsDir {
			continue
		}
		id, locked := strings.CutSuffix(it.Name, lockedExt)
		if !locked {
			id = strings.TrimSuffix(id, plainExt)
		}
		m := idRe.FindStringSubmatch(id)
		if m == nil {
			continue
		}
		ms, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			continue
		}
		out = append(out, Version{ID: id, Time: time.UnixMilli(ms).UTC(), Size: it.Size, Locked: locked, sum: m[2]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

// Read returns one version as it was stored, and checks that. locked says
// that it is encrypted.
func (s *Store) Read(path, id string) (data []byte, locked bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.list(folder(path)) {
		if v.ID != id {
			continue
		}
		b, err := s.dir.Read(folder(path) + "/" + v.file())
		if err != nil {
			return nil, false, ErrNoVersion
		}
		if sumOf(b) != v.sum {
			return nil, false, errors.New("this version is damaged")
		}
		return b, v.Locked, nil
	}
	return nil, false, ErrNoVersion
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
		if err := s.dir.Rename(a+"/"+v.file(), b+"/"+v.file()); err != nil {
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
		if err := s.dir.Remove(f + "/" + v.file()); err != nil {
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
			_ = s.dir.Remove(f + "/" + v.file())
			continue
		}
		left++
	}
	if left == 0 {
		_ = s.dir.Remove(f)
	}
}

// Convert writes every version of path in another form (encrypted, plain or
// under another password) into the folder stage, reads each one back, and
// changes nothing else. A version made just before, extra, joins them unless
// it is the newest already. It returns the names Drop needs later.
func (s *Store) Convert(path, stage string, extra []byte, extraLocked bool, conv func(data []byte, locked bool) ([]byte, bool, error)) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := folder(path)
	put := func(ms int64, data []byte, locked bool) error {
		out, enc, err := conv(data, locked)
		if err != nil {
			return err
		}
		n := stage + "/" + name(fmt.Sprintf("%013d-%s", ms, sumOf(out)), enc)
		if err := s.dir.Write(n, out); err != nil {
			return err
		}
		if back, err := s.dir.Read(n); err != nil || !bytes.Equal(back, out) {
			return errors.New("an earlier version could not be converted")
		}
		return nil
	}
	vs := s.list(f)
	var old []string
	for _, v := range vs {
		data, err := s.dir.Read(f + "/" + v.file())
		if err != nil {
			return nil, err
		}
		if err := put(v.Time.UnixMilli(), data, v.Locked); err != nil {
			return nil, err
		}
		old = append(old, v.file())
	}
	if extra != nil && (len(vs) == 0 || vs[0].sum != sumOf(extra)) {
		ms := s.now().UnixMilli()
		if len(vs) > 0 {
			ms = max(ms, vs[0].Time.UnixMilli()+1)
		}
		if err := put(ms, extra, extraLocked); err != nil {
			return nil, err
		}
	}
	return old, nil
}

// Adopt moves the versions in stage to path. It can run again after a crash.
func (s *Store) Adopt(stage, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := folder(path)
	var errs []error
	for _, v := range s.list(stage) {
		from, to := stage+"/"+v.file(), f+"/"+v.file()
		if s.dir.Exists(to) {
			errs = append(errs, s.dir.Remove(from))
			continue
		}
		if !s.dir.Exists(f) {
			errs = append(errs, s.dir.Make(f))
		}
		errs = append(errs, s.dir.Rename(from, to))
	}
	return errors.Join(errs...)
}

// Drop removes versions of path by the names Convert returned.
func (s *Store) Drop(path string, names []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := folder(path)
	var errs []error
	for _, n := range names {
		errs = append(errs, s.dir.Remove(f+"/"+n))
	}
	if len(s.list(f)) == 0 && s.dir.Exists(f) {
		_ = s.dir.Remove(f)
	}
	return errors.Join(errs...)
}
