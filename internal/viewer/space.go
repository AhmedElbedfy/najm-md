package viewer

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/open"
	"github.com/AhmedElbedfy/najm-md/internal/search"
	"github.com/AhmedElbedfy/najm-md/internal/trash"
	"github.com/AhmedElbedfy/najm-md/internal/workspace"
)

var errNoSpace = errors.New("choose a workspace folder first")

// Begin prepares what Najm keeps between runs: it opens the workspace,
// applies the time limits of history and trash, and brings back files with
// unsaved text. Call it once, before the window shows.
func (c *Core) Begin() {
	c.recoverChanges()
	go c.watchIdle(5 * time.Second)
	if dir := c.state.Workspace(); dir != "" {
		if err := c.setSpace(dir); err != nil {
			c.log.Add("workspace_failed", dir, err.Error())
			c.problem(Problem{Name: "your workspace", Message: err.Error() + ": " + dir})
		}
	}
	for _, d := range c.drafts.All(time.Now()) {
		name := filepath.Base(d.Path)
		_, err := c.openOne(d.Path, "unsaved-text")
		if err == nil {
			continue
		}
		// Its file is gone. The trash is where the user looks for lost text.
		// The text of a locked file is a locked file itself.
		data := d.Sealed
		if data == nil {
			data = []byte(d.Text)
		}
		if _, terr := c.trash.Put(d.Path, name, data, true); terr == nil {
			_ = c.drafts.Remove(d.Path)
			c.problem(Problem{Name: name, Message: "It had unsaved text, which is now in Najm's trash. You can restore it from there."})
		}
	}
	go func() {
		c.history.Prune()
		c.trash.Prune()
		c.log.Prune()
	}()
}

func (c *Core) workspace() (*workspace.Space, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.space == nil {
		return nil, errNoSpace
	}
	return c.space, nil
}

// setSpace switches to another workspace folder ("" for none). Open
// documents stay open; from now on they read through the new one if they
// are inside it.
func (c *Core) setSpace(dir string) error {
	c.write.Lock()
	defer c.write.Unlock()
	var sp *workspace.Space
	var root *open.Root
	if dir != "" {
		var err error
		if sp, err = workspace.Open(dir, c.data.Path()); err != nil {
			return err
		}
		dir, root = sp.Dir(), sp.Root
	}
	c.mu.Lock()
	old := c.space
	c.space = sp
	tabs := make(map[string]*tab, len(c.tabs))
	for id, t := range c.tabs {
		tabs[id] = t
	}
	c.mu.Unlock()
	for id, t := range tabs {
		p := t.file.Doc().Path
		if err := t.file.Retarget(p, root); err != nil {
			c.log.Add("workspace_tab_failed", p, err.Error())
			continue
		}
		if v, err := c.view(id); err == nil {
			c.emit(EventTab, v)
		}
	}
	for _, t := range tabs {
		c.reveal(t)
	}
	old.Close()
	c.state.SetWorkspace(dir)
	if sp != nil {
		c.log.Add("workspace", dir, "")
		go func() {
			c.rescan()
			sp.Watch(c.onDisk)
		}()
	}
	return nil
}

// rescan lists the workspace again and tells the page if it changed.
func (c *Core) rescan() {
	sp, err := c.workspace()
	if err != nil {
		return
	}
	if err := sp.Scan(func() { c.emit(EventTree, "") }); err != nil {
		c.log.Add("workspace_failed", sp.Dir(), err.Error())
	}
}

// onDisk runs after something in the workspace changed, by Najm or not.
func (c *Core) onDisk() {
	c.rescan()
	if ids := c.changedTabs(true); len(ids) > 0 {
		c.emit(EventDisk, ids)
	}
}

// Place is a recent file or favorite.
type Place struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Dir     string `json:"dir"`
	Starred bool   `json:"starred"`
}

// Space is what the sidebar shows.
type Space struct {
	Dir       string               `json:"dir"` // "" without a workspace
	Name      string               `json:"name"`
	Suggested string               `json:"suggested"`
	Nodes     []workspace.Node     `json:"nodes"`
	Truncated bool                 `json:"truncated"`
	Recent    []Place              `json:"recent"`
	Favorites []Place              `json:"favorites"`
	Templates []workspace.Template `json:"templates"`
}

// Workspace returns the sidebar's content.
func (a *API) Workspace() Space {
	c := a.c
	out := Space{Suggested: workspace.Suggested(), Nodes: []workspace.Node{}, Templates: workspace.Templates}
	if sp, err := c.workspace(); err == nil {
		out.Dir, out.Name = sp.Dir(), filepath.Base(sp.Dir())
		out.Nodes, out.Truncated = sp.Tree()
	}
	fav := c.state.Favorites()
	out.Favorites = c.placesOf(fav, fav)
	out.Recent = c.placesOf(c.state.Recent(), fav)
	return out
}

func (c *Core) placesOf(paths, fav []string) []Place {
	out := []Place{}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, p := range paths {
		id := ""
		for k, v := range c.places {
			if v == p {
				id = k
			}
		}
		if id == "" {
			id = newID()
			c.places[id] = p
		}
		pl := Place{ID: id, Name: filepath.Base(p), Dir: filepath.Dir(p)}
		for _, f := range fav {
			pl.Starred = pl.Starred || samePath(f, p)
		}
		out = append(out, pl)
	}
	return out
}

func (c *Core) place(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.places[id]
	if !ok {
		return "", errors.New("this file is no longer in the list")
	}
	return p, nil
}

// OpenPlace opens a recent file or favorite.
func (a *API) OpenPlace(id string) (Tab, error) {
	p, err := a.c.place(id)
	if err != nil {
		return Tab{}, err
	}
	return a.c.openOne(p, "recent")
}

// ForgetPlace removes a file from the recent and favorite lists.
func (a *API) ForgetPlace(id string) error {
	p, err := a.c.place(id)
	if err != nil {
		return err
	}
	a.c.state.Forget(p)
	return nil
}

// Star adds a tab's file to the favorites, or removes it.
func (a *API) Star(id string, on bool) (Tab, error) {
	f, err := a.c.file(id)
	if err != nil {
		return Tab{}, err
	}
	if err := a.c.state.Star(f.Doc().Path, on); err != nil {
		return Tab{}, err
	}
	return a.c.view(id)
}

// PickWorkspace shows Windows' folder dialog and switches to the folder.
// It returns false if the user closed the dialog.
func (a *API) PickWorkspace() (bool, error) {
	c := a.c
	c.mu.Lock()
	h, start := c.host, ""
	if c.space != nil {
		start = c.space.Dir()
	}
	c.mu.Unlock()
	if h == nil {
		return false, errors.New("not available")
	}
	dir, err := h.PickFolder(start)
	if err != nil || dir == "" {
		return false, nil
	}
	return true, c.setSpace(dir)
}

// SuggestedWorkspace makes Documents\Najm if needed and switches to it.
func (a *API) SuggestedWorkspace() error {
	dir := workspace.Suggested()
	if dir == "" {
		return errors.New("Windows didn't say where your Documents folder is; choose a folder instead")
	}
	if err := workspace.Make(dir); err != nil {
		return errors.New("the folder could not be made; choose another one")
	}
	return a.c.setSpace(dir)
}

// CloseWorkspace goes back to single files. Nothing in the folder changes.
func (a *API) CloseWorkspace() error { return a.c.setSpace("") }

// OpenNode opens a file from the tree or the search results.
func (a *API) OpenNode(node string) (Tab, error) {
	sp, err := a.c.workspace()
	if err != nil {
		return Tab{}, err
	}
	p, dir, err := sp.Path(node)
	if err != nil {
		return Tab{}, err
	}
	if dir {
		return Tab{}, workspace.ErrNoItem
	}
	return a.c.openOne(p, "workspace")
}

// change runs one change in the workspace and lists it again.
func (c *Core) change(event string, f func(sp *workspace.Space) (string, error)) error {
	c.write.Lock()
	defer c.write.Unlock()
	sp, err := c.workspace()
	if err != nil {
		return err
	}
	p, err := f(sp)
	if err != nil {
		c.log.Add(event+"_failed", p, err.Error())
		return err
	}
	c.log.Add(event, p, "")
	c.rescan()
	return nil
}

// NewFile makes a file from a template and opens it.
func (a *API) NewFile(folder, name, template string) (Tab, error) {
	var made string
	err := a.c.change("new_file", func(sp *workspace.Space) (string, error) {
		title := strings.TrimSpace(name)
		if k, err := open.Kind(title); err == nil {
			title = title[:len(title)-len(k)]
		}
		var err error
		made, err = sp.NewFile(folder, name, workspace.Body(template, title, time.Now()))
		return made, err
	})
	if err != nil {
		return Tab{}, err
	}
	return a.c.openOne(made, "new")
}

// NewFolder makes a folder.
func (a *API) NewFolder(parent, name string) error {
	return a.c.change("new_folder", func(sp *workspace.Space) (string, error) {
		return "", sp.NewFolder(parent, name)
	})
}

// Rename gives a file or folder a new name.
func (a *API) Rename(node, name string) error {
	return a.c.change("rename", func(sp *workspace.Space) (string, error) {
		return a.c.follow(sp, func() (workspace.Moved, error) { return sp.Rename(node, name) })
	})
}

// Move puts a file or folder into another folder ("" is the top).
func (a *API) Move(node, folder string) error {
	return a.c.change("move", func(sp *workspace.Space) (string, error) {
		return a.c.follow(sp, func() (workspace.Moved, error) { return sp.Move(node, folder) })
	})
}

// follow takes history, unsaved text, open tabs, recent files and favorites
// along with a renamed file or folder.
func (c *Core) follow(sp *workspace.Space, f func() (workspace.Moved, error)) (string, error) {
	nodes, _ := sp.Tree()
	var files []string
	for _, n := range nodes {
		if p, dir, err := sp.Path(n.ID); err == nil && !dir {
			files = append(files, p)
		}
	}
	m, err := f()
	if err != nil {
		return m.From, err
	}
	for _, p := range files {
		if to := m.Map(p); to != "" && to != p {
			if err := errors.Join(c.history.Move(p, to), c.drafts.Move(p, to)); err != nil {
				c.log.Add("history_move_failed", p, err.Error())
			}
		}
	}
	c.state.Moved(m.Map)
	c.mu.Lock()
	tabs := make(map[string]*tab, len(c.tabs))
	for id, t := range c.tabs {
		tabs[id] = t
	}
	c.mu.Unlock()
	for id, t := range tabs {
		was := t.file.Doc().Path
		to := m.Map(was)
		if to == "" {
			continue
		}
		if err := t.file.Retarget(to, sp.Root); err != nil {
			c.log.Add("rename_tab_failed", to, err.Error())
			continue
		}
		sp.Conceal(was)
		c.reveal(t)
		if v, err := c.view(id); err == nil {
			c.emit(EventTab, v)
		}
	}
	return m.From + " -> " + m.To, nil
}

// Delete moves a file to Najm's trash, or removes an empty folder. A file
// with unsaved text in a tab is left alone.
func (a *API) Delete(node string) error {
	c := a.c
	return c.change("delete", func(sp *workspace.Space) (string, error) {
		p, dir, err := sp.Path(node)
		if err != nil {
			return "", err
		}
		c.mu.Lock()
		id := c.tabOf(p)
		dirty := id != "" && c.tabs[id].dirty
		c.mu.Unlock()
		if _, ok := c.drafts.Load(p); (dirty || ok) && !dir {
			return p, errors.New("this file has unsaved text; save or discard it first")
		}
		var item trash.Item
		p, err = sp.Delete(node, func(path, name string, data []byte) error {
			item, err = c.trash.Put(path, name, data, false)
			if err != nil {
				return errors.New("the file could not be copied to Najm's trash, so it wasn't deleted")
			}
			return nil
		})
		if err != nil {
			if item.ID != "" { // the original is still there
				_ = c.trash.Remove(item.ID)
			}
			return p, err
		}
		if id != "" {
			a.Close(id)
			c.emit(EventGone, id)
		}
		c.state.Forget(p)
		return p, nil
	})
}

// Trash lists the deleted files, newest first.
func (a *API) Trash() []trash.Item { return a.c.trash.List() }

// TrashRestore puts a deleted file back and opens it. It never replaces
// anything: if the place is taken it gets a number.
func (a *API) TrashRestore(item string) (Tab, error) {
	var back string
	err := a.c.change("trash_restored", func(sp *workspace.Space) (string, error) {
		it, data, err := a.c.trash.Read(item)
		if err != nil {
			return "", err
		}
		if back, err = sp.Restore(it.Path, it.Name, data); err != nil {
			return it.Path, err
		}
		_ = a.c.trash.Remove(item) // at worst it is in both places
		return back, nil
	})
	if err != nil {
		return Tab{}, err
	}
	return a.c.openOne(back, "trash")
}

// TrashDelete removes a deleted file for good.
func (a *API) TrashDelete(item string) error {
	it, _, err := a.c.trash.Read(item)
	if err != nil {
		return err
	}
	a.c.log.Add("trash_deleted", it.Path, "")
	return a.c.trash.Remove(item)
}

// SaveToWorkspace copies a tab to the workspace and opens the copy. With
// edited set, text is what the user typed: it goes into the copy, and the
// original stays as it is on disk.
func (a *API) SaveToWorkspace(id, text string, edited, keepSecrets bool) (SaveResult, error) {
	c := a.c
	t, err := c.tab(id)
	if err != nil {
		return SaveResult{}, err
	}
	if doc := t.file.Doc(); doc.Locked && edited {
		return SaveResult{}, open.ErrLocked
	}
	var data []byte
	if edited {
		if found := c.secrets(t, text, keepSecrets, t.file.Doc().Path); len(found) > 0 {
			return SaveResult{Kind: "secrets", Findings: found}, nil
		}
		c.mu.Lock()
		format := t.format
		c.mu.Unlock()
		if data, err = t.file.Seal(format.Encode(text)); err != nil {
			return SaveResult{}, err
		}
	} else if data, err = t.file.OnDisk(); err != nil {
		return SaveResult{}, errors.New("the file on disk can't be read")
	}
	var made string
	err = c.change("save_to_workspace", func(sp *workspace.Space) (string, error) {
		made, err = sp.Import(t.file.Doc().Name, data)
		return made, err
	})
	if err != nil {
		return SaveResult{}, err
	}
	if edited {
		_ = c.clean(t)
	}
	v, err := c.openOne(made, "workspace")
	if err != nil {
		return SaveResult{}, err
	}
	if k := t.file.Keys(); k != nil && v.Locked { // the copy opens with the password just used
		if copied, err := c.tab(v.ID); err == nil {
			if k, err := k.Clone(); err == nil {
				c.write.Lock()
				if c.openWith(copied, k, false) == nil {
					_, _ = c.unlocked(v.ID, copied)
				} else {
					k.Close()
				}
				c.write.Unlock()
				if now, err := c.view(v.ID); err == nil {
					v = now
				}
			}
		}
	}
	return SaveResult{Kind: "saved", Tab: &v}, nil
}

// Search looks for words in the workspace. The words are never logged.
func (a *API) Search(q string) ([]search.Hit, error) {
	sp, err := a.c.workspace()
	if err != nil {
		return nil, err
	}
	if len(q) > 200 {
		q = strings.ToValidUTF8(q[:200], "")
	}
	return sp.Index.Find(q), nil
}
