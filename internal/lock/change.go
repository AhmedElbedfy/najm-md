package lock

import (
	"bytes"
	"encoding/hex"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/AhmedElbedfy/majarra-core/fsguard"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
	"github.com/AhmedElbedfy/najm-md/internal/drafts"
	"github.com/AhmedElbedfy/najm-md/internal/history"
	"github.com/AhmedElbedfy/najm-md/internal/open"
	"github.com/AhmedElbedfy/najm-md/internal/trash"
)

// What a change does.
const (
	OpLock     = "lock"     // notes.md becomes notes.md.enc
	OpRemove   = "remove"   // and back
	OpPassword = "password" // notes.md.enc gets another password
)

// Stores are the places that hold copies of a file. A change takes them along
// when the file is locked, so no plain copy stays behind.
type Stores struct {
	Dir     *appdata.Dir
	History *history.Store
	Drafts  *drafts.Store
	Trash   *trash.Store
	Moved   func(from, to string) // recent files and favorites
}

// journal is written before the first change and removed after the last, in
// %APPDATA%\Najm\locking. With it, a change that a crash or a power cut
// stopped is finished or undone at the next start, without the password.
//
// Until Committing is written everything can be undone: the old file is
// untouched and the new copies are beside the old ones. From then on all new
// copies are written and checked, and what is left (removing the old file,
// moving prepared copies into place, deleting old ones) can run any number
// of times.
type journal struct {
	Op          string    `json:"op"`
	Time        time.Time `json:"time"`
	From        string    `json:"from"`
	To          string    `json:"to"`
	FromSum     string    `json:"fromSum"` // SHA-256 of the bytes on disk before
	ToSum       string    `json:"toSum"`   // and after
	OldVersions []string  `json:"oldVersions,omitempty"`
	OldTrash    []string  `json:"oldTrash,omitempty"`
	NewTrash    []string  `json:"newTrash,omitempty"`
	Committing  bool      `json:"committing,omitempty"`

	id string
}

const root = "locking"

func (j *journal) file() string  { return root + "/" + j.id + ".json" }
func (j *journal) stage() string { return root + "/" + j.id }

// Change is one file about to change its form.
type Change struct {
	Op       string
	From, To open.Spot // the same spot for OpPassword
	Old, New []byte    // the bytes on disk before and after
	// Check opens what was written, starting from the password alone.
	Check func(raw []byte) error
	// Convert turns a stored copy into its new form. locked says whether it
	// is encrypted. A copy it can't open comes back as it is.
	Convert func(data []byte, locked bool) ([]byte, bool, error)
	// KeepOld adds Old to the file's history: New holds newer text.
	KeepOld bool
	// Draft is text nobody saved yet, in its new form and with the time it
	// was typed; nil if there is none or New holds it.
	Draft *drafts.Draft

	// Step is called between steps. Tests stop the change there.
	Step func(name string) error
}

// Run makes the change. After an error everything is as it was before.
// warning is for a change that worked but left something to clean up at the
// next start.
func (s *Stores) Run(c Change) (warning string, err error) {
	if s.Dir == nil {
		return "", errors.New("Najm's own folder isn't available, so it can't lock files safely") //nolint:staticcheck // a product name
	}
	s.Recover(time.Now()) // whatever an earlier change left
	step := func(name string) error {
		if c.Step != nil {
			return c.Step(name)
		}
		return nil
	}
	old, next := fsguard.Sum(c.Old), fsguard.Sum(c.New)
	j := &journal{Op: c.Op, Time: time.Now().UTC(), From: c.From.Path, To: c.To.Path, FromSum: hex.EncodeToString(old[:]), ToSum: hex.EncodeToString(next[:]), id: trash.NewID()}
	fail := func(err error) (string, error) {
		if j.Committing {
			j.Committing = false
			_ = s.Dir.WriteJSON(j.file(), j)
		}
		s.undo(j, c.From, c.To)
		return "", err
	}
	commit := func() error {
		j.Committing = true
		return s.Dir.WriteJSON(j.file(), j)
	}
	if err := s.Dir.WriteJSON(j.file(), j); err != nil {
		return "", plain(err)
	}
	if err := step("journal"); err != nil {
		return fail(err)
	}

	// 1. Prepare every stored copy in its new form.
	if err := s.Dir.Make(j.stage()); err != nil {
		return fail(plain(err))
	}
	var extra []byte
	if c.KeepOld {
		extra = c.Old
	}
	if j.OldVersions, err = s.History.Convert(c.From.Path, j.stage(), extra, c.Op != OpLock, c.Convert); err != nil {
		return fail(plain(err))
	}
	if err := step("history"); err != nil {
		return fail(err)
	}
	type pair struct {
		it   trash.Item
		data []byte
	}
	var items []pair
	for _, it := range s.Trash.List() {
		if !samePath(it.Path, c.From.Path) || c.Op == OpRemove { // files that were deleted locked stay locked
			continue
		}
		_, data, err := s.Trash.Read(it.ID)
		if err != nil {
			return fail(errors.New("an older copy of this file in Najm's trash can't be read; delete it from the trash and try again"))
		}
		out, locked, err := c.Convert(data, isLocked(it.Name))
		if err != nil {
			return fail(plain(err))
		}
		if bytes.Equal(out, data) {
			continue
		}
		j.OldTrash = append(j.OldTrash, it.ID)
		it.ID = trash.NewID()
		if locked && !isLocked(it.Name) {
			it.Name, it.Path = LockedName(it.Name), LockedName(it.Path)
		}
		j.NewTrash = append(j.NewTrash, it.ID)
		items = append(items, pair{it, out})
	}
	if err := s.Dir.WriteJSON(j.file(), j); err != nil {
		return fail(plain(err))
	}
	for _, p := range items {
		if _, err := s.Trash.Store(p.it, p.data); err != nil {
			return fail(plain(err))
		}
	}
	if c.Draft != nil {
		if err := s.Dir.WriteJSON(j.stage()+"/draft.json", c.Draft); err != nil {
			return fail(plain(err))
		}
	}
	if err := step("copies"); err != nil {
		return fail(err)
	}

	// 2. Write the new file and open it again from the disk.
	if c.Op == OpPassword {
		if err = commit(); err == nil {
			err = c.From.Replace(c.New, old)
		}
	} else {
		err = c.To.Create(c.New, c.From)
	}
	if err != nil {
		return fail(plain(err))
	}
	back, err := c.To.Read()
	if err == nil && !bytes.Equal(back, c.New) {
		err = errors.New("the new file on disk isn't what Najm wrote")
	}
	if err == nil {
		err = c.Check(back)
	}
	if err == nil {
		err = step("written")
	}
	if err != nil {
		if c.Op == OpPassword {
			if rerr := c.From.Replace(c.Old, fsguard.Sum(back)); rerr != nil {
				return "", errors.New("the file could not be checked after changing its password, nor put back; its earlier versions are still in History, under the old password")
			}
		}
		return fail(plain(err))
	}

	// 3. Remove the old file. From here on there is no way back.
	if c.Op != OpPassword {
		if !c.From.Has(old) {
			return fail(errors.New("the file changed on disk while Najm was working on it; nothing was changed, so try again"))
		}
		if err := commit(); err != nil {
			return fail(plain(err))
		}
		if err := step("committing"); err != nil {
			return fail(err)
		}
		if err := c.From.Remove(); err != nil {
			return fail(errors.New("the old file could not be removed, so Najm left everything as it was; another program may have it open"))
		}
	}
	if err := step("committed"); err != nil {
		return "", err
	}
	if err := s.finish(j, step); err != nil {
		return "Some older copies could not be replaced yet. Najm tries again the next time it starts.", nil
	}
	return "", nil
}

// finish puts the prepared copies in place and removes the old ones.
func (s *Stores) finish(j *journal, step func(string) error) error {
	draft := j.stage() + "/draft.json"
	if s.Dir.Exists(draft) {
		var d drafts.Draft
		if err := s.Dir.ReadJSON(draft, &d); err != nil {
			return err
		}
		if !s.newer(j.To, j.Time) {
			if err := s.Drafts.Save(d); err != nil {
				return err
			}
		}
		if err := s.Dir.Remove(draft); err != nil {
			return err
		}
	}
	if err := s.History.Adopt(j.stage(), j.To); err != nil {
		return err
	}
	if err := step("adopted"); err != nil {
		return err
	}
	var errs []error
	if !s.newer(j.From, j.Time) {
		errs = append(errs, s.Drafts.Remove(j.From))
	}
	errs = append(errs, s.History.Drop(j.From, j.OldVersions))
	for _, id := range j.OldTrash {
		errs = append(errs, s.Trash.Remove(id))
	}
	if s.Moved != nil && j.From != j.To {
		s.Moved(j.From, j.To)
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	if err := step("cleaned"); err != nil {
		return err
	}
	return s.close(j)
}

// newer reports unsaved text that was typed after the change began. That can
// be when finish runs again at a later start.
func (s *Stores) newer(path string, began time.Time) bool {
	d, ok := s.Drafts.Load(path)
	return ok && d.Time.After(began)
}

func (s *Stores) close(j *journal) error {
	if err := s.Dir.Clear(j.stage()); err != nil {
		return err
	}
	return s.Dir.Remove(j.file())
}

// undo removes what an unfinished change made. The old file is still there.
func (s *Stores) undo(j *journal, from, to open.Spot) {
	if j.From != j.To {
		if _, err := from.Read(); err == nil && to.Has(unhex(j.ToSum)) && to.Remove() != nil {
			return // try again at the next start
		}
	}
	for _, id := range j.NewTrash {
		_ = s.Trash.Remove(id)
	}
	_ = s.close(j)
}

func unhex(s string) (sum [32]byte) {
	if b, err := hex.DecodeString(s); err == nil && len(b) == len(sum) {
		sum = [32]byte(b)
	}
	return sum
}

// Result is what Recover did about one unfinished change.
type Result struct {
	Op       string
	From, To string
	Done     bool // finished; otherwise undone
}

// Recover finishes or undoes the changes that a crash stopped. Call it at
// start, before anything reads the stores. A change whose files are both out
// of reach (a USB stick that isn't there) waits.
func (s *Stores) Recover(now time.Time) []Result {
	var out []Result
	if s.Dir == nil {
		return nil
	}
	for _, it := range s.Dir.List(root) {
		id, ok := strings.CutSuffix(it.Name, ".json")
		if it.IsDir || !ok {
			continue
		}
		j := &journal{id: id}
		if s.Dir.ReadJSON(j.file(), j) != nil || j.From == "" || j.To == "" {
			continue
		}
		from, err := open.SpotAt(j.From)
		if err != nil {
			continue // its folder isn't there now
		}
		to, err := open.SpotAt(j.To)
		if err != nil {
			from.Close()
			continue
		}
		done, ok := j.Committing, true
		switch {
		case done && j.From == j.To:
			done = from.Has(unhex(j.ToSum)) // else it still has, or got back, other content: its old copies stay
		case done && from.Has(unhex(j.FromSum)):
			_, err := to.Read()
			if done = err == nil; done {
				ok = from.Remove() == nil
			}
		}
		if ok && done {
			ok = s.finish(j, func(string) error { return nil }) == nil
		} else if ok {
			s.undo(j, from, to)
		}
		// Nothing else saves these two names while Najm starts.
		from.CleanTemp(now.Add(time.Hour))
		to.CleanTemp(now.Add(time.Hour))
		if ok {
			out = append(out, Result{j.Op, j.From, j.To, done})
		}
		from.Close()
		to.Close()
	}
	return out
}

// LockedName is the name of a file once it is locked: notes.md.enc.
func LockedName(name string) string {
	if k, err := open.Kind(filepath.Base(name)); err == nil && k != open.LockedExt {
		return name[:len(name)-len(k)] + ".md.enc"
	}
	return name
}

// PlainName is the name of a locked file without its password: notes.md.
func PlainName(name string) string {
	if isLocked(name) {
		return name[:len(name)-len(".enc")]
	}
	return name
}

func isLocked(name string) bool {
	k, err := open.Kind(filepath.Base(name))
	return err == nil && k == open.LockedExt
}

func samePath(a, b string) bool { return appdata.Key(a) == appdata.Key(b) }

// plain turns a write error into something to act on.
func plain(err error) error {
	switch {
	case errors.Is(err, open.ErrExists):
		return errors.New("there is already a file with that name in this folder; rename one of them first")
	case errors.Is(err, fsguard.ErrChanged):
		return errors.New("the file changed on disk while Najm was working on it; nothing was changed, so try again")
	case errors.Is(err, fsguard.ErrBadName):
		return errors.New("the file's name is too long to add .enc; give it a shorter name first")
	case full(err):
		return errors.New("the disk is full, so Najm left everything as it was")
	case errors.Is(err, fs.ErrPermission):
		return errors.New("Windows didn't let Najm write here, so everything is as it was")
	}
	return err
}
