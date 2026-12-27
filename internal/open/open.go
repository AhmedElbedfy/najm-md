// Package open loads one Markdown file, and writes it back when it is saved.
//
// Every read and write goes through a majarra-core fsguard Guard. It is
// rooted at the file's own folder, or at the workspace for a file inside it.
// That one rule covers the document, its images and links to other
// documents: nothing outside that root is touched, including through "..",
// symlinks or junctions.
package open

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AhmedElbedfy/majarra-core/format"
	"github.com/AhmedElbedfy/majarra-core/fsguard"
	"github.com/AhmedElbedfy/majarra-core/render"
)

// Limits. Markdown above MaxDoc is refused before rendering.
const (
	MaxDoc    = render.DefaultMaxSize // 8 MiB
	MaxLocked = 64 << 20              // largest .md.enc we will look at
	MaxImage  = 10 << 20              // one local image
)

// DocExtensions are the only files Najm opens. Order matters: ".md.enc"
// is checked before ".md".
var DocExtensions = []string{LockedExt, ".markdown", ".md"}

// LockedExt is the ending of a file locked with a password.
const LockedExt = ".md.enc"

// ImageExtensions are the only local images the read view loads. SVG is left
// out on purpose: it can carry scripts.
var ImageExtensions = []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}

var (
	ErrNotMarkdown = errors.New("only .md, .markdown and .md.enc files open in Najm")
	ErrBadPath     = errors.New("this path can't be opened")
	ErrNotFound    = errors.New("file not found")
	ErrNoAccess    = errors.New("this file can't be read right now; another program may have it open, or you may not have permission")
	ErrTooLarge    = errors.New("file is too large to open")
	ErrBadImage    = errors.New("image not allowed")
	ErrBadLink     = errors.New("link not allowed")
	ErrIsLink      = errors.New("this name is a symbolic link; open the file it points to and edit that")
	ErrReadOnly    = errors.New("this file is read-only")
	ErrExists      = errors.New("there is already a file with this name")

	// For locked files (.md.enc).
	ErrLocked        = errors.New("this file is locked; unlock it first")
	ErrWrongPassword = errors.New("this password doesn't open the file")
	ErrDamaged       = errors.New("the password is right, but the file is damaged or was changed by something other than Najm")
	ErrNotLocked     = errors.New("this .md.enc file is not a Najm or Majarra locked file, or it is damaged")
	ErrServerKey     = errors.New("this file is locked with the key of a Majarra server, not with a password; open it there")
	ErrNewer         = errors.New("this file was locked by a newer version of Najm or Majarra; update Najm to open it")
)

// Heading is one contents-panel entry, with the field names the page reads.
type Heading struct {
	Level int    `json:"level"`
	Text  string `json:"text"`
	ID    string `json:"id"`
}

// Document is what the read view shows. It carries no file content other
// than the rendered, sanitized HTML.
type Document struct {
	Path         string    `json:"path"`
	Dir          string    `json:"dir"`
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	Modified     time.Time `json:"modified"`
	Locked       bool      `json:"locked"`    // a .md.enc file whose text Najm can't read now
	Encrypted    bool      `json:"encrypted"` // a .md.enc file, locked or not
	Damaged      bool      `json:"damaged"`   // a .md.enc file that isn't whole
	InWorkspace  bool      `json:"inWorkspace"`
	HTML         string    `json:"html"`
	Headings     []Heading `json:"headings"`
	Title        string    `json:"title"`
	RemoteImages int       `json:"remoteImages"`
	RenderMS     float64   `json:"renderMs"`
}

// Kind returns the matching extension for name (".md", ".markdown" or
// ".md.enc"), or ErrNotMarkdown.
func Kind(name string) (string, error) {
	low := strings.ToLower(name)
	for _, ext := range DocExtensions {
		if strings.HasSuffix(low, ext) && len(low) > len(ext) {
			return ext, nil
		}
	}
	return "", ErrNotMarkdown
}

// CheckPath validates a path handed to Najm by Windows (double-click, Open
// with), a second launch, a drop or the Open dialog, and returns it cleaned
// and absolute. It refuses Windows device and long-path namespaces
// (\\?\ and \\.\), alternate data streams and non-Markdown files. Plain
// network shares (\\server\share\x.md) are allowed: they are a normal place
// for README files.
func CheckPath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" || strings.ContainsRune(p, 0) || len(p) > 4096 {
		return "", ErrBadPath
	}
	norm := strings.ReplaceAll(p, "/", `\`)
	if strings.HasPrefix(norm, `\\?\`) || strings.HasPrefix(norm, `\\.\`) || strings.HasPrefix(norm, `\??\`) {
		return "", ErrBadPath
	}
	// A colon is only allowed as the drive separator ("C:"). Anything else
	// is an alternate data stream ("a.md:hidden").
	rest := norm
	if len(rest) >= 2 && rest[1] == ':' && isLetter(rest[0]) {
		rest = rest[2:]
	}
	if strings.Contains(rest, ":") {
		return "", ErrBadPath
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", ErrBadPath
	}
	if _, err := Kind(filepath.Base(abs)); err != nil {
		return "", err
	}
	return abs, nil
}

func isLetter(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') }

// Root is a folder that documents and their images may be read from.
type Root struct {
	Dir  string
	docs *fsguard.Guard
	imgs *fsguard.Guard
}

// OpenRoot opens dir as a root.
func OpenRoot(dir string) (*Root, error) {
	docs, err := fsguard.Open(dir, fsguard.Options{Extensions: slices.Clone(DocExtensions), MaxRead: MaxLocked, AllowHidden: true})
	if err != nil {
		return nil, err
	}
	imgs, err := fsguard.Open(dir, fsguard.Options{Extensions: slices.Clone(ImageExtensions), MaxRead: MaxImage})
	if err != nil {
		_ = docs.Close()
		return nil, err
	}
	return &Root{Dir: dir, docs: docs, imgs: imgs}, nil
}

// Close releases the folder handles.
func (r *Root) Close() {
	if r != nil {
		_ = r.docs.Close()
		_ = r.imgs.Close()
	}
}

// Rel returns abs as a slash path inside the root, or false if it is outside.
func (r *Root) Rel(abs string) (string, bool) {
	if r == nil {
		return "", false
	}
	rel, err := filepath.Rel(r.Dir, abs)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	return rel, true
}

// File is an opened document, the root it may read from and the SHA-256 of
// the bytes it shows. Close it when the tab closes.
type File struct {
	mu   sync.Mutex
	doc  *Document
	sum  [32]byte
	root *Root
	own  bool            // root is this file's own folder, not the workspace
	rel  string          // slash path inside root
	keys *format.Keyring // holds the password while a locked file is open
}

// Close releases the file's own folder. The workspace is not this file's to close.
func (f *File) Close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys.Close()
	f.keys = nil
	if f.own {
		f.root.Close()
	}
}

// Load opens and renders the file at p, on its own.
func Load(p string) (*File, error) { return LoadIn(p, nil) }

// LoadIn is Load for a file that may be inside the workspace ws.
func LoadIn(p string, ws *Root) (*File, error) {
	abs, err := CheckPath(p)
	if err != nil {
		return nil, err
	}
	f := &File{}
	if err := f.place(abs, ws); err != nil {
		return nil, err
	}
	if err := f.read(abs); err != nil {
		if f.own {
			f.root.Close()
		}
		return nil, err
	}
	return f, nil
}

// place picks the root for abs.
func (f *File) place(abs string, ws *Root) error {
	if rel, ok := ws.Rel(abs); ok {
		f.root, f.own, f.rel = ws, false, rel
		return nil
	}
	dir, base := filepath.Split(abs)
	r, err := OpenRoot(dir)
	if err != nil {
		return ErrNotFound
	}
	f.root, f.own, f.rel = r, true, base
	return nil
}

// Retarget points an open file at a new path (it was renamed) or a new
// workspace. What it shows stays the same.
func (f *File) Retarget(abs string, ws *Root) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	old, own := f.root, f.own
	if err := f.place(abs, ws); err != nil {
		return err
	}
	if own {
		old.Close()
	}
	d := *f.doc
	d.Path, d.Dir, d.Name, d.InWorkspace = abs, filepath.Dir(abs), filepath.Base(abs), !f.own
	f.doc = &d
	return nil
}

// Doc is what the read view shows now.
func (f *File) Doc() Document {
	f.mu.Lock()
	defer f.mu.Unlock()
	return *f.doc
}

// Sum is the SHA-256 of the file as it was last read or saved.
func (f *File) Sum() [32]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sum
}

// read loads the file and renders it. The caller holds f.mu or owns f alone.
func (f *File) read(abs string) error {
	data, info, err := f.root.docs.ReadFile(f.rel)
	if err != nil {
		return mapErr(err)
	}
	return f.show(abs, data, info)
}

func (f *File) show(abs string, data []byte, info fs.FileInfo) error {
	base := filepath.Base(abs)
	kind, err := Kind(base)
	if err != nil {
		return err
	}
	stem := strings.TrimSuffix(base, base[len(base)-len(kind):])
	doc := &Document{
		Path: abs, Dir: filepath.Dir(abs), Name: base, InWorkspace: !f.own,
		Size: info.Size(), Modified: info.ModTime().UTC(),
		Headings: make([]Heading, 0),
	}
	text := data
	if kind == LockedExt {
		doc.Encrypted = true
		if f.keys == nil {
			_, err := format.ParseHeader(data)
			doc.Locked, doc.Title = true, stem
			doc.Damaged = err != nil && !errors.Is(err, format.ErrUnsupportedVersion)
			f.doc, f.sum = doc, fsguard.Sum(data)
			return nil
		}
		if text, err = decrypt(f.keys, data); err != nil {
			return err
		}
	}
	start := time.Now()
	r, err := Render(text)
	if err != nil {
		return err
	}
	doc.RenderMS = float64(time.Since(start).Microseconds()) / 1000
	doc.HTML, doc.Headings, doc.RemoteImages, doc.Title = r.HTML, r.Headings, r.RemoteImages, r.Title
	if doc.Title == "" {
		doc.Title = stem
	}
	f.doc, f.sum = doc, fsguard.Sum(data)
	return nil
}

// Rendered is Markdown turned into sanitized HTML.
type Rendered struct {
	HTML         string    `json:"html"`
	Headings     []Heading `json:"headings"`
	RemoteImages int       `json:"remoteImages"`
	Title        string    `json:"title"` // front matter title or first heading; may be empty
}

// Render renders Markdown for the read view or the editor's preview.
func Render(data []byte) (Rendered, error) {
	if len(data) > MaxDoc {
		return Rendered{}, ErrTooLarge
	}
	res, err := render.Render(data, nil)
	if err != nil {
		if errors.Is(err, render.ErrTooLarge) {
			return Rendered{}, ErrTooLarge
		}
		return Rendered{}, fmt.Errorf("could not render this file")
	}
	r := Rendered{HTML: res.HTML, Headings: make([]Heading, 0, len(res.Headings)), RemoteImages: len(res.RemoteImages), Title: res.FrontMatter.Title}
	for _, h := range res.Headings {
		r.Headings = append(r.Headings, Heading{Level: h.Level, Text: h.Text, ID: h.ID})
		if r.Title == "" && h.Level == 1 {
			r.Title = h.Text
		}
	}
	return r, nil
}

// Reload reads the same file again.
func (f *File) Reload() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read(f.doc.Path)
}

// Source reads the file again and returns its text, for the editor.
func (f *File) Source() ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, info, err := f.root.docs.ReadFile(f.rel)
	if err != nil {
		return nil, mapErr(err)
	}
	if fsguard.Sum(data) != f.sum {
		if err := f.show(f.doc.Path, data, info); err != nil {
			return nil, err
		}
	}
	return f.plain(data)
}

// OnDisk returns the bytes on disk now, without changing what is shown.
// It returns fs.ErrNotExist if the file is gone.
func (f *File) OnDisk() ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, _, err := f.root.docs.ReadFile(f.rel)
	return data, err
}

// Changed reports whether the file on disk is no longer what Najm shows.
func (f *File) Changed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	st, err := f.root.docs.Stat(f.rel)
	if err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	if st.Size() == f.doc.Size && st.ModTime().UTC().Equal(f.doc.Modified) {
		return false
	}
	data, _, err := f.root.docs.ReadFile(f.rel)
	if err != nil || fsguard.Sum(data) != f.sum {
		return true
	}
	d := *f.doc // only the time changed
	d.Size, d.Modified = st.Size(), st.ModTime().UTC()
	f.doc = &d
	return false
}

// CanWrite says why this file can't be saved in place, or nil.
func (f *File) CanWrite() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	st, err := f.root.docs.Stat(f.rel)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return mapErr(err)
	case st.Mode()&fs.ModeSymlink != 0:
		return ErrIsLink
	case !st.Mode().IsRegular():
		return ErrBadPath
	case st.Mode().Perm()&0o200 == 0:
		return ErrReadOnly
	}
	return nil
}

// Write replaces the file in one step and shows the new content. data is what
// goes on disk (for a locked file, what Seal returned). The file on disk must
// still have the SHA-256 expect, or fsguard.ErrChanged comes back and nothing
// is written.
func (f *File) Write(data []byte, expect [32]byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(data) > MaxDoc+1024 { // encryption adds less than 200 bytes
		return ErrTooLarge
	}
	if err := f.spot(f.rel).Replace(data, expect); err != nil {
		return err
	}
	got, info, err := f.root.docs.ReadFile(f.rel)
	if err != nil {
		return mapErr(err)
	}
	return f.show(f.doc.Path, got, info)
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, fsguard.ErrTooLarge):
		return ErrTooLarge
	case errors.Is(err, fsguard.ErrBadName), errors.Is(err, fsguard.ErrOutside):
		return ErrBadPath
	case errors.Is(err, fsguard.ErrBadType):
		return ErrNotMarkdown
	case errors.Is(err, fs.ErrNotExist):
		return ErrNotFound
	default:
		return ErrNoAccess
	}
}

// target turns a relative URL from the document (an image src or a link
// href) into a slash path inside the root. "../" works as long as it stays
// inside: up to the workspace, or not at all for a file opened on its own.
// It refuses anything with a scheme, an absolute path or a host.
func (f *File) target(ref string) (string, error) {
	if ref == "" || len(ref) > 2048 || strings.ContainsAny(ref, "\\\x00") {
		return "", ErrBadLink
	}
	u, err := url.Parse(ref)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" {
		return "", ErrBadLink
	}
	p := u.Path
	if p == "" || strings.HasPrefix(p, "/") {
		return "", ErrBadLink
	}
	clean := path.Join(path.Dir(f.rel), p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errAbove
	}
	return clean, nil
}

var errAbove = errors.New("link leaves the folder")

// Image returns a local image referenced by the document as a data: URL.
// Only PNG, JPEG, GIF and WebP from inside the root load, and the bytes must
// really be that type.
func (f *File) Image(src string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rel, err := f.target(src)
	if err != nil {
		return "", ErrBadImage
	}
	data, _, err := f.root.imgs.ReadFile(rel)
	if err != nil {
		return "", ErrBadImage
	}
	ct := http.DetectContentType(data)
	switch ct {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
	default:
		return "", ErrBadImage
	}
	return "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// Link describes what clicking a link in the document should do.
type Link struct {
	Kind   string `json:"kind"`   // "anchor", "doc", "external" or "blocked"
	Target string `json:"target"` // anchor id, absolute file path or URL
	Reason string `json:"reason,omitempty"`
}

// ResolveLink decides what a link in the document points to. It never opens
// anything itself.
func (f *File) ResolveLink(href string) Link {
	f.mu.Lock()
	defer f.mu.Unlock()
	href = strings.TrimSpace(href)
	if strings.HasPrefix(href, "#") {
		return Link{Kind: "anchor", Target: strings.TrimPrefix(href, "#")}
	}
	if u, err := ExternalURL(href); err == nil {
		return Link{Kind: "external", Target: u}
	}
	rel, err := f.target(href)
	if errors.Is(err, errAbove) {
		if f.own {
			return Link{Kind: "blocked", Reason: "This link goes up, out of the file's folder. Najm follows such links only between files in your workspace."}
		}
		return Link{Kind: "blocked", Reason: "This link leads outside your workspace."}
	}
	if err != nil {
		return Link{Kind: "blocked", Reason: "Najm opens web links (http, https, mailto) and Markdown files near this one only."}
	}
	if _, err := Kind(path.Base(rel)); err != nil {
		return Link{Kind: "blocked", Reason: "Only Markdown files open in Najm."}
	}
	clean, err := f.root.docs.Clean(rel)
	if err != nil {
		return Link{Kind: "blocked", Reason: "That file name isn't allowed."}
	}
	if _, err := f.root.docs.Stat(clean); err != nil {
		return Link{Kind: "blocked", Reason: "That file isn't there."}
	}
	return Link{Kind: "doc", Target: filepath.Join(f.root.Dir, filepath.FromSlash(clean))}
}

// ExternalURL accepts only http, https and mailto links and returns them in
// canonical form. Najm hands these to the default browser after the user
// confirms; it never loads them itself.
func ExternalURL(raw string) (string, error) {
	if raw == "" || len(raw) > 2048 || strings.ContainsAny(raw, "\x00\r\n\t ") {
		return "", ErrBadLink
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", ErrBadLink
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Host == "" || u.User != nil {
			return "", ErrBadLink
		}
	case "mailto":
		if u.Opaque == "" {
			return "", ErrBadLink
		}
	default:
		return "", ErrBadLink
	}
	return u.String(), nil
}
