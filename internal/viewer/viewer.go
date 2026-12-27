// Package viewer holds Najm's open tabs and is the only thing the window's
// page can call.
//
// The page never sends a file path. It gets IDs for tabs, for files and
// folders in the workspace and for recent files, and everything it asks for
// is resolved here through a folder guard. Paths come only from Windows
// (double-click, Open with, a second launch), a drop on the window or Najm's
// own dialogs, all on the Go side.
//
// viewer.go holds the tabs, edit.go editing, saving and history, lock.go
// files with a password, space.go the workspace, trash and search.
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

	"github.com/AhmedElbedfy/majarra-core/format"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/appdata"
	"github.com/AhmedElbedfy/najm-md/internal/drafts"
	"github.com/AhmedElbedfy/najm-md/internal/editor"
	"github.com/AhmedElbedfy/najm-md/internal/history"
	"github.com/AhmedElbedfy/najm-md/internal/lock"
	"github.com/AhmedElbedfy/najm-md/internal/open"
	"github.com/AhmedElbedfy/najm-md/internal/state"
	"github.com/AhmedElbedfy/najm-md/internal/trash"
	"github.com/AhmedElbedfy/najm-md/internal/workspace"
)

// Version is Najm's version, shown in the app.
const Version = "0.5.0"

// MaxTabs keeps a runaway drop (or a script) from opening thousands of tabs.
const MaxTabs = 64

// Event names sent to the page.
const (
	EventOpened = "najm:opened" // Tab
	EventFocus  = "najm:focus"  // tab ID
	EventError  = "najm:error"  // Problem
	EventTab    = "najm:tab"    // Tab: the same document under a new name or place
	EventGone   = "najm:gone"   // tab ID: its file was deleted here
	EventDisk   = "najm:disk"   // list of tab IDs whose file changed on disk
	EventTree   = "najm:tree"   // the workspace changed
	EventQuit   = "najm:quit"   // the user wants to close Najm, and the page may hold text that is not saved
	EventLock   = "najm:lock"   // AutoLocked: hand over unsaved text, these files are locking
)

// Host is what the viewer needs from the desktop shell (Wails in the app,
// a fake in tests).
type Host interface {
	Emit(name string, data any)
	OpenURL(url string) error
	PickFiles() ([]string, error)
	PickFolder(start string) (string, error)
	Focus()
	Quit()
}

// Tab is one open document.
type Tab struct {
	ID      string `json:"id"`
	Unsaved bool   `json:"unsaved"` // Najm holds text for it that was never saved
	Starred bool   `json:"starred"`
	Held    bool   `json:"held"` // locked and damaged, but its earlier versions are open
	open.Document
}

// Problem is a file that could not be opened.
type Problem struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Notice  bool   `json:"notice"` // not about opening: Message stands on its own
}

// tab is what Core knows about one open document.
type tab struct {
	file   *open.File
	format editor.Format
	base   [32]byte        // the content the user's text was typed over
	dirty  bool            // the page holds unsaved text
	rev    int64           // the newest text the page handed over with Draft
	edited bool            // an editor was opened: the page may hold text Go hasn't heard of
	keep   map[string]bool // secrets the user chose to keep
}

// Core holds the tabs and the workspace. Go code (main.go) calls OpenPaths;
// the page calls the methods on API.
type Core struct {
	mu       sync.Mutex
	host     Host
	log      *activity.Log
	tabs     map[string]*tab
	order    []string
	ready    bool
	early    []Problem // problems before the page was ready
	started  time.Time
	readyAt  time.Duration
	places   map[string]string // IDs of recent files and favorites
	approved map[string]bool   // files outside the workspace the user agreed to change
	space    *workspace.Space
	askedAt  time.Time // when closing was last held back for unsaved text
	quitting bool
	why      string // why Najm last locked by itself, for the log
	whyUntil time.Time
	grace    time.Duration // see pageGrace; shorter in tests

	throttle lock.Throttle // wrong passwords
	idle     lock.Idle
	idleTest time.Duration // replaces the chosen idle time in tests
	done     chan struct{} // closed by CloseAll
	closing  sync.Once
	step     func(string) error // stops a change of form in tests

	write      sync.Mutex        // one change to files at a time; taken before typing and mu
	typing     sync.Mutex        // unsaved text on disk and its file's form change one after the other; taken before mu
	remembered []*format.Keyring // passwords to try on other files; guarded by write

	data    *appdata.Dir
	state   *state.State
	history *history.Store
	drafts  *drafts.Store
	trash   *trash.Store
}

// New makes a Core. started is the process start time, for the startup
// figure shown in About. data is Najm's own folder; with nil Najm still
// reads and saves, but keeps no history, trash, workspace or unsaved text.
func New(host Host, log *activity.Log, started time.Time, data *appdata.Dir) *Core {
	return &Core{
		host: host, log: log, tabs: map[string]*tab{}, started: started,
		places: map[string]string{}, approved: map[string]bool{}, data: data,
		state: state.Load(data), history: history.New(data), drafts: drafts.New(data), trash: trash.New(data),
		grace: pageGrace, done: make(chan struct{}),
	}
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
	if id := c.tabOf(abs); id != "" {
		c.mu.Unlock()
		c.emit(EventFocus, id)
		return c.view(id)
	}
	if len(c.order) >= MaxTabs {
		c.mu.Unlock()
		return Tab{}, errors.New("too many tabs are open; close some first")
	}
	var root *open.Root
	if c.space != nil {
		root = c.space.Root
	}
	c.mu.Unlock()

	f, err := open.LoadIn(abs, root)
	if err != nil {
		return Tab{}, err
	}
	if d := f.Doc(); d.Damaged && len(c.history.List(abs)) == 0 {
		f.Close()
		return Tab{}, open.ErrNotLocked // no earlier version could help
	}
	id := newID()
	nt := &tab{file: f, base: f.Sum(), keep: map[string]bool{}}
	c.mu.Lock()
	c.tabs[id] = nt
	c.order = append(c.order, id)
	ready := c.ready
	c.mu.Unlock()
	c.log.Add("open", abs, source)
	c.state.Opened(abs)
	c.write.Lock()
	c.tryRemembered(id, nt)
	c.write.Unlock()
	t, err := c.view(id)
	if err != nil {
		return Tab{}, err
	}
	if ready {
		c.emit(EventOpened, t)
	}
	return t, nil
}

// tabOf returns the ID of the tab that shows abs, or "". The caller holds c.mu.
func (c *Core) tabOf(abs string) string {
	for _, id := range c.order {
		if samePath(c.tabs[id].file.Doc().Path, abs) {
			return id
		}
	}
	return ""
}

// view is what the page gets to know about a tab.
func (c *Core) view(id string) (Tab, error) {
	t, err := c.tab(id)
	if err != nil {
		return Tab{}, err
	}
	d := t.file.Doc()
	_, unsaved := c.drafts.Load(d.Path)
	starred := false
	for _, p := range c.state.Favorites() {
		starred = starred || samePath(p, d.Path)
	}
	return Tab{ID: id, Document: d, Unsaved: unsaved, Starred: starred, Held: d.Locked && t.file.Keys() != nil}, nil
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

func (c *Core) tab(id string) (*tab, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, ok := c.tabs[id]
	if !ok {
		return nil, errors.New("this tab is closed")
	}
	return t, nil
}

func (c *Core) file(id string) (*open.File, error) {
	t, err := c.tab(id)
	if err != nil {
		return nil, err
	}
	return t.file, nil
}

// CloseAll releases every tab and the workspace (on quit).
func (c *Core) CloseAll() {
	c.closing.Do(func() { close(c.done) })
	c.drafts.Flush()
	c.mu.Lock()
	tabs, sp := c.tabs, c.space
	c.tabs, c.order, c.space = map[string]*tab{}, nil, nil
	c.mu.Unlock()
	for _, t := range tabs {
		t.file.Close()
	}
	c.write.Lock()
	for _, k := range c.remembered {
		k.Close()
	}
	c.remembered = nil
	c.write.Unlock()
	sp.Close() // waits for a running Scan, which needs c.mu to finish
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
	order := append([]string(nil), c.order...)
	c.mu.Unlock()
	for _, id := range order {
		if t, err := c.view(id); err == nil {
			st.Tabs = append(st.Tabs, t)
		}
	}
	c.log.Add("ready", "", "startup "+c.readyAt.Round(time.Millisecond).String())
	return st
}

// Close closes a tab.
func (a *API) Close(id string) {
	c := a.c
	c.mu.Lock()
	t, ok := c.tabs[id]
	if ok {
		delete(c.tabs, id)
		for i, x := range c.order {
			if x == id {
				c.order = append(c.order[:i], c.order[i+1:]...)
				break
			}
		}
	}
	c.mu.Unlock()
	if ok {
		t.file.Close()
		c.conceal(t.file.Doc().Path)
		c.log.Add("close", t.file.Doc().Path, "")
	}
}

// Reload reads a tab's file again. An open locked file that no longer opens
// with its password (changed by another program) locks.
func (a *API) Reload(id string) (Tab, error) {
	c := a.c
	t, err := c.tab(id)
	if err != nil {
		return Tab{}, err
	}
	f := t.file
	if err := f.Reload(); err != nil {
		c.log.Add("reload_failed", f.Doc().Path, err.Error())
		if f.Keys() == nil || errors.Is(err, open.ErrNotFound) || errors.Is(err, open.ErrNoAccess) {
			return Tab{}, err
		}
		c.write.Lock()
		c.relock(t, "changed on disk")
		c.write.Unlock()
		if err := f.Reload(); err != nil {
			return Tab{}, err
		}
	}
	c.reveal(t)
	return c.view(id)
}

// Image returns a local image for a tab as a data: URL.
func (a *API) Image(id, src string) (string, error) {
	f, err := a.c.file(id)
	if err != nil {
		return "", err
	}
	u, err := f.Image(src)
	if err != nil {
		a.c.log.Add("image_blocked", f.Doc().Path, quote(f, src))
	}
	return u, err
}

// LinkResult is what the page should do with a clicked link.
type LinkResult struct {
	open.Link
	Tab *Tab `json:"tab,omitempty"`
}

// Link resolves a link clicked in a tab. Links to other Markdown files in
// the same folder, or anywhere in the workspace for a file in it, open (or focus) a tab. Web links come back as "external"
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
		a.c.log.Add("link_blocked", f.Doc().Path, quote(f, href))
	}
	return res, nil
}

// OpenExternal opens an http, https or mailto link of a tab in the default
// browser. The page calls it only after the user confirms.
func (a *API) OpenExternal(id, href string) error {
	f, err := a.c.file(id)
	if err != nil {
		return err
	}
	u, err := open.ExternalURL(href)
	if err != nil {
		return err
	}
	a.c.log.Add("link_external", f.Doc().Path, quote(f, u))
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

// DefaultApps opens the page of Windows' settings where the user can choose
// which app opens a file type. Windows doesn't let Najm choose for them.
func (a *API) DefaultApps() error {
	if a.c.host == nil {
		return errors.New("not available")
	}
	return a.c.host.OpenURL("ms-settings:defaultapps")
}

// About is shown on the How it works page.
type About struct {
	Version   string  `json:"version"`
	LogDir    string  `json:"logDir"`
	DataDir   string  `json:"dataDir"`
	StartupMS float64 `json:"startupMs"`
	OS        string  `json:"os"`
}

// Info returns facts for the How it works page.
func (a *API) Info() About {
	c := a.c
	c.mu.Lock()
	ms := float64(c.readyAt.Microseconds()) / 1000
	c.mu.Unlock()
	return About{Version: Version, LogDir: c.log.Dir(), DataDir: c.data.Path(), StartupMS: ms, OS: runtime.GOOS}
}

// quote is a link or picture address for the log. In a locked file it is part
// of the text, which the log must never hold.
func quote(f *open.File, s string) string {
	if f.Doc().Encrypted {
		return "(not noted: the file has a password)"
	}
	return trim(s, 200)
}

func trim(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
