// Package open loads one Markdown file for Najm's read view.
//
// Every read goes through a majarra-core fsguard Guard rooted at the file's
// own folder. That one rule covers the document, its images and links to
// other documents: nothing outside that folder (or its subfolders) is read,
// including through "..", symlinks or junctions.
package open

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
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
var DocExtensions = []string{".md.enc", ".markdown", ".md"}

// ImageExtensions are the only local images the read view loads. SVG is left
// out on purpose: it can carry scripts.
var ImageExtensions = []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}

var (
	ErrNotMarkdown = errors.New("only .md, .markdown and .md.enc files open in Najm")
	ErrBadPath     = errors.New("this path can't be opened")
	ErrNotFound    = errors.New("file not found")
	ErrTooLarge    = errors.New("file is too large to open")
	ErrBadImage    = errors.New("image not allowed")
	ErrBadLink     = errors.New("link not allowed")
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
	Locked       bool      `json:"locked"`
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

// File is an opened document plus the guard for its folder, used later for
// its images and links. Close it when the tab closes.
type File struct {
	Doc   *Document
	guard *fsguard.Guard // documents in the folder
	imgs  *fsguard.Guard // images in the folder
}

// Close releases the folder handles.
func (f *File) Close() {
	if f.guard != nil {
		f.guard.Close()
	}
	if f.imgs != nil {
		f.imgs.Close()
	}
}

// Load opens and renders the file at p. p must already have passed CheckPath.
func Load(p string) (*File, error) {
	abs, err := CheckPath(p)
	if err != nil {
		return nil, err
	}
	dir, base := filepath.Split(abs)
	g, err := fsguard.Open(dir, fsguard.Options{Extensions: DocExtensions, MaxRead: MaxLocked, AllowHidden: true})
	if err != nil {
		return nil, ErrNotFound
	}
	f := &File{guard: g}
	doc, err := f.read(abs, base)
	if err != nil {
		g.Close()
		return nil, err
	}
	f.Doc = doc
	return f, nil
}

func (f *File) read(abs, base string) (*Document, error) {
	kind, err := Kind(base)
	if err != nil {
		return nil, err
	}
	data, info, err := f.guard.ReadFile(base)
	if err != nil {
		return nil, mapErr(err)
	}
	doc := &Document{
		Path: abs, Dir: filepath.Dir(abs), Name: base,
		Size: info.Size(), Modified: info.ModTime().UTC(),
		Headings: make([]Heading, 0),
	}
	if kind == ".md.enc" {
		if _, err := format.ParseHeader(data); err != nil {
			return nil, fmt.Errorf("this .md.enc file is not a Najm or Majarra locked file")
		}
		doc.Locked = true
		doc.Title = strings.TrimSuffix(base, base[len(base)-len(kind):])
		return doc, nil
	}
	if len(data) > MaxDoc {
		return nil, ErrTooLarge
	}
	start := time.Now()
	res, err := render.Render(data, nil)
	if err != nil {
		if errors.Is(err, render.ErrTooLarge) {
			return nil, ErrTooLarge
		}
		return nil, fmt.Errorf("could not render this file")
	}
	doc.RenderMS = float64(time.Since(start).Microseconds()) / 1000
	doc.HTML = res.HTML
	for _, h := range res.Headings {
		doc.Headings = append(doc.Headings, Heading{Level: h.Level, Text: h.Text, ID: h.ID})
	}
	doc.RemoteImages = len(res.RemoteImages)
	doc.Title = res.FrontMatter.Title
	if doc.Title == "" {
		for _, h := range res.Headings {
			if h.Level == 1 {
				doc.Title = h.Text
				break
			}
		}
	}
	if doc.Title == "" {
		doc.Title = strings.TrimSuffix(base, base[len(base)-len(kind):])
	}
	return doc, nil
}

// Reload reads the same file again (after it changed on disk).
func (f *File) Reload() error {
	doc, err := f.read(f.Doc.Path, f.Doc.Name)
	if err != nil {
		return err
	}
	f.Doc = doc
	return nil
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, fsguard.ErrTooLarge):
		return ErrTooLarge
	case errors.Is(err, fsguard.ErrBadName), errors.Is(err, fsguard.ErrOutside):
		return ErrBadPath
	case errors.Is(err, fsguard.ErrBadType):
		return ErrNotMarkdown
	default:
		return ErrNotFound
	}
}

// relTarget turns a relative URL from the document (an image src or a link
// href) into a slash path inside the document's folder. It refuses anything
// with a scheme, an absolute path or a host.
func relTarget(ref string) (string, error) {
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
	clean := path.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", ErrBadLink
	}
	return clean, nil
}

// Image returns a local image referenced by the document as a data: URL.
// Only PNG, JPEG, GIF and WebP from the document's folder or its subfolders
// load, and the bytes must really be that type.
func (f *File) Image(src string) (string, error) {
	rel, err := relTarget(src)
	if err != nil {
		return "", ErrBadImage
	}
	if f.imgs == nil {
		g, err := fsguard.Open(f.Doc.Dir, fsguard.Options{Extensions: ImageExtensions, MaxRead: MaxImage})
		if err != nil {
			return "", ErrBadImage
		}
		f.imgs = g
	}
	data, _, err := f.imgs.ReadFile(rel)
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
	href = strings.TrimSpace(href)
	if strings.HasPrefix(href, "#") {
		return Link{Kind: "anchor", Target: strings.TrimPrefix(href, "#")}
	}
	if u, err := ExternalURL(href); err == nil {
		return Link{Kind: "external", Target: u}
	}
	rel, err := relTarget(href)
	if err != nil {
		return Link{Kind: "blocked", Reason: "Najm opens web links (http, https, mailto) and Markdown files in this folder only."}
	}
	if _, err := Kind(path.Base(rel)); err != nil {
		return Link{Kind: "blocked", Reason: "Only Markdown files open in Najm."}
	}
	clean, err := f.guard.Clean(rel)
	if err != nil {
		return Link{Kind: "blocked", Reason: "That file name isn't allowed."}
	}
	if _, err := f.guard.Stat(clean); err != nil {
		return Link{Kind: "blocked", Reason: "That file isn't in this folder."}
	}
	return Link{Kind: "doc", Target: filepath.Join(f.Doc.Dir, filepath.FromSlash(clean))}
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
