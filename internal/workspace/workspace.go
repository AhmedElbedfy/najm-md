// Package workspace is the folder the user picked for their notes: its tree,
// and making, renaming, moving and deleting what is in it.
//
// The page never sends paths. It gets an ID for every file and folder, and
// a new name is always one name, never a path. Everything goes through a
// majarra-core fsguard rooted at the workspace.
package workspace

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AhmedElbedfy/majarra-core/fsguard"

	"github.com/AhmedElbedfy/najm-md/internal/editor"
	"github.com/AhmedElbedfy/najm-md/internal/open"
	"github.com/AhmedElbedfy/najm-md/internal/search"
)

// MaxItems is the largest tree Najm shows.
const MaxItems = 20000

// Errors shown to the user.
var (
	ErrNoItem    = errors.New("this item is no longer in the workspace")
	ErrBadFolder = errors.New("pick a folder of your own, for example one inside Documents")
	ErrName      = errors.New("this name can't be used in Windows")
	ErrExists    = errors.New("there is already something with this name here")
	ErrNotEmpty  = errors.New("this folder isn't empty; move or delete what is in it first (it may hold files Najm doesn't show, such as pictures)")
	ErrInside    = errors.New("a folder can't be moved into itself")
	ErrInUse     = errors.New("Windows says this is in use; close other programs that have it open")
)

// Node is one file or folder in the tree.
type Node struct {
	ID       string    `json:"id"`
	Parent   string    `json:"parent"` // "" at the top
	Name     string    `json:"name"`
	Dir      bool      `json:"dir,omitempty"`
	Locked   bool      `json:"locked,omitempty"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

type item struct {
	Node
	rel   string
	cloud bool // kept online by OneDrive: reading it would download it
}

// Space is an open workspace.
type Space struct {
	Root  *open.Root // what open documents in the workspace read through
	Index *search.Index

	dir   string
	guard *fsguard.Guard
	key   []byte
	stop  chan struct{}
	once  sync.Once

	scan      sync.Mutex // one Scan at a time
	mu        sync.Mutex
	items     map[string]item
	order     []string
	truncated bool
	shown     map[string]string // slash path -> text of a locked file that is open now
}

// Check refuses folders that would be a mistake as a workspace: a whole
// drive, Windows itself and Najm's own folder.
func Check(dir, dataDir string) (string, error) {
	if dir == "" || !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\?\`) || strings.HasPrefix(dir, `\\.\`) {
		return "", ErrBadFolder
	}
	dir = filepath.Clean(dir)
	if vol := filepath.VolumeName(dir); !strings.HasPrefix(vol, `\\`) && strings.Trim(dir[len(vol):], `/\`) == "" {
		return "", ErrBadFolder
	}
	for _, bad := range []string{dataDir, os.Getenv("SystemRoot")} {
		if bad != "" && (within(bad, dir) || within(dir, bad)) {
			return "", ErrBadFolder
		}
	}
	return dir, nil
}

// within reports whether p is dir or inside it.
func within(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Open opens a workspace. The tree is empty until Scan.
func Open(dir, dataDir string) (*Space, error) {
	dir, err := Check(dir, dataDir)
	if err != nil {
		return nil, err
	}
	g, err := fsguard.Open(dir, fsguard.Options{Extensions: slices.Clone(open.DocExtensions), MaxRead: open.MaxLocked})
	if err != nil {
		return nil, errors.New("this folder can't be opened")
	}
	r, err := open.OpenRoot(dir)
	if err != nil {
		_ = g.Close()
		return nil, errors.New("this folder can't be opened")
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	return &Space{Root: r, Index: search.New(), dir: dir, guard: g, key: key, stop: make(chan struct{}), items: map[string]item{}, shown: map[string]string{}}, nil
}

// Close stops watching and releases the folder.
func (s *Space) Close() {
	if s == nil {
		return
	}
	s.once.Do(func() {
		close(s.stop)
		s.scan.Lock() // a running Scan ends first
		defer s.scan.Unlock()
		_ = s.guard.Close()
		s.Root.Close()
	})
}

// Dir is the workspace's full path.
func (s *Space) Dir() string { return s.dir }

// Watch calls changed when a file or folder in the workspace changed.
func (s *Space) Watch(changed func()) { Watch(s.dir, s.stop, changed) }

func (s *Space) id(rel string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(rel))
	return hex.EncodeToString(m.Sum(nil)[:12])
}

// Scan lists the workspace again and brings the search index up to date.
// If the tree changed it calls changed right after listing, because reading
// a large workspace for search can take longer.
func (s *Space) Scan(changed func()) error {
	s.scan.Lock()
	defer s.scan.Unlock()
	select {
	case <-s.stop:
		return nil
	default:
	}
	es, err := s.guard.Walk(".", MaxItems)
	if err != nil {
		return err
	}
	items := make(map[string]item, len(es))
	order := make([]string, 0, len(es))
	for _, e := range es {
		n := Node{ID: s.id(e.Path), Name: path.Base(e.Path), Dir: e.IsDir}
		if p := path.Dir(e.Path); p != "." {
			n.Parent = s.id(p)
		}
		if !e.IsDir {
			n.Size, n.Modified = e.Size, e.Info.ModTime().UTC()
			n.Locked = strings.HasSuffix(strings.ToLower(n.Name), ".md.enc")
		}
		items[n.ID] = item{n, e.Path, !e.IsDir && cloudOnly(e.Info)}
		order = append(order, n.ID)
	}
	s.mu.Lock()
	old := s.items
	differs := len(old) != len(items) || s.truncated != (len(es) >= MaxItems)
	s.items, s.order, s.truncated = items, order, len(es) >= MaxItems
	s.mu.Unlock()
	for id := range old {
		if _, ok := items[id]; !ok {
			s.Index.Delete(id)
			differs = true
		}
	}
	var read []item
	for _, id := range order {
		it := items[id]
		if o, ok := old[id]; ok && o.Size == it.Size && o.Modified.Equal(it.Modified) && o.cloud == it.cloud {
			continue
		}
		differs = true
		if !it.Dir {
			read = append(read, it)
		}
	}
	if differs && changed != nil {
		changed()
	}
	for _, it := range read {
		select {
		case <-s.stop:
			return nil
		default:
		}
		if it.Locked {
			s.mu.Lock()
			s.Index.Set(it.ID, it.Name, s.shown[it.rel])
			s.mu.Unlock()
			continue
		}
		s.Index.Set(it.ID, it.Name, s.text(it))
	}
	return nil
}

// Reveal lets search find the text of a locked file while it is open. abs is
// its full path. The text stays in memory.
func (s *Space) Reveal(abs, text string) { s.show(abs, text, true) }

// Conceal makes search forget it.
func (s *Space) Conceal(abs string) { s.show(abs, "", false) }

func (s *Space) show(abs, text string, on bool) {
	rel, ok := s.Root.Rel(abs)
	if !ok {
		return
	}
	s.mu.Lock() // also around Index.Set, so a running Scan can't put old text back
	defer s.mu.Unlock()
	_, was := s.shown[rel]
	delete(s.shown, rel)
	if on {
		s.shown[rel] = text
	}
	if it, known := s.items[s.id(rel)]; known && it.Locked && (on || was) {
		s.Index.Set(it.ID, it.Name, text)
	}
}

// text is what search looks through in a plain file: "" if it can't be read.
func (s *Space) text(it item) string {
	if it.Size > open.MaxDoc || it.cloud {
		return ""
	}
	b, _, err := s.guard.ReadFile(it.rel)
	if err != nil {
		return ""
	}
	t, _, err := editor.Decode(b)
	if err != nil {
		return ""
	}
	return t
}

// Tree returns the last Scan. truncated means there is more than MaxItems.
func (s *Space) Tree() (nodes []Node, truncated bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	nodes = make([]Node, 0, len(s.order))
	for _, id := range s.order {
		nodes = append(nodes, s.items[id].Node)
	}
	return nodes, s.truncated
}

func (s *Space) item(id string) (item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	if !ok {
		return item{}, ErrNoItem
	}
	return it, nil
}

// folder returns the slash path of a folder ID ("" is the top).
func (s *Space) folder(id string) (string, error) {
	if id == "" {
		return "", nil
	}
	it, err := s.item(id)
	if err != nil {
		return "", err
	}
	if !it.Dir {
		return "", ErrNoItem
	}
	return it.rel, nil
}

func (s *Space) abs(rel string) string { return filepath.Join(s.dir, filepath.FromSlash(rel)) }

// Path returns the full path of an item, for opening it on the Go side.
func (s *Space) Path(id string) (string, bool, error) {
	it, err := s.item(id)
	if err != nil {
		return "", false, err
	}
	return s.abs(it.rel), it.Dir, nil
}

// Find returns the ID of a full path, or "".
func (s *Space) Find(abs string) string {
	rel, ok := s.Root.Rel(abs)
	if !ok {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if it, ok := s.items[s.id(rel)]; ok {
		return it.ID
	}
	return ""
}

// one checks a single new name: no folders in it, and valid on Windows.
func (s *Space) one(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", ErrName
	}
	c, err := s.guard.Clean(name)
	if err != nil {
		return "", ErrName
	}
	return c, nil
}

// fileName is one for a file: a name without a Markdown ending gets ".md".
func (s *Space) fileName(name string) (string, error) {
	c, err := s.one(name)
	if err != nil {
		return "", err
	}
	switch k, err := open.Kind(c); {
	case err != nil:
		return s.one(c + ".md")
	case k == ".md.enc":
		return "", errors.New("a new file can't end in .md.enc: that is for locked files")
	}
	return c, nil
}

func friendly(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, fsguard.ErrExists), errors.Is(err, fs.ErrExist):
		return ErrExists
	case errors.Is(err, fsguard.ErrBadName), errors.Is(err, fsguard.ErrBadType):
		return ErrName
	case errors.Is(err, fs.ErrNotExist):
		return ErrNoItem
	case inUse(err):
		return ErrInUse
	case errors.Is(err, fs.ErrPermission):
		return errors.New("Windows didn't allow this")
	}
	return err
}

// create writes a file that must not exist yet and returns its full path.
func (s *Space) create(rel string, data []byte) (string, error) {
	if _, err := s.guard.Stat(rel); err == nil {
		return "", ErrExists
	}
	if err := s.guard.WriteFileAtomic(rel, data, 0o644, nil); err != nil {
		return "", friendly(err)
	}
	return s.abs(rel), nil
}

// NewFile makes a file in a folder and returns its full path.
func (s *Space) NewFile(folder, name string, data []byte) (string, error) {
	f, err := s.folder(folder)
	if err != nil {
		return "", err
	}
	n, err := s.fileName(name)
	if err != nil {
		return "", err
	}
	return s.create(path.Join(f, n), data)
}

// NewFolder makes a folder.
func (s *Space) NewFolder(parent, name string) error {
	p, err := s.folder(parent)
	if err != nil {
		return err
	}
	n, err := s.one(name)
	if err != nil {
		return err
	}
	rel := path.Join(p, n)
	if _, err := s.guard.Stat(rel); err == nil {
		return ErrExists
	}
	return friendly(s.guard.MkdirAll(rel))
}

// Import copies data to the top of the workspace under a free name, and
// returns the full path.
func (s *Space) Import(name string, data []byte) (string, error) {
	n, err := s.one(name)
	if err != nil {
		return "", err
	}
	k, err := open.Kind(n)
	if err != nil {
		return "", ErrName
	}
	stem := n[:len(n)-len(k)]
	for i := 1; i <= 999; i++ {
		c := n
		if i > 1 {
			c = fmt.Sprintf("%s (%d)%s", stem, i, n[len(n)-len(k):])
		}
		p, err := s.create(c, data)
		if !errors.Is(err, ErrExists) {
			return p, err
		}
	}
	return "", ErrExists
}

// Restore puts a deleted file back where it was, or beside it when the place
// is taken. A file from another workspace goes to the top.
func (s *Space) Restore(was, name string, data []byte) (string, error) {
	rel, ok := s.Root.Rel(was)
	if ok {
		if c, err := s.guard.Clean(rel); err == nil {
			if d := path.Dir(c); d != "." {
				if err := s.guard.MkdirAll(d); err != nil {
					return s.Import(name, data)
				}
			}
			if p, err := s.create(c, data); err == nil {
				return p, nil
			}
		}
	}
	return s.Import(name, data)
}

// Moved is a finished rename or move.
type Moved struct {
	From, To string // full paths
	Dir      bool
}

// Map returns the new path of p after the move, or "" if it didn't move.
func (m Moved) Map(p string) string {
	rel, err := filepath.Rel(m.From, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || (rel != "." && !m.Dir) {
		return ""
	}
	return filepath.Join(m.To, rel)
}

// Rename gives an item a new name in the same folder.
func (s *Space) Rename(id, name string) (Moved, error) {
	it, err := s.item(id)
	if err != nil {
		return Moved{}, err
	}
	n, err := s.one(name)
	if err != nil {
		return Moved{}, err
	}
	if !it.Dir {
		had, _ := open.Kind(it.Name)
		k, err := open.Kind(n)
		switch {
		case err != nil: // "notes" keeps the ending it had
			n += had
		case it.Locked && k != ".md.enc": // a locked file stays a locked file
			n = n[:len(n)-len(k)] + had
		case !it.Locked && k == ".md.enc":
			return Moved{}, errors.New("only a locked file can end in .md.enc")
		}
		if n, err = s.one(n); err != nil {
			return Moved{}, err
		}
	}
	return s.move(it, path.Join(path.Dir(it.rel), n))
}

// Move puts an item in another folder.
func (s *Space) Move(id, folder string) (Moved, error) {
	it, err := s.item(id)
	if err != nil {
		return Moved{}, err
	}
	f, err := s.folder(folder)
	if err != nil {
		return Moved{}, err
	}
	if it.Dir && (f == it.rel || strings.HasPrefix(f+"/", it.rel+"/")) {
		return Moved{}, ErrInside
	}
	return s.move(it, path.Join(f, it.Name))
}

func (s *Space) move(it item, to string) (Moved, error) {
	m := Moved{From: s.abs(it.rel), To: s.abs(to), Dir: it.Dir}
	if to == it.rel {
		return m, nil
	}
	return m, friendly(s.guard.Rename(it.rel, to))
}

// Delete removes a file after keep has stored its content, or an empty
// folder. If keep fails, or the file changed meanwhile, nothing is removed.
func (s *Space) Delete(id string, keep func(path, name string, data []byte) error) (string, error) {
	it, err := s.item(id)
	if err != nil {
		return "", err
	}
	if it.Dir {
		return s.abs(it.rel), s.deleteFolder(it.rel)
	}
	data, _, err := s.guard.ReadFile(it.rel)
	if err != nil {
		return "", friendly(err)
	}
	if err := keep(s.abs(it.rel), it.Name, data); err != nil {
		return "", err
	}
	now, _, err := s.guard.ReadFile(it.rel)
	if err != nil {
		return "", friendly(err)
	}
	if fsguard.Sum(now) != fsguard.Sum(data) {
		return "", errors.New("this file changed a moment ago, so it wasn't deleted")
	}
	return s.abs(it.rel), friendly(s.guard.Remove(it.rel))
}

func (s *Space) deleteFolder(rel string) error {
	d, err := os.OpenRoot(s.dir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
	es, err := fs.ReadDir(d.FS(), rel)
	if err != nil {
		return friendly(err)
	}
	if len(es) > 0 {
		return ErrNotEmpty
	}
	return friendly(s.guard.Remove(rel))
}

// Make creates the suggested folder.
func Make(dir string) error { return os.MkdirAll(dir, 0o750) }
