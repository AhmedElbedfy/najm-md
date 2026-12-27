// Package fsguard keeps every file operation inside one folder (a workspace
// or a Majarra space). It combines Go's os.Root, which blocks "..", absolute
// paths and symlinks that point outside the folder, with a strict name
// policy that also stops Windows tricks such as alternate data streams,
// device names and trailing dots.
package fsguard

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
)

// Limits on names.
const (
	MaxPathLen      = 1024
	MaxComponentLen = 200
	// DefaultMaxRead is the largest file ReadFile returns unless Options set another.
	DefaultMaxRead = 64 << 20
)

// Errors returned by this package.
var (
	ErrBadName   = errors.New("fsguard: file name not allowed")
	ErrBadType   = errors.New("fsguard: file type not allowed")
	ErrNotFile   = errors.New("fsguard: not a regular file")
	ErrTooLarge  = errors.New("fsguard: file is too large")
	ErrChanged   = errors.New("fsguard: file changed on disk since it was read")
	ErrOutside   = errors.New("fsguard: path leaves the folder")
	ErrExists    = errors.New("fsguard: a file or folder with this name already exists")
	errEmptyName = fmt.Errorf("%w: empty", ErrBadName)
)

// Options set the rules for a Guard.
type Options struct {
	// Extensions allowed for files (lower case, with dot). Empty means any.
	// Example: []string{".md", ".markdown", ".md.enc"}
	Extensions []string
	// MaxRead is the largest file ReadFile returns. 0 means DefaultMaxRead.
	MaxRead int64
	// AllowHidden allows names that start with a dot.
	AllowHidden bool
}

// Guard gives access to one folder only.
type Guard struct {
	root *os.Root
	opt  Options
}

// Open opens dir as the only folder this guard can reach.
func Open(dir string, opt Options) (*Guard, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	for i, e := range opt.Extensions {
		opt.Extensions[i] = strings.ToLower(e)
	}
	return &Guard{root: r, opt: opt}, nil
}

// Close releases the folder handle.
func (g *Guard) Close() error { return g.root.Close() }

// Name returns the folder the guard was opened on.
func (g *Guard) Name() string { return g.root.Name() }

var reserved = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true, "conin$": true, "conout$": true, "clock$": true,
}

// Clean checks a relative, slash-separated name against the policy and
// returns it in a normal form. Backslashes are treated as separators so a
// name means the same on Windows and Linux.
func (g *Guard) Clean(name string) (string, error) {
	return cleanName(name, g.opt.AllowHidden)
}

func cleanName(name string, allowHidden bool) (string, error) {
	if name == "" {
		return "", errEmptyName
	}
	if len(name) > MaxPathLen || !utf8.ValidString(name) {
		return "", fmt.Errorf("%w: too long or not UTF-8", ErrBadName)
	}
	n := strings.ReplaceAll(name, `\`, "/")
	if strings.HasPrefix(n, "/") || (len(n) >= 2 && n[1] == ':') {
		return "", fmt.Errorf("%w: absolute path or drive", ErrBadName)
	}
	var parts []string
	for _, c := range strings.Split(n, "/") {
		if c == "" || c == "." {
			continue
		}
		if c == ".." {
			return "", fmt.Errorf("%w: parent folder", ErrBadName)
		}
		if err := checkComponent(c, allowHidden); err != nil {
			return "", err
		}
		parts = append(parts, c)
	}
	if len(parts) == 0 {
		return "", errEmptyName
	}
	return strings.Join(parts, "/"), nil
}

func checkComponent(c string, allowHidden bool) error {
	if len(c) > MaxComponentLen {
		return fmt.Errorf("%w: name part too long", ErrBadName)
	}
	for _, r := range c {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"|?*`, r) || unicode.Is(unicode.Cf, r) {
			// ':' blocks NTFS alternate data streams; Cf blocks invisible and
			// direction-override characters that disguise names.
			return fmt.Errorf("%w: character %q", ErrBadName, r)
		}
	}
	if strings.HasSuffix(c, ".") || strings.HasSuffix(c, " ") || strings.HasPrefix(c, " ") {
		return fmt.Errorf("%w: leading or trailing space or dot", ErrBadName)
	}
	if !allowHidden && strings.HasPrefix(c, ".") {
		return fmt.Errorf("%w: hidden name", ErrBadName)
	}
	base := strings.ToLower(c)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	base = strings.TrimRight(base, " ")
	if reserved[base] || isComLpt(base) {
		return fmt.Errorf("%w: Windows device name", ErrBadName)
	}
	return nil
}

func isComLpt(b string) bool {
	if len(b) < 4 || (b[:3] != "com" && b[:3] != "lpt") {
		return false
	}
	rest := b[3:]
	return rest == "0" || (len(rest) == 1 && rest[0] >= '1' && rest[0] <= '9') || rest == "¹" || rest == "²" || rest == "³"
}

func (g *Guard) checkExt(name string) error {
	if len(g.opt.Extensions) == 0 {
		return nil
	}
	l := strings.ToLower(name)
	for _, e := range g.opt.Extensions {
		if strings.HasSuffix(l, e) {
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrBadType, path.Base(name))
}

func wrap(err error) error {
	if err == nil {
		return nil
	}
	var pe *fs.PathError
	if errors.As(err, &pe) && strings.Contains(pe.Err.Error(), "escapes") {
		return fmt.Errorf("%w: %v", ErrOutside, err)
	}
	return err
}

// ReadFile reads a regular file inside the folder, up to the size limit.
// It refuses directories, devices and other special files.
func (g *Guard) ReadFile(name string) ([]byte, fs.FileInfo, error) {
	n, err := g.Clean(name)
	if err != nil {
		return nil, nil, err
	}
	if err := g.checkExt(n); err != nil {
		return nil, nil, err
	}
	f, err := g.root.Open(n)
	if err != nil {
		return nil, nil, wrap(err)
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, nil, ErrNotFile
	}
	max := g.opt.MaxRead
	if max <= 0 {
		max = DefaultMaxRead
	}
	if st.Size() > max {
		return nil, nil, ErrTooLarge
	}
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(b)) > max {
		return nil, nil, ErrTooLarge
	}
	return b, st, nil
}

// WriteFileAtomic replaces name with data so that a crash never leaves a
// half-written file: it writes a temp file in the same folder, flushes it,
// then renames it over the target. If expect is not nil, the current file
// must still have that content's SHA-256, or ErrChanged is returned (use it
// to stop overwriting edits made by someone else).
func (g *Guard) WriteFileAtomic(name string, data []byte, perm fs.FileMode, expect *[32]byte) error {
	n, err := g.Clean(name)
	if err != nil {
		return err
	}
	if err := g.checkExt(n); err != nil {
		return err
	}
	if expect != nil {
		cur, _, err := g.ReadFile(n)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err == nil && Sum(cur) != *expect {
			return ErrChanged
		}
	}
	dir := path.Dir(n)
	rnd, err := mc.Random(8)
	if err != nil {
		return err
	}
	tmp := path.Join(dir, fmt.Sprintf(".%s.tmp-%x", path.Base(n), rnd))
	f, err := g.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return wrap(err)
	}
	ok := false
	defer func() {
		if !ok {
			_ = g.root.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := g.root.Rename(tmp, n); err != nil {
		return wrap(err)
	}
	ok = true
	return nil
}

// Entry is one item in a folder listing.
type Entry struct {
	Path  string // slash-separated, relative to the guard's folder
	IsDir bool
	Size  int64
	Info  fs.FileInfo
}

// Walk lists files and folders under dir ("." for all), skipping names the
// policy rejects, symlinks, and files without an allowed extension. maxItems
// stops very large trees from freezing the app (0 means 100000).
func (g *Guard) Walk(dir string, maxItems int) ([]Entry, error) {
	start := "."
	if dir != "" && dir != "." {
		d, err := g.Clean(dir)
		if err != nil {
			return nil, err
		}
		start = d
	}
	if maxItems <= 0 {
		maxItems = 100000
	}
	var out []Entry
	err := fs.WalkDir(g.root.FS(), start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable parts, keep listing the rest
		}
		if p == start {
			return nil
		}
		if _, cerr := cleanName(p, g.opt.AllowHidden); cerr != nil {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || (!d.IsDir() && !d.Type().IsRegular()) {
			return nil
		}
		if !d.IsDir() && g.checkExt(p) != nil {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		out = append(out, Entry{Path: p, IsDir: d.IsDir(), Size: info.Size(), Info: info})
		if len(out) >= maxItems {
			return fs.SkipAll
		}
		return nil
	})
	return out, err
}

// MkdirAll creates a folder (and parents) inside the guard's folder.
func (g *Guard) MkdirAll(name string) error {
	n, err := g.Clean(name)
	if err != nil {
		return err
	}
	return wrap(g.root.MkdirAll(n, 0o750))
}

// Rename moves a file or folder inside the guard's folder. It refuses to
// replace an existing target (ErrExists). Changing only the case of a name
// works on Windows too, where the old and the new name are the same file.
func (g *Guard) Rename(from, to string) error {
	f, err := g.Clean(from)
	if err != nil {
		return err
	}
	t, err := g.Clean(to)
	if err != nil {
		return err
	}
	src, err := g.root.Lstat(f)
	if err != nil {
		return wrap(err)
	}
	if !src.IsDir() {
		if err := g.checkExt(t); err != nil {
			return err
		}
	}
	if dst, err := g.root.Lstat(t); err == nil {
		// Two names for one file are fine only when they differ by case:
		// a hard link also is the same file, and must not be lost.
		if f == t || !strings.EqualFold(f, t) || !os.SameFile(src, dst) {
			return fmt.Errorf("%w: %s", ErrExists, path.Base(t))
		}
	}
	return wrap(g.root.Rename(f, t))
}

// Remove deletes one file or empty folder. Apps should move files to their
// trash instead of calling this directly.
func (g *Guard) Remove(name string) error {
	n, err := g.Clean(name)
	if err != nil {
		return err
	}
	return wrap(g.root.Remove(n))
}

// Stat returns information about a name without following a final symlink.
func (g *Guard) Stat(name string) (fs.FileInfo, error) {
	n, err := g.Clean(name)
	if err != nil {
		return nil, err
	}
	st, err := g.root.Lstat(n)
	return st, wrap(err)
}
