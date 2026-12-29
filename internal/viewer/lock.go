package viewer

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"runtime/debug"
	"strings"
	"time"

	"github.com/AhmedElbedfy/majarra-core/format"
	"github.com/AhmedElbedfy/majarra-core/fsguard"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/diff"
	"github.com/AhmedElbedfy/najm-md/internal/drafts"
	"github.com/AhmedElbedfy/najm-md/internal/editor"
	"github.com/AhmedElbedfy/najm-md/internal/lock"
	"github.com/AhmedElbedfy/najm-md/internal/open"
	"github.com/AhmedElbedfy/najm-md/internal/state"
)

// pageGrace is how long the page has to hand over its text when Najm locks
// by itself. It answers in milliseconds unless it is stuck.
const pageGrace = 10 * time.Second

// maxRemembered bounds the passwords kept for "use it for other files too":
// each one is tried on every locked file that opens.
const maxRemembered = 5

func (c *Core) stores() *lock.Stores {
	return &lock.Stores{Dir: c.data, History: c.history, Drafts: c.drafts, Trash: c.trash, Moved: func(from, to string) {
		c.state.Moved(func(p string) string {
			if samePath(p, from) {
				return to
			}
			return ""
		})
	}}
}

// recoverChanges finishes or undoes what a crash stopped, and says so where
// the user has to know.
func (c *Core) recoverChanges() {
	c.data.CleanTemp(".")
	for _, r := range c.stores().Recover(time.Now()) {
		how := "undone"
		if r.Done {
			how = "finished"
		}
		c.log.Add("change_"+how, r.To, r.Op)
		if r.Done {
			continue
		}
		m := map[string]string{
			lock.OpLock:     "Najm was stopped while it was locking this file. The file is as it was, and it is NOT locked. Lock it again.",
			lock.OpRemove:   "Najm was stopped while it was removing the password. The file is as it was, still locked.",
			lock.OpPassword: "Najm was stopped while it was changing the password. The file still opens with the old one.",
		}[r.Op]
		c.problem(Problem{Name: base(r.From), Message: m, Notice: true})
	}
}

func base(p string) string { return p[strings.LastIndexAny(p, `/\`)+1:] }

// LockOptions say what to lock.
type LockOptions struct {
	Text      string `json:"text"`      // what the editor holds
	Edited    bool   `json:"edited"`    // lock Text instead of the file on disk
	Overwrite string `json:"overwrite"` // as in SaveOptions
}

// LockResult is like SaveResult: Kind is "locked", "conflict" or "gone".
type LockResult struct {
	Kind    string       `json:"kind"`
	Tab     *Tab         `json:"tab,omitempty"`
	Diff    *diff.Result `json:"diff,omitempty"`
	Token   string       `json:"token,omitempty"`
	Warning string       `json:"warning,omitempty"`
}

// LockFile locks a tab's file with a password: name.md becomes name.md.enc,
// with every copy Najm holds of it. The tab stays open and unlocked.
func (a *API) LockFile(id, password string, o LockOptions) (LockResult, error) {
	c := a.c
	c.write.Lock()
	defer c.write.Unlock()
	c.typing.Lock()
	defer c.typing.Unlock()
	t, err := c.tab(id)
	if err != nil {
		return LockResult{}, err
	}
	doc := t.file.Doc()
	fail := func(err error) (LockResult, error) {
		c.log.Add("lock_failed", doc.Path, err.Error())
		return LockResult{}, err
	}
	if doc.Encrypted {
		return LockResult{}, errors.New("this file already has a password")
	}
	if err := lock.CheckNew(password); err != nil {
		return LockResult{}, err
	}
	if err := t.file.CanWrite(); err != nil {
		return fail(err)
	}
	disk, err := t.file.OnDisk()
	if errors.Is(err, fs.ErrNotExist) {
		return LockResult{Kind: "gone"}, nil
	}
	if err != nil {
		return fail(errors.New("the file on disk can't be read, so Najm didn't lock it"))
	}
	text := disk
	if o.Edited {
		c.mu.Lock()
		f, start := t.format, t.base
		c.mu.Unlock()
		text = f.Encode(o.Text)
		sum := fsguard.Sum(disk)
		if token := hex.EncodeToString(sum[:]); sum != start && !bytes.Equal(disk, text) && token != o.Overwrite {
			d := diff.Compare(string(disk), string(text))
			return LockResult{Kind: "conflict", Diff: &d, Token: token}, nil
		}
		// If Najm is stopped before the file is locked, this is what brings
		// the text back.
		if err := c.drafts.Save(drafts.Draft{Path: doc.Path, Time: time.Now().UTC(), Base: hex.EncodeToString(sum[:]), Text: o.Text}); err != nil {
			return fail(errors.New("your unsaved text could not be kept safe first (is the disk full?), so Najm didn't lock the file"))
		}
	}
	if len(text) > open.MaxDoc {
		return fail(open.ErrTooLarge)
	}

	keys := format.NewKeyring([]byte(password))
	raw, err := keys.Encrypt(text, nil)
	if err != nil {
		keys.Close()
		return fail(err)
	}
	ch := lock.Change{
		Op: lock.OpLock, From: t.file.Beside(doc.Name), To: t.file.Beside(lock.LockedName(doc.Name)),
		Old: disk, New: raw, Check: opens(password, text), KeepOld: !bytes.Equal(text, disk),
		Convert: func(data []byte, locked bool) ([]byte, bool, error) {
			if locked {
				return data, true, nil
			}
			if bytes.Equal(data, text) {
				return raw, true, nil // the same bytes as the file, so history knows it has them
			}
			out, err := keys.Encrypt(data, nil)
			return out, true, err
		},
		Step: c.step,
	}
	if d, ok := c.drafts.Load(doc.Path); ok && !o.Edited {
		// Text from an earlier run that the user hasn't decided about.
		if d.Sealed, err = keys.Encrypt([]byte(d.Text), nil); err != nil {
			keys.Close()
			return fail(err)
		}
		d.Text, d.Path = "", ch.To.Path
		if b, err := hex.DecodeString(d.Base); err == nil && bytes.Equal(b, sumBytes(disk)) {
			d.Base = hex.EncodeToString(sumBytes(raw))
		}
		ch.Draft = &d
	}
	warning, err := c.stores().Run(ch)
	if err != nil {
		keys.Close()
		return fail(err)
	}
	ch.From.CleanTemp(time.Now())
	c.log.Add("lock_file", ch.To.Path, "")
	if err := c.become(id, t, lock.LockedName(doc.Name), keys); err != nil {
		return LockResult{}, err
	}
	v, err := c.view(id)
	return LockResult{Kind: "locked", Tab: &v, Warning: warning}, err
}

func sumBytes(b []byte) []byte { s := fsguard.Sum(b); return s[:] }

// opens returns a check that starts from the password alone, as the next
// person who opens the file will.
func opens(password string, text []byte) func([]byte) error {
	return func(raw []byte) error {
		got, _, err := format.Decrypt(raw, format.Unlock{Password: []byte(password)}, nil)
		if err != nil || !bytes.Equal(got, text) {
			return errors.New("the locked file could not be opened again with the password, so Najm left everything as it was")
		}
		return nil
	}
}

// become shows a tab's file in its new form. The caller holds c.write.
func (c *Core) become(id string, t *tab, name string, keys *format.Keyring) error {
	was := t.file.Doc().Path
	err := t.file.Switch(name, keys)
	now := t.file.Doc().Path
	c.mu.Lock()
	t.dirty, t.base, t.keep = false, t.file.Sum(), map[string]bool{}
	c.approved[now] = true // the user just agreed to change it
	c.mu.Unlock()
	c.conceal(was)
	c.reveal(t)
	c.idle.Touch(time.Now())
	if t.file.Doc().InWorkspace {
		go c.rescan()
	}
	if err != nil {
		c.log.Add("reload_failed", now, err.Error())
		return errors.New("it worked, but the file can't be shown now; open it again")
	}
	return nil
}

// UnlockResult says whether a password opened the file: Kind is "open",
// "wrong", "wait" or "damaged" (right password, but the file isn't whole;
// its earlier versions are open now).
type UnlockResult struct {
	Kind    string `json:"kind"`
	Wait    int    `json:"wait"` // seconds before the next try
	Tab     *Tab   `json:"tab,omitempty"`
	Message string `json:"message,omitempty"`
}

// Unlock opens a locked file. passwords holds what the user typed, and the
// same text in Unicode's other forms if they differ: two keyboards can send
// different bytes for one Arabic or accented letter. With remember the
// password is also tried on other locked files, until Najm locks or closes.
func (a *API) Unlock(id string, passwords []string, remember bool) (UnlockResult, error) {
	c := a.c
	c.write.Lock()
	defer c.write.Unlock()
	t, err := c.tab(id)
	if err != nil {
		return UnlockResult{}, err
	}
	doc := t.file.Doc()
	if !doc.Locked {
		v, err := c.view(id)
		return UnlockResult{Kind: "open", Tab: &v}, err
	}
	if len(passwords) == 0 || passwords[0] == "" {
		return UnlockResult{}, errors.New("type the password")
	}
	now := time.Now()
	if w := c.throttle.Wait(doc.Path, now); w > 0 {
		return UnlockResult{Kind: "wait", Wait: seconds(w)}, nil
	}
	var last error
	for i, p := range passwords {
		if i > 2 || len(p) > lock.MaxPassword {
			break
		}
		keys := format.NewKeyring([]byte(p))
		if last = c.openWith(t, keys, true); last == nil {
			c.throttle.Right(doc.Path)
			if remember {
				c.remember(keys)
			}
			return c.unlocked(id, t)
		}
		keys.Close()
		if !errors.Is(last, open.ErrWrongPassword) {
			c.log.Add("unlock_failed", doc.Path, last.Error())
			return UnlockResult{}, last
		}
	}
	if last == nil {
		return UnlockResult{}, errors.New("this password is too long")
	}
	w := c.throttle.Wrong(doc.Path, time.Now())
	c.log.Add("unlock_failed", doc.Path, "wrong password")
	return UnlockResult{Kind: "wrong", Wait: seconds(w)}, nil
}

func seconds(d time.Duration) int { return int(math.Ceil(d.Seconds())) }

// openWith tries keys on a locked file. If the file itself isn't whole, or
// (with older set) has another password by now, but keys open its newest
// earlier version, the tab gets the keys to reach those.
func (c *Core) openWith(t *tab, keys *format.Keyring, older bool) error {
	err := t.file.Unlock(keys)
	if err == nil {
		return nil
	}
	if errors.Is(err, open.ErrDamaged) {
		t.file.Hold(keys)
		return nil
	}
	if !older || (!errors.Is(err, open.ErrWrongPassword) && !errors.Is(err, open.ErrNotLocked)) {
		return err
	}
	path := t.file.Doc().Path
	for _, v := range c.history.List(path) {
		if !v.Locked {
			continue
		}
		if raw, _, rerr := c.history.Read(path, v.ID); rerr == nil {
			if _, _, derr := keys.Decrypt(raw, nil); derr == nil {
				t.file.Hold(keys)
				return nil
			}
		}
		break
	}
	if errors.Is(err, open.ErrNotLocked) && t.file.Doc().Damaged && len(c.history.List(path)) > 0 {
		return open.ErrWrongPassword // nothing but the history can tell
	}
	return err
}

func (c *Core) unlocked(id string, t *tab) (UnlockResult, error) {
	c.idle.Touch(time.Now())
	c.mu.Lock()
	t.base = t.file.Sum()
	c.mu.Unlock()
	c.reveal(t)
	v, err := c.view(id)
	res := UnlockResult{Kind: "open", Tab: &v}
	if v.Locked {
		res.Kind = "damaged"
		c.log.Add("unlock_damaged", v.Path, "")
	} else {
		c.log.Add("unlock", v.Path, "")
	}
	return res, err
}

// remember keeps a password for the other locked files. The caller holds c.write.
func (c *Core) remember(keys *format.Keyring) {
	k, err := keys.Clone()
	if err != nil {
		return
	}
	if len(c.remembered) >= maxRemembered {
		c.remembered[0].Close()
		c.remembered = c.remembered[1:]
	}
	c.remembered = append(c.remembered, k)
}

// tryRemembered opens a locked file with a password the user said to use for
// others too. The caller holds c.write.
func (c *Core) tryRemembered(id string, t *tab) {
	if !t.file.Doc().Locked || t.file.Doc().Damaged {
		return
	}
	for _, r := range c.remembered {
		k, err := r.Clone()
		if err != nil {
			continue
		}
		if c.openWith(t, k, false) == nil {
			_, _ = c.unlocked(id, t)
			return
		}
		k.Close()
	}
}

// reveal puts an open locked file's text into the search index, which is in
// memory only; conceal takes it out.
func (c *Core) reveal(t *tab) {
	d := t.file.Doc()
	if !d.Encrypted || d.Locked {
		return
	}
	sp, err := c.workspace()
	if err != nil {
		return
	}
	raw, err := t.file.OnDisk()
	if err != nil {
		return
	}
	plain, err := t.file.Plain(raw)
	if err != nil {
		return
	}
	if text, _, err := editor.Decode(plain); err == nil {
		sp.Reveal(d.Path, text)
	}
}

func (c *Core) conceal(path string) {
	if sp, err := c.workspace(); err == nil {
		sp.Conceal(path)
	}
}

// Relock closes an open locked file again. The page first hands over its
// unsaved text with Draft; that comes back after the next unlock.
func (a *API) Relock(id string) (Tab, error) {
	c := a.c
	c.write.Lock()
	defer c.write.Unlock()
	t, err := c.tab(id)
	if err != nil {
		return Tab{}, err
	}
	c.relock(t, "")
	return c.view(id)
}

// relock forgets a tab's password and text. The caller holds c.write.
func (c *Core) relock(t *tab, why string) {
	d := t.file.Doc()
	if !d.Encrypted || t.file.Keys() == nil {
		return
	}
	t.file.Lock()
	c.conceal(d.Path)
	c.mu.Lock()
	t.dirty, t.edited, t.keep = false, false, map[string]bool{}
	if why == "" && time.Now().Before(c.whyUntil) {
		why = c.why // the page answers AutoLock
	}
	c.mu.Unlock()
	c.log.Add("lock", d.Path, why)
	go debug.FreeOSMemory() // hands freed memory back to Windows, which clears it
}

// AutoLock locks every open locked file: "idle", "windows" (locked, or
// another user) or "sleep". The page gets a moment to hand over text that
// was typed just now; Najm doesn't depend on its answer.
func (c *Core) AutoLock(why string) {
	c.write.Lock()
	for _, k := range c.remembered {
		k.Close()
	}
	c.remembered = nil
	c.write.Unlock()

	open := map[string]*format.Keyring{}
	c.mu.Lock()
	for id, t := range c.tabs {
		if k := t.file.Keys(); k != nil {
			open[id] = k
		}
	}
	c.why, c.whyUntil = why, time.Now().Add(c.grace)
	grace := c.grace
	if !c.ready {
		grace = 0
	}
	c.mu.Unlock()
	if len(open) == 0 {
		return
	}
	ids := make([]string, 0, len(open))
	for id := range open {
		ids = append(ids, id)
	}
	c.emit(EventLock, AutoLocked{ids, why})
	time.AfterFunc(grace, func() {
		c.write.Lock()
		defer c.write.Unlock()
		for id, k := range open {
			t, err := c.tab(id)
			if err != nil || t.file.Keys() != k { // closed, locked, or unlocked again since
				continue
			}
			c.relock(t, why)
			if v, err := c.view(id); err == nil {
				c.emit(EventTab, v)
			}
		}
	})
}

// AutoLocked is what the page gets when Najm locks by itself.
type AutoLocked struct {
	IDs []string `json:"ids"`
	Why string   `json:"why"`
}

// watchIdle locks open files when Najm wasn't used for the chosen time.
func (c *Core) watchIdle(every time.Duration) {
	c.idle.Touch(time.Now())
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-tick.C:
			now := time.Now()
			if c.idle.Over(c.idleLimit(), now) {
				c.idle.Touch(now) // once per idle time
				c.AutoLock("idle")
			}
		}
	}
}

func (c *Core) idleLimit() time.Duration {
	if c.idleTest > 0 {
		return c.idleTest
	}
	return time.Duration(c.state.IdleMinutes()) * time.Minute
}

// Active is sent by the page while someone uses the window.
func (a *API) Active() { a.c.idle.Touch(time.Now()) }

// proven checks the current password again before it is changed or removed,
// so nobody can do that on a PC left open.
func (c *Core) proven(t *tab, password string) error {
	d := t.file.Doc()
	k := t.file.Keys()
	if k == nil || d.Locked {
		return open.ErrLocked
	}
	if w := c.throttle.Wait(d.Path, time.Now()); w > 0 {
		return fmt.Errorf("wait %d seconds before the next try", seconds(w))
	}
	if !k.Same([]byte(password)) {
		c.throttle.Wrong(d.Path, time.Now())
		c.log.Add("unlock_failed", d.Path, "wrong current password")
		return errors.New("the current password is wrong")
	}
	c.throttle.Right(d.Path)
	return nil
}

// ChangePassword locks a file, its earlier versions and its copies in the
// trash with another password.
func (a *API) ChangePassword(id, current, next string) (LockResult, error) {
	return a.c.rekey(id, current, func(t *tab, disk, text []byte) (lock.Change, *format.Keyring, error) {
		if err := lock.CheckNew(next); err != nil {
			return lock.Change{}, nil, err
		}
		if current == next {
			return lock.Change{}, nil, errors.New("the new password is the same as the current one")
		}
		old, keys := t.file.Keys(), format.NewKeyring([]byte(next))
		raw, err := keys.Encrypt(text, nil)
		here := t.file.Beside(t.file.Doc().Name)
		return lock.Change{
			Op: lock.OpPassword, From: here, To: here, Old: disk, New: raw, Check: opens(next, text),
			Convert: func(data []byte, locked bool) ([]byte, bool, error) {
				if locked {
					plain, _, err := old.Decrypt(data, nil)
					if err != nil {
						return data, true, nil // another password, or damaged: stays as it is
					}
					data = plain
				}
				if bytes.Equal(data, text) {
					return raw, true, nil
				}
				out, err := keys.Encrypt(data, nil)
				return out, true, err
			},
		}, keys, err
	})
}

// RemovePassword turns a locked file back into a plain one, with its earlier
// versions. Copies in the trash stay locked.
func (a *API) RemovePassword(id, current string) (LockResult, error) {
	return a.c.rekey(id, current, func(t *tab, disk, text []byte) (lock.Change, *format.Keyring, error) {
		old, name := t.file.Keys(), t.file.Doc().Name
		return lock.Change{
			Op: lock.OpRemove, From: t.file.Beside(name), To: t.file.Beside(lock.PlainName(name)), Old: disk, New: text,
			Check: func(raw []byte) error { return nil }, // Run compared the bytes
			Convert: func(data []byte, locked bool) ([]byte, bool, error) {
				if locked {
					if plain, _, err := old.Decrypt(data, nil); err == nil {
						return plain, false, nil
					}
				}
				return data, locked, nil
			},
		}, nil, nil
	})
}

func (c *Core) rekey(id, current string, plan func(t *tab, disk, text []byte) (lock.Change, *format.Keyring, error)) (LockResult, error) {
	c.write.Lock()
	defer c.write.Unlock()
	c.typing.Lock()
	defer c.typing.Unlock()
	t, err := c.tab(id)
	if err != nil {
		return LockResult{}, err
	}
	doc := t.file.Doc()
	if err := c.proven(t, current); err != nil {
		return LockResult{}, err
	}
	c.mu.Lock()
	dirty := t.dirty
	c.mu.Unlock()
	if _, ok := c.drafts.Load(doc.Path); ok || dirty {
		return LockResult{}, errors.New("save or discard your changes first")
	}
	fail := func(err error) (LockResult, error) {
		c.log.Add("password_failed", doc.Path, err.Error())
		return LockResult{}, err
	}
	if err := t.file.CanWrite(); err != nil {
		return fail(err)
	}
	disk, err := t.file.OnDisk()
	if err != nil {
		return fail(errors.New("the file on disk can't be read"))
	}
	text, err := t.file.Plain(disk)
	if err != nil {
		return fail(errors.New("the file on disk changed and no longer opens with this password"))
	}
	ch, keys, err := plan(t, disk, text)
	if err != nil {
		keys.Close()
		return LockResult{}, err
	}
	ch.Step = c.step
	warning, err := c.stores().Run(ch)
	if err != nil {
		keys.Close()
		return fail(err)
	}
	c.log.Add(map[string]string{lock.OpRemove: "password_removed", lock.OpPassword: "password_changed"}[ch.Op], ch.To.Path, "")
	if err := c.become(id, t, base(ch.To.Path), keys); err != nil {
		return LockResult{}, err
	}
	v, err := c.view(id)
	return LockResult{Kind: "locked", Tab: &v, Warning: warning}, err
}

// Settings are the choices that live on the Go side.
type Settings struct {
	IdleMinutes int   `json:"idleMinutes"` // 0 locks only when Windows locks or sleeps
	Choices     []int `json:"choices"`
}

// Settings returns them.
func (a *API) Settings() Settings {
	return Settings{a.c.state.IdleMinutes(), state.IdleChoices}
}

// SetIdleMinutes chooses when open locked files lock by themselves.
func (a *API) SetIdleMinutes(m int) (Settings, error) {
	if err := a.c.state.SetIdleMinutes(m); err != nil {
		return Settings{}, err
	}
	a.c.idle.Touch(time.Now())
	a.c.log.Add("setting", "", fmt.Sprintf("lock after %d idle minutes (0 = only with Windows)", m))
	return a.Settings(), nil
}

// ActivityLog returns what Najm noted in its log, newest first.
func (a *API) ActivityLog() []activity.Entry { return a.c.log.Read(2000) }
