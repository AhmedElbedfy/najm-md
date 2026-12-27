package viewer

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/AhmedElbedfy/majarra-core/fsguard"

	"github.com/AhmedElbedfy/najm-md/internal/diff"
	"github.com/AhmedElbedfy/najm-md/internal/drafts"
	"github.com/AhmedElbedfy/najm-md/internal/editor"
	"github.com/AhmedElbedfy/najm-md/internal/history"
	"github.com/AhmedElbedfy/najm-md/internal/open"
)

// Text is what the editor starts with.
type Text struct {
	Text  string    `json:"text"`
	CRLF  bool      `json:"crlf"`
	Mixed bool      `json:"mixed"` // a save will make the line endings the same
	Typed time.Time `json:"typed"` // for restored text: when it was typed
	Moved bool      `json:"moved"` // for restored text: the file changed since
}

// Edit returns a tab's text for the editor, read from disk now.
func (a *API) Edit(id string) (Text, error) {
	t, err := a.c.tab(id)
	if err != nil {
		return Text{}, err
	}
	if t.file.Doc().Locked {
		return Text{}, open.ErrLocked
	}
	if err := t.file.CanWrite(); err != nil {
		if errors.Is(err, open.ErrReadOnly) {
			return Text{}, errors.New("this file is read-only; use Save to workspace to edit a copy")
		}
		return Text{}, err
	}
	data, err := t.file.Source()
	if err != nil {
		return Text{}, err
	}
	s, f, err := editor.Decode(data)
	if err != nil {
		return Text{}, err
	}
	a.c.mu.Lock()
	t.format, t.base, t.edited = f, t.file.Sum(), true
	a.c.mu.Unlock()
	return Text{Text: s, CRLF: f.CRLF, Mixed: f.Mixed}, nil
}

// Preview renders the editor's text.
func (a *API) Preview(text string) (open.Rendered, error) { return open.Render([]byte(text)) }

// Draft keeps text that isn't saved yet, so it survives a crash or an update.
// The page sends it at the first change and then shortly after typing stops.
// rev grows with every change in the page, so a save that ends later than
// this call can tell that this text is newer than what it saved.
func (a *API) Draft(id, text string, rev int64) error {
	t, err := a.c.tab(id)
	if err != nil {
		return err
	}
	if len(text) > maxDraft {
		return open.ErrTooLarge
	}
	// While the file gets or loses its password this waits, so the text can't
	// end up readable next to a file that is locked by now.
	a.c.typing.Lock()
	defer a.c.typing.Unlock()
	doc := t.file.Doc()
	d := drafts.Draft{Path: doc.Path, Time: time.Now().UTC()}
	if doc.Encrypted {
		if d.Sealed, err = t.file.Seal([]byte(text)); err != nil {
			return err
		}
	} else {
		d.Text = text
	}
	a.c.mu.Lock()
	t.dirty, t.rev = true, max(t.rev, rev)
	d.Base = hex.EncodeToString(t.base[:])
	a.c.mu.Unlock()
	return a.c.drafts.Save(d)
}

// maxDraft is more than a file may hold: text that got too large to save
// must still survive a crash or a lock.
const maxDraft = 4 * open.MaxDoc

// Restore returns the unsaved text Najm kept for a tab.
func (a *API) Restore(id string) (Text, error) {
	out, err := a.Edit(id) // checks that the file can be edited, and its format
	if err != nil {
		return Text{}, err
	}
	t, err := a.c.tab(id)
	if err != nil {
		return Text{}, err
	}
	path := t.file.Doc().Path
	d, ok := a.c.drafts.Load(path)
	if !ok {
		return Text{}, errors.New("there is no unsaved text for this file")
	}
	if d.Sealed != nil {
		b, err := t.file.Plain(d.Sealed)
		if err != nil {
			return Text{}, errors.New("the unsaved text was locked with another password, so it can't be read with this one")
		}
		d.Text = string(b)
	}
	out.Text, out.Typed = d.Text, d.Time
	a.c.mu.Lock()
	t.dirty = true
	// The text was typed over the content back then. If the file changed
	// since, saving must show the difference instead of replacing it.
	if b, err := hex.DecodeString(d.Base); err == nil && len(b) == len(t.base) {
		out.Moved = t.base != [32]byte(b)
		t.base = [32]byte(b)
	}
	a.c.mu.Unlock()
	a.c.log.Add("unsaved_restored", path, "")
	return out, nil
}

// Discard forgets a tab's unsaved text.
func (a *API) Discard(id string) error {
	t, err := a.c.tab(id)
	if err != nil {
		return err
	}
	return a.c.clean(t)
}

func (c *Core) clean(t *tab) error {
	c.typing.Lock()
	defer c.typing.Unlock()
	return c.forgetText(t)
}

// saved drops the unsaved text after a save, unless the user typed on while
// it ran: text newer than rev stays, now based on what was just saved.
func (c *Core) saved(t *tab, rev int64) error {
	c.typing.Lock()
	defer c.typing.Unlock()
	c.mu.Lock()
	newer := t.dirty && t.rev > rev
	base := hex.EncodeToString(t.base[:])
	c.mu.Unlock()
	if !newer {
		return c.forgetText(t)
	}
	d, ok := c.drafts.Load(t.file.Doc().Path)
	if !ok {
		return nil
	}
	d.Base = base
	return c.drafts.Save(d)
}

// forgetText removes a tab's unsaved text. The caller holds c.typing.
func (c *Core) forgetText(t *tab) error {
	c.mu.Lock()
	t.dirty = false
	c.mu.Unlock()
	return c.drafts.Remove(t.file.Doc().Path)
}

// SaveOptions carry the user's answers to what Save asked before.
type SaveOptions struct {
	Confirmed   bool   `json:"confirmed"`   // change this file outside the workspace
	KeepSecrets bool   `json:"keepSecrets"` // save although it seems to hold secrets
	Overwrite   string `json:"overwrite"`   // the Token of the version the user saw and chose to replace
	Recreate    bool   `json:"recreate"`    // write a file that was deleted meanwhile
	Rev         int64  `json:"rev"`         // see Draft: how new the text is
	Damaged     bool   `json:"-"`           // replace a locked file that doesn't open any more
}

// SaveResult says what happened, or what Najm needs to know first.
type SaveResult struct {
	Kind     string           `json:"kind"` // "saved", "confirm", "secrets", "conflict" or "gone"
	Tab      *Tab             `json:"tab,omitempty"`
	Findings []editor.Finding `json:"findings,omitempty"`
	Diff     *diff.Result     `json:"diff,omitempty"`
	Token    string           `json:"token,omitempty"`
	Warning  string           `json:"warning,omitempty"`
}

// Save writes a tab's text to its file. Anything but "saved" means nothing
// was written and the page has to ask the user.
func (a *API) Save(id, text string, o SaveOptions) (SaveResult, error) {
	c := a.c
	c.write.Lock()
	defer c.write.Unlock()
	t, err := c.tab(id)
	if err != nil {
		return SaveResult{}, err
	}
	doc := t.file.Doc()
	if doc.Locked {
		return SaveResult{}, open.ErrLocked
	}
	c.mu.Lock()
	ok := doc.InWorkspace || o.Confirmed || c.approved[doc.Path]
	format, base := t.format, t.base
	c.mu.Unlock()
	if !ok {
		return SaveResult{Kind: "confirm"}, nil
	}
	if found := c.secrets(t, text, o.KeepSecrets, doc.Path); len(found) > 0 {
		return SaveResult{Kind: "secrets", Findings: found}, nil
	}
	res, err := c.save(id, t, format.Encode(text), base, o)
	if err == nil && res.Kind == "saved" {
		c.mu.Lock()
		c.approved[doc.Path] = true
		c.mu.Unlock()
	}
	return res, err
}

// secrets returns what the user still has to decide about.
func (c *Core) secrets(t *tab, text string, keep bool, path string) []editor.Finding {
	if t.file.Doc().Encrypted {
		return nil // a locked file is where they belong
	}
	c.mu.Lock()
	kept := make(map[string]bool, len(t.keep))
	for k := range t.keep {
		kept[k] = true
	}
	c.mu.Unlock()
	found := editor.Secrets(text, kept)
	if len(found) == 0 || !keep {
		return found
	}
	c.mu.Lock()
	for _, f := range found {
		t.keep[f.Print()] = true
	}
	c.mu.Unlock()
	c.log.Add("secrets_kept", path, fmt.Sprintf("%d suspected secret(s) saved as text", len(found)))
	return nil
}

// save replaces the file if it still is what the user started from (base),
// or the version they chose to replace. Both versions end up in history.
// text is the file's new text; what goes on disk is encrypted if the file
// is. The caller holds c.write.
func (c *Core) save(id string, t *tab, text []byte, base [32]byte, o SaveOptions) (SaveResult, error) {
	doc := t.file.Doc()
	path := doc.Path
	fail := func(err error) (SaveResult, error) {
		c.log.Add("save_failed", path, err.Error())
		return SaveResult{}, err
	}
	if len(text) > open.MaxDoc {
		return fail(errors.New("this text is too large to save (more than 8 MB)"))
	}
	if err := t.file.CanWrite(); err != nil {
		return fail(err)
	}
	res := SaveResult{Kind: "saved"}
	disk, err := t.file.OnDisk()
	gone := errors.Is(err, fs.ErrNotExist)
	same := false // a locked file that holds this text already
	switch {
	case gone:
		if !o.Recreate {
			return SaveResult{Kind: "gone"}, nil
		}
	case err != nil:
		return fail(errors.New("the file on disk can't be read, so Najm didn't replace it"))
	default:
		sum := fsguard.Sum(disk)
		token := hex.EncodeToString(sum[:])
		was, err := t.file.Plain(disk)
		if err != nil && !o.Damaged {
			return fail(errors.New("the file on disk was changed by something else and no longer opens with your password, so Najm didn't replace it; your text is still in the editor, and Save to workspace puts it in a new locked file"))
		}
		if sum != base && !bytes.Equal(was, text) && token != o.Overwrite {
			d := diff.Compare(string(was), string(text))
			return SaveResult{Kind: "conflict", Diff: &d, Token: token}, nil
		}
		same = doc.Encrypted && err == nil && bytes.Equal(was, text)
		if o.Damaged && err != nil {
			// Kept where the user can find it, not as a version that can't open.
			if _, err := c.trash.Put(path, doc.Name, disk, false); err != nil {
				return fail(errors.New("the damaged file could not be copied to Najm's trash first, so it wasn't replaced"))
			}
		} else if err := c.history.Add(path, disk, doc.Encrypted); err != nil {
			res.Warning = "The version before this one could not be kept in history."
		}
		base = sum
	}
	if !same {
		data, err := t.file.Seal(text)
		if err != nil {
			return fail(err)
		}
		if err := t.file.Write(data, base); err != nil {
			if errors.Is(err, fsguard.ErrChanged) {
				return fail(errors.New("the file changed on disk while Najm was saving; save again to compare"))
			}
			return fail(plainWriteError(err))
		}
		if err := c.history.Add(path, data, doc.Encrypted); err != nil && res.Warning == "" {
			res.Warning = "This version could not be added to history."
		}
	}
	c.mu.Lock()
	t.base = t.file.Sum()
	c.mu.Unlock()
	_ = c.saved(t, o.Rev)
	c.idle.Touch(time.Now())
	c.log.Add("save", path, "")
	c.reveal(t)
	if doc.InWorkspace {
		go c.rescan()
	}
	v, err := c.view(id)
	if err != nil {
		return SaveResult{}, err
	}
	res.Tab = &v
	return res, nil
}

func plainWriteError(err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return errors.New("Windows didn't let Najm save here (another program may have the file open, or you may lack permission); your text is still in the editor")
	}
	return fmt.Errorf("the file could not be saved, and your text is still in the editor: %w", err)
}

// Redact returns text with every suspected secret replaced by a placeholder.
func (a *API) Redact(text string) string { return editor.Redact(text) }

// TakeDisk drops a tab's unsaved text in favor of the file on disk. The text
// goes to history first, so choosing wrong loses nothing.
func (a *API) TakeDisk(id, text string) (Tab, error) {
	t, err := a.c.tab(id)
	if err != nil {
		return Tab{}, err
	}
	a.c.mu.Lock()
	format := t.format
	a.c.mu.Unlock()
	doc := t.file.Doc()
	path := doc.Path
	disk, err := t.file.OnDisk()
	if err != nil {
		return Tab{}, errors.New("the file on disk can't be read")
	}
	mine, err := t.file.Seal(format.Encode(text))
	if err != nil {
		return Tab{}, err
	}
	if err := errors.Join(a.c.history.Add(path, mine, doc.Encrypted), a.c.history.Add(path, disk, doc.Encrypted)); err != nil {
		return Tab{}, errors.New("your text could not be kept in history, so Najm left everything as it is")
	}
	if err := a.c.clean(t); err != nil {
		return Tab{}, err
	}
	return a.Reload(id)
}

// CheckDisk returns the open tabs whose file changed on disk. The page asks
// when its window comes to the front.
func (a *API) CheckDisk() []string { return a.c.changedTabs(false) }

func (c *Core) changedTabs(inSpaceOnly bool) []string {
	c.mu.Lock()
	files := make(map[string]*open.File, len(c.tabs))
	for id, t := range c.tabs {
		files[id] = t.file
	}
	c.mu.Unlock()
	out := []string{}
	for id, f := range files {
		if (!inSpaceOnly || f.Doc().InWorkspace) && f.Changed() {
			out = append(out, id)
		}
	}
	return out
}

// History lists the stored versions of a tab's file, newest first.
func (a *API) History(id string) ([]history.Version, error) {
	f, err := a.c.file(id)
	if err != nil {
		return nil, err
	}
	return a.c.history.List(f.Doc().Path), nil
}

// HistoryDiff shows what restoring a version would change in the file.
func (a *API) HistoryDiff(id, version string) (diff.Result, error) {
	f, err := a.c.file(id)
	if err != nil {
		return diff.Result{}, err
	}
	old, err := a.c.version(f, version)
	if err != nil {
		return diff.Result{}, err
	}
	now, err := f.OnDisk()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return diff.Result{}, errors.New("the file on disk can't be read")
	}
	if len(now) > 0 {
		if now, err = f.Plain(now); err != nil {
			if !f.Doc().Damaged {
				return diff.Result{}, err
			}
			now = nil // everything in the version comes back
		}
	}
	return diff.Compare(string(now), string(old)), nil
}

// version returns the text of a stored version.
func (c *Core) version(f *open.File, id string) ([]byte, error) {
	data, locked, err := c.history.Read(f.Doc().Path, id)
	if err != nil || !locked {
		return data, err
	}
	text, err := f.Plain(data)
	if errors.Is(err, open.ErrWrongPassword) {
		return nil, errors.New("this version was locked with another password, so it can't be shown")
	}
	return text, err
}

// HistoryRestore puts a stored version back. The content it replaces goes to
// history too. It refuses while the tab holds unsaved text.
func (a *API) HistoryRestore(id, version string) (SaveResult, error) {
	c := a.c
	c.write.Lock()
	defer c.write.Unlock()
	t, err := c.tab(id)
	if err != nil {
		return SaveResult{}, err
	}
	c.mu.Lock()
	dirty := t.dirty
	c.mu.Unlock()
	if dirty {
		return SaveResult{}, errors.New("save or discard your changes first")
	}
	path := t.file.Doc().Path
	old, err := c.version(t.file, version)
	if err != nil {
		return SaveResult{}, err
	}
	// The user just compared this version with the file on disk.
	base := t.file.Sum()
	if disk, err := t.file.OnDisk(); err == nil {
		base = fsguard.Sum(disk)
	}
	res, err := c.save(id, t, old, base, SaveOptions{Recreate: true, Damaged: t.file.Doc().Damaged})
	if err == nil {
		c.log.Add("history_restored", path, version)
	}
	return res, err
}

// HistoryClear removes every stored version of a tab's file.
func (a *API) HistoryClear(id string) error {
	f, err := a.c.file(id)
	if err != nil {
		return err
	}
	a.c.log.Add("history_cleared", f.Doc().Path, "")
	return a.c.history.Clear(f.Doc().Path)
}

// MayClose is asked when the user closes the window. With unsaved text it
// returns false and has the page ask what to do. It also asks the page when a
// file was opened for editing, because words typed a moment ago may not have
// arrived here yet; with nothing to save the page closes Najm at once. Trying
// again after a moment closes Najm anyway (the page may be stuck): the text is
// kept as unsaved and offered the next time the file opens.
func (c *Core) MayClose(now time.Time) bool {
	c.mu.Lock()
	dirty := false
	for _, t := range c.tabs {
		dirty = dirty || t.dirty || t.edited
	}
	if !dirty || c.quitting || !c.ready || (!c.askedAt.IsZero() && now.Sub(c.askedAt) > 2*time.Second && now.Sub(c.askedAt) < time.Minute) {
		c.mu.Unlock()
		return true
	}
	if now.Sub(c.askedAt) > 2*time.Second {
		c.askedAt = now
	}
	c.mu.Unlock()
	c.emit(EventQuit, "")
	return false
}

// StayOpen is called when the user cancels closing.
func (a *API) StayOpen() {
	a.c.mu.Lock()
	a.c.askedAt = time.Time{}
	a.c.mu.Unlock()
}

// Quit closes Najm after the user decided about every unsaved file.
func (a *API) Quit() {
	a.c.mu.Lock()
	a.c.quitting = true
	h := a.c.host
	a.c.mu.Unlock()
	if h != nil {
		h.Quit()
	}
}
