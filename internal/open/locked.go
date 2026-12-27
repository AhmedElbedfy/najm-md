package open

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"os"

	"github.com/AhmedElbedfy/majarra-core/format"
	"github.com/AhmedElbedfy/majarra-core/fsguard"
)

// decrypt opens the bytes of a locked file, with errors for the user.
func decrypt(k *format.Keyring, raw []byte) ([]byte, error) {
	text, _, err := k.Decrypt(raw, nil)
	switch {
	case err == nil:
		return text, nil
	case errors.Is(err, format.ErrClosed):
		return nil, ErrLocked
	case errors.Is(err, format.ErrWrongKey):
		return nil, ErrWrongPassword
	case errors.Is(err, format.ErrTampered):
		return nil, ErrDamaged
	case errors.Is(err, format.ErrNoKey):
		return nil, ErrServerKey
	case errors.Is(err, format.ErrUnsupportedVersion):
		return nil, ErrNewer
	case errors.Is(err, format.ErrTooLarge):
		return nil, ErrTooLarge
	}
	return nil, ErrNotLocked
}

// Unlock opens a locked file with keys and shows its text. File closes keys
// when it locks again. If it fails, the file stays locked and keys belong to
// the caller.
func (f *File) Unlock(keys *format.Keyring) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	old := f.keys
	f.keys = keys
	if err := f.read(f.doc.Path); err != nil {
		f.keys = old
		return err
	}
	if old != keys {
		old.Close()
	}
	return nil
}

// Hold gives a damaged locked file the keys that open its earlier versions.
func (f *File) Hold(keys *format.Keyring) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys.Close()
	f.keys = keys
	d := f.lockedDoc()
	d.Damaged = true
	f.doc = d
}

// Lock forgets the password and the text. It needs nothing from the disk.
func (f *File) Lock() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.doc.Encrypted {
		return
	}
	f.keys.Close()
	f.keys = nil
	f.doc = f.lockedDoc()
}

func (f *File) lockedDoc() *Document {
	return &Document{
		Path: f.doc.Path, Dir: f.doc.Dir, Name: f.doc.Name, InWorkspace: f.doc.InWorkspace,
		Size: f.doc.Size, Modified: f.doc.Modified, Encrypted: true, Locked: true, Damaged: f.doc.Damaged,
		Title: strings.TrimSuffix(f.doc.Name, f.doc.Name[len(f.doc.Name)-len(LockedExt):]), Headings: []Heading{},
	}
}

// Keys is the keyring of an open locked file, or nil.
func (f *File) Keys() *format.Keyring {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.keys
}

// plain returns the text in raw, bytes of this file or an earlier version.
// The caller holds f.mu.
func (f *File) plain(raw []byte) ([]byte, error) {
	if !f.doc.Encrypted {
		return raw, nil
	}
	if f.keys == nil {
		return nil, ErrLocked
	}
	return decrypt(f.keys, raw)
}

// Plain is the text in raw, which came from this file, its history or its
// unsaved text.
func (f *File) Plain(raw []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.plain(raw)
}

// Seal returns text as it goes to disk: encrypted for a locked file, and
// opened again to be sure.
func (f *File) Seal(text []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.doc.Encrypted {
		return text, nil
	}
	if f.keys == nil {
		return nil, ErrLocked
	}
	raw, err := f.keys.Encrypt(text, nil)
	if err != nil {
		return nil, err
	}
	if back, err := decrypt(f.keys, raw); err != nil || !bytes.Equal(back, text) {
		return nil, errors.New("the encrypted text could not be checked, so nothing was written")
	}
	return raw, nil
}

// Switch points an open file at its new form in the same folder, after it was
// locked with a password (keys set) or its password was removed (nil).
func (f *File) Switch(name string, keys *format.Keyring) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys.Close()
	f.keys = keys
	f.rel = path.Join(path.Dir(f.rel), name)
	abs := filepath.Join(filepath.Dir(f.doc.Path), name)
	kind, _ := Kind(name)
	d := *f.doc
	d.Path, d.Name, d.Encrypted, d.Locked, d.Damaged = abs, name, kind == LockedExt, false, false
	f.doc = &d
	return f.read(abs)
}

// Spot is one file name next to an open file, or anywhere (SpotAt).
type Spot struct {
	Path string // full path
	root *Root
	rel  string
	own  bool
}

func (f *File) spot(rel string) Spot {
	return Spot{filepath.Join(f.root.Dir, filepath.FromSlash(rel)), f.root, rel, false}
}

// Beside returns the spot called name in this file's folder. It is valid
// while the file is open.
func (f *File) Beside(name string) Spot {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.spot(path.Join(path.Dir(f.rel), name))
}

// SpotAt returns the spot for a full path. Close it after use.
func SpotAt(abs string) (Spot, error) {
	p, err := CheckPath(abs)
	if err != nil {
		return Spot{}, err
	}
	dir, base := filepath.Split(p)
	r, err := OpenRoot(dir)
	if err != nil {
		return Spot{}, err
	}
	return Spot{p, r, base, true}, nil
}

// Close releases the folder of a spot from SpotAt.
func (s Spot) Close() {
	if s.own {
		s.root.Close()
	}
}

// Read returns the bytes there. fs.ErrNotExist means there is nothing.
func (s Spot) Read() ([]byte, error) {
	b, _, err := s.root.docs.ReadFile(s.rel)
	return b, err
}

// Create writes a file that must not exist yet, with the permissions of like.
func (s Spot) Create(data []byte, like Spot) error {
	if _, err := s.root.docs.Stat(s.rel); err == nil {
		return ErrExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return s.root.docs.WriteFileAtomic(s.rel, data, like.perm(), nil)
}

// Replace swaps the file's content in one step if it still has the SHA-256 expect.
func (s Spot) Replace(data []byte, expect [32]byte) error {
	return s.root.docs.WriteFileAtomic(s.rel, data, s.perm(), &expect)
}

func (s Spot) perm() fs.FileMode {
	if st, err := s.root.docs.Stat(s.rel); err == nil {
		return st.Mode().Perm()
	}
	return 0o644
}

// Remove deletes the file.
func (s Spot) Remove() error { return s.root.docs.Remove(s.rel) }

// Has reports whether the file is there with this SHA-256.
func (s Spot) Has(sum [32]byte) bool {
	b, err := s.Read()
	return err == nil && fsguard.Sum(b) == sum
}

var tempRe = regexp.MustCompile(`^\.(.+)\.tmp-[0-9a-f]{16}$`)

// CleanTemp removes temporary files that a save of this name left behind when
// Najm or the PC was stopped in the middle. Another program may be writing a
// recent one, so those stay.
func (s Spot) CleanTemp(now time.Time) {
	d, err := os.OpenRoot(s.root.Dir)
	if err != nil {
		return
	}
	defer func() { _ = d.Close() }()
	dir := path.Dir(s.rel)
	es, err := fs.ReadDir(d.FS(), dir)
	if err != nil {
		return
	}
	for _, e := range es {
		m := tempRe.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() || !strings.EqualFold(m[1], path.Base(s.rel)) {
			continue
		}
		if st, err := e.Info(); err == nil && now.Sub(st.ModTime()) > time.Minute {
			_ = d.Remove(path.Join(dir, e.Name()))
		}
	}
}
