// Package viewer holds Najm's open tabs and is the only thing the window's
// page can call.
//
// The page never sends a file path. It gets tab IDs, and every image or link
// it asks about is resolved here against that tab's folder guard. Paths come
// only from Windows (double-click, Open with, a second launch), a drop on the
// window or Najm's own Open dialog, all on the Go side.
package viewer

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/open"
)

// Version is Najm's version, shown in the app.
const Version = "0.2.2"

// MaxTabs keeps a runaway drop (or a script) from opening thousands of tabs.
const MaxTabs = 64

// Event names sent to the page.
const (
	EventOpened = "najm:opened" // Tab
	EventFocus  = "najm:focus"  // tab ID
	EventError  = "najm:error"  // Problem
)

// Host is what the viewer needs from the desktop shell (Wails in the app,
// a fake in tests).
type Host interface {
	Emit(name string, data any)
	OpenURL(url string) error
	PickFiles() ([]string, error)
	Focus()
}

// Tab is one open document.
type Tab struct {
	ID string `json:"id"`
	open.Document
}

// Problem is a file that could not be opened.
type Problem struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// Core holds the tabs. Go code (main.go) calls OpenPaths; the page calls
// the methods on API.
type Core struct {
	mu      sync.Mutex
	host    Host
	log     *activity.Log
	files   map[string]*open.File
	order   []string
	ready   bool
	early   []Problem // problems before the page was ready
	started time.Time
	readyAt time.Duration
}

// New makes a Core. started is the process start time, for the startup
// figure shown in About.
func New(host Host, log *activity.Log, started time.Time) *Core {
	return &Core{host: host, log: log, files: map[string]*open.File{}, started: started}
}

// SetHost sets the desktop shell once it exists.
func (c *Core) SetHost(h Host) {
	c.mu.Lock()
	c.host = h
	c.mu.Unlock()
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// OpenPaths opens files from Windows, a second launch, a drop or the Open
// dialog. source is logged ("argument", "second-launch", "drop", "dialog",
// "link"). It returns the tabs it opened or focused.
func (c *Core) OpenPaths(paths []string, source string) []Tab {
	var tabs []Tab
	for _, p := range paths {
		t, err := c.openOne(p, source)
		if err != nil {
			name := filepath.Base(strings.ReplaceAll(p, `\`, "/"))
			c.log.Add("open_failed", p, source+": "+err.Error())
			c.problem(Problem{Name: name, Message: err.Error()})
			continue
		}
		tabs = append(tabs, t)
	}
	if len(tabs) > 0 && c.host != nil {
		c.host.Focus()
	}
	return tabs
}

func (c *Core) openOne(p, source string) (Tab, error) {
	abs, err := open.CheckPath(p)
	if err != nil {
		return Tab{}, err
	}
	c.mu.Lock()
	for _, id := range c.order {
		if samePath(c.files[id].Doc.Path, abs) {
			c.mu.Unlock()
			c.emit(EventFocus, id)
			return Tab{ID: id, Document: *c.files[id].Doc}, nil
		}
	}
	if len(c.order) >= MaxTabs {
		c.mu.Unlock()
		return Tab{}, errors.New("too many tabs are open; close some first")
	}
	c.mu.Unlock()

	f, err := open.Load(abs)
	if err != nil {
		return Tab{}, err
	}
	id := newID()
	c.mu.Lock()
	c.files[id] = f
	c.order = append(c.order, id)
	ready := c.ready
	c.mu.Unlock()
	c.log.Add("open", abs, source)
	t := Tab{ID: id, Document: *f.Doc}
	if ready {
		c.emit(EventOpened, t)
	}
	return t, nil
}

func (c *Core) problem(p Problem) {
	c.mu.Lock()
	if !c.ready {
		if len(c.early) < MaxTabs {
			c.early = append(c.early, p)
		}
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	c.emit(EventError, p)
}

func (c *Core) emit(name string, data any) {
	c.mu.Lock()
	h, ready := c.host, c.ready
	c.mu.Unlock()
	if h != nil && ready {
		h.Emit(name, data)
	}
}

func (c *Core) file(id string) (*open.File, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, ok := c.files[id]
	if !ok {
		return nil, errors.New("this tab is closed")
	}
	return f, nil
}

// CloseAll releases every tab (on quit).
func (c *Core) CloseAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range c.files {
		f.Close()
	}
	c.files = map[string]*open.File{}
	c.order = nil
}

// API is the set of methods the page can call. It is the only type bound to
// the window.
type API struct{ c *Core }

// NewAPI wraps a Core for binding.
func NewAPI(c *Core) *API { return &API{c: c} }

// Start is what the page gets when it loads.
type Start struct {
	Tabs     []Tab     `json:"tabs"`
	Problems []Problem `json:"problems"`
}

// Ready is called once by the page when it has loaded. It returns the tabs
// opened before then (the files Najm was started with), any files that could
// not be opened, and turns on events.
func (a *API) Ready() Start {
	c := a.c
	c.mu.Lock()
	if !c.ready {
		c.ready = true
		c.readyAt = time.Since(c.started)
	}
	st := Start{Tabs: make([]Tab, 0, len(c.order)), Problems: c.early}
	if st.Problems == nil {
		st.Problems = []Problem{}
	}
	c.early = nil
	for _, id := range c.order {
		st.Tabs = append(st.Tabs, Tab{ID: id, Document: *c.files[id].Doc})
	}
	c.mu.Unlock()
	c.log.Add("ready", "", "startup "+c.readyAt.Round(time.Millisecond).String())
	return st
}

// Close closes a tab.
func (a *API) Close(id string) {
	c := a.c
	c.mu.Lock()
	f, ok := c.files[id]
	if ok {
		delete(c.files, id)
		for i, x := range c.order {
			if x == id {
				c.order = append(c.order[:i], c.order[i+1:]...)
				break
			}
		}
	}
	c.mu.Unlock()
	if ok {
		f.Close()
		c.log.Add("close", f.Doc.Path, "")
	}
}

// Reload reads a tab's file again.
func (a *API) Reload(id string) (Tab, error) {
	f, err := a.c.file(id)
	if err != nil {
		return Tab{}, err
	}
	if err := f.Reload(); err != nil {
		a.c.log.Add("reload_failed", f.Doc.Path, err.Error())
		return Tab{}, err
	}
	return Tab{ID: id, Document: *f.Doc}, nil
}

// Image returns a local image for a tab as a data: URL.
func (a *API) Image(id, src string) (string, error) {
	f, err := a.c.file(id)
	if err != nil {
		return "", err
	}
	u, err := f.Image(src)
	if err != nil {
		a.c.log.Add("image_blocked", f.Doc.Path, trim(src, 200))
	}
	return u, err
}

// LinkResult is what the page should do with a clicked link.
type LinkResult struct {
	open.Link
	Tab *Tab `json:"tab,omitempty"`
}

// Link resolves a link clicked in a tab. Links to other Markdown files in
// the same folder open (or focus) a tab. Web links come back as "external"
// for the page to confirm; nothing is opened yet.
func (a *API) Link(id, href string) (LinkResult, error) {
	f, err := a.c.file(id)
	if err != nil {
		return LinkResult{}, err
	}
	l := f.ResolveLink(href)
	res := LinkResult{Link: l}
	switch l.Kind {
	case "doc":
		tabs := a.c.OpenPaths([]string{l.Target}, "link")
		if len(tabs) == 0 {
			res.Kind, res.Reason = "blocked", "That file could not be opened."
		} else {
			res.Tab = &tabs[0]
		}
		res.Target = ""
	case "blocked":
		a.c.log.Add("link_blocked", f.Doc.Path, trim(href, 200))
	}
	return res, nil
}

// OpenExternal opens an http, https or mailto link in the default browser.
// The page calls it only after the user confirms.
func (a *API) OpenExternal(href string) error {
	u, err := open.ExternalURL(href)
	if err != nil {
		return err
	}
	a.c.log.Add("link_external", "", trim(u, 300))
	if a.c.host == nil {
		return errors.New("no browser available")
	}
	return a.c.host.OpenURL(u)
}

// OpenDialog shows Najm's Open dialog (Markdown files only).
func (a *API) OpenDialog() ([]Tab, error) {
	if a.c.host == nil {
		return nil, errors.New("not available")
	}
	paths, err := a.c.host.PickFiles()
	if err != nil || len(paths) == 0 {
		return nil, nil
	}
	return a.c.OpenPaths(paths, "dialog"), nil
}

// About is shown on the How it works page.
type About struct {
	Version   string  `json:"version"`
	LogDir    string  `json:"logDir"`
	StartupMS float64 `json:"startupMs"`
	OS        string  `json:"os"`
}

// Info returns facts for the How it works page.
func (a *API) Info() About {
	c := a.c
	c.mu.Lock()
	ms := float64(c.readyAt.Microseconds()) / 1000
	c.mu.Unlock()
	return About{Version: Version, LogDir: c.log.Dir(), StartupMS: ms, OS: runtime.GOOS}
}

func trim(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
