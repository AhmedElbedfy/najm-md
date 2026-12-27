// Package appdata is the folder Najm keeps for itself (%APPDATA%\Najm):
// state, unsaved text, version history and trash. Every read and write goes
// through one majarra-core fsguard rooted there, and every write is atomic,
// so a crash never leaves half a file.
package appdata

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/AhmedElbedfy/majarra-core/fsguard"
)

// Dir is Najm's own folder. A nil *Dir refuses everything with ErrOff, so
// Najm keeps reading files when the folder can't be used.
type Dir struct {
	guard *fsguard.Guard
	path  string
}

// ErrOff means Najm has no folder of its own to write to.
var ErrOff = errors.New("Najm's own folder is not available") //nolint:staticcheck // a product name

// Open makes (private to the user) and opens the folder.
func Open(path string) (*Dir, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, err
	}
	g, err := fsguard.Open(path, fsguard.Options{MaxRead: 80 << 20})
	if err != nil {
		return nil, err
	}
	return &Dir{guard: g, path: path}, nil
}

// Close releases the folder.
func (d *Dir) Close() {
	if d != nil {
		_ = d.guard.Close()
	}
}

// Path is the folder's full path.
func (d *Dir) Path() string {
	if d == nil {
		return ""
	}
	return d.path
}

// Write replaces one file, making its folder first.
func (d *Dir) Write(name string, data []byte) error {
	if d == nil {
		return ErrOff
	}
	if i := strings.LastIndexByte(name, '/'); i > 0 {
		if err := d.guard.MkdirAll(name[:i]); err != nil {
			return err
		}
	}
	return d.guard.WriteFileAtomic(name, data, 0o600, nil)
}

// Read returns one file.
func (d *Dir) Read(name string) ([]byte, error) {
	if d == nil {
		return nil, ErrOff
	}
	b, _, err := d.guard.ReadFile(name)
	return b, err
}

// Remove deletes one file or empty folder. A missing one is not an error.
func (d *Dir) Remove(name string) error {
	if d == nil {
		return ErrOff
	}
	err := d.guard.Remove(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Rename moves a file or folder. It never replaces anything.
func (d *Dir) Rename(from, to string) error {
	if d == nil {
		return ErrOff
	}
	return d.guard.Rename(from, to)
}

// Exists reports whether name is there.
func (d *Dir) Exists(name string) bool {
	if d == nil {
		return false
	}
	_, err := d.guard.Stat(name)
	return err == nil
}

// Item is one entry directly inside a folder.
type Item struct {
	Name     string
	IsDir    bool
	Size     int64
	Modified time.Time
}

// List returns what is directly inside a folder. A missing folder is empty.
func (d *Dir) List(name string) []Item {
	if d == nil || !d.Exists(name) {
		return nil
	}
	es, err := d.guard.Walk(name, 0)
	if err != nil {
		return nil
	}
	var out []Item
	for _, e := range es {
		rest := strings.TrimPrefix(e.Path, name+"/")
		if strings.Contains(rest, "/") {
			continue
		}
		out = append(out, Item{Name: rest, IsDir: e.IsDir, Size: e.Size, Modified: e.Info.ModTime()})
	}
	return out
}

// WriteJSON and ReadJSON store small records.
func (d *Dir) WriteJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return d.Write(name, b)
}

// ReadJSON reads a record written by WriteJSON.
func (d *Dir) ReadJSON(name string, v any) error {
	b, err := d.Read(name)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Key names a document inside Najm's folder without showing its path in a
// file name. The same file always gets the same key: on Windows, where
// names ignore case, so does this.
func Key(path string) string {
	p := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	s := sha256.Sum256([]byte(p))
	return hex.EncodeToString(s[:16])
}
