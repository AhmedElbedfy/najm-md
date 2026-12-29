package viewer

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AhmedElbedfy/majarra-core/format"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/appdata"
	"github.com/AhmedElbedfy/najm-md/internal/lock"
	"github.com/AhmedElbedfy/najm-md/internal/open"
)

const (
	secret = "Zircon-Lantern" // in every text of the locked file, never in its name
	pass   = "a made-up test sentence"
)

// place is one user's PC: a folder with documents and Najm's own folder. It
// can start Najm several times.
type place struct {
	t          *testing.T
	docs, data string
	host       *fakeHost
}

func newPlace(t *testing.T) *place {
	dir := t.TempDir()
	p := &place{t: t, docs: filepath.Join(dir, "docs"), data: filepath.Join(dir, "Najm")}
	if err := os.MkdirAll(p.docs, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p *place) start() (*Core, *API) {
	p.t.Helper()
	log, err := activity.New(filepath.Join(p.data, "logs"))
	if err != nil {
		p.t.Fatal(err)
	}
	data, err := appdata.Open(p.data)
	if err != nil {
		p.t.Fatal(err)
	}
	p.host = &fakeHost{}
	c := New(p.host, log, time.Now(), data)
	c.Begin()
	p.t.Cleanup(func() { c.CloseAll(); data.Close() })
	a := NewAPI(c)
	return c, a
}

// find lists every file that holds one of the words, anywhere.
func (p *place) find(words ...string) []string {
	var out []string
	_ = filepath.WalkDir(filepath.Dir(p.docs), func(f string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil
		}
		for _, w := range words {
			if bytes.Contains(b, []byte(w)) {
				out = append(out, f)
				break
			}
		}
		return nil
	})
	return out
}

// files is everything on disk except the log and what differs by itself.
func (p *place) files() map[string]string {
	out := map[string]string{}
	_ = filepath.WalkDir(filepath.Dir(p.docs), func(f string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && filepath.Base(filepath.Dir(f)) != "logs" && d.Name() != "state.json" {
			b, _ := os.ReadFile(f)
			out[f] = string(b)
		}
		return nil
	})
	return out
}

func unlock(t *testing.T, a *API, id, pw, want string) Tab {
	t.Helper()
	r, err := a.Unlock(id, []string{pw}, false)
	if err != nil || r.Kind != want {
		t.Fatalf("unlock: %+v %v, want %s", r, err, want)
	}
	if r.Tab == nil {
		return Tab{}
	}
	return *r.Tab
}

func versionTexts(t *testing.T, c *Core, a *API, id string) []string {
	t.Helper()
	vs, err := a.History(id)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := c.file(id)
	out := []string{}
	for _, v := range vs {
		b, err := c.version(f, v.ID)
		if err != nil {
			t.Fatalf("version %s: %v", v.ID, err)
		}
		out = append(out, string(b))
	}
	return out
}

// lived makes a file with everything v0.3 may have left behind: two earlier
// versions, a deleted copy in the trash, unsaved text and a cut temporary file.
func lived(t *testing.T, p *place) string {
	t.Helper()
	f := put(t, filepath.Join(p.docs, "vpn.md"), "# "+secret+" in the trash\n")
	c, a := p.start()
	if err := c.setSpace(p.docs); err != nil {
		t.Fatal(err)
	}
	c.rescan()
	sp, _ := c.workspace()
	if err := a.Delete(sp.Find(f)); err != nil {
		t.Fatal(err)
	}
	put(t, f, "# "+secret+" one\n")
	tab := openTab(t, c, f)
	ok[Text](t)(a.Edit(tab.ID))
	save(t, a, tab.ID, "# "+secret+" two\n", SaveOptions{}, "saved")
	if err := a.Draft(tab.ID, "# "+secret+" unsaved\n", 1); err != nil {
		t.Fatal(err)
	}
	c.CloseAll()
	put(t, filepath.Join(p.docs, ".vpn.md.tmp-0123456789abcdef"), secret+" cut")
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(filepath.Join(p.docs, ".vpn.md.tmp-0123456789abcdef"), old, old)
	put(t, filepath.Join(p.data, "drafts", ".x.json.tmp-0123456789abcdef"), secret+" cut")
	return f
}

func tabFor(t *testing.T, c *Core, path string) string {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.tabOf(path)
	if id == "" {
		t.Fatalf("%s isn't open", path)
	}
	return id
}

func TestLockTakesEveryCopyAlong(t *testing.T) {
	p := newPlace(t)
	f := lived(t, p)
	if len(p.find(secret)) < 6 {
		t.Fatalf("the test should start with plain copies everywhere, found %v", p.find(secret))
	}
	c, a := p.start()
	id := tabFor(t, c, f) // opened because of its unsaved text
	r, err := a.LockFile(id, pass, LockOptions{})
	if err != nil || r.Kind != "locked" || r.Warning != "" {
		t.Fatalf("%+v %v", r, err)
	}
	if left := p.find(secret, pass); len(left) != 0 {
		t.Fatalf("still readable in %v", left)
	}
	if !r.Tab.Encrypted || r.Tab.Locked || r.Tab.Name != "vpn.md.enc" || !strings.Contains(r.Tab.HTML, secret) || !r.Tab.Unsaved {
		t.Fatalf("%+v", r.Tab)
	}
	raw := []byte(get(t, f+".enc"))
	if text, _, err := format.Decrypt(raw, format.Unlock{Password: []byte(pass)}, nil); err != nil || string(text) != "# "+secret+" two\n" {
		t.Fatalf("Majarra would read %q %v", text, err)
	}
	if got := versionTexts(t, c, a, id); len(got) != 2 || !strings.Contains(got[0], "two") || !strings.Contains(got[1], "one") {
		t.Fatalf("versions %q", got)
	}
	txt := ok[Text](t)(a.Restore(id))
	if !strings.Contains(txt.Text, "unsaved") || txt.Moved {
		t.Fatalf("unsaved text: %+v", txt)
	}
	// Saving goes straight into the locked file.
	save(t, a, id, txt.Text+"more "+secret+"\n", SaveOptions{}, "saved")
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("a save left it readable in %v", left)
	}
	if got := versionTexts(t, c, a, id); len(got) != 3 {
		t.Fatalf("%d versions", len(got))
	}
	// Saving the same text again changes nothing.
	before := get(t, f+".enc")
	save(t, a, id, txt.Text+"more "+secret+"\n", SaveOptions{}, "saved")
	if get(t, f+".enc") != before {
		t.Error("the same text was written again")
	}

	// The copy in the trash comes back as a locked file.
	items := a.Trash()
	if len(items) != 1 || items[0].Name != "vpn.md.enc" {
		t.Fatalf("%+v", items)
	}
	back := ok[Tab](t)(a.TrashRestore(items[0].ID))
	if !back.Locked || back.Name != "vpn (2).md.enc" {
		t.Fatalf("%+v", back)
	}
	if v := unlock(t, a, back.ID, pass, "open"); !strings.Contains(v.HTML, "in the trash") {
		t.Fatalf("%+v", v)
	}
	if left := p.find(secret, pass); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
}

func TestLockForgetsAndUnlockBringsBack(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+"\n")
	c, a := p.start()
	if err := c.setSpace(p.docs); err != nil {
		t.Fatal(err)
	}
	c.rescan()
	id := openTab(t, c, f).ID
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	c.rescan()
	hits := func() int { return len(ok[[]int](t)(countHits(a))) }
	if hits() != 1 {
		t.Error("search should find an open locked file")
	}
	ok[Text](t)(a.Edit(id))
	if err := a.Draft(id, "typed "+secret, 1); err != nil {
		t.Fatal(err)
	}
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("typing left it readable in %v", left)
	}
	v := ok[Tab](t)(a.Relock(id))
	if !v.Locked || v.HTML != "" || len(v.Headings) != 0 || v.Title != "a" || !v.Unsaved {
		t.Fatalf("%+v", v)
	}
	if hits() != 0 {
		t.Error("search still finds a locked file's text")
	}
	c.rescan()
	if hits() != 0 {
		t.Error("search finds it after a rescan")
	}
	for name, err := range map[string]error{
		"edit": second(a.Edit(id)), "restore": second(a.Restore(id)), "draft": a.Draft(id, "x", 1), "save": second(a.Save(id, "x", SaveOptions{})),
		"change": second(a.ChangePassword(id, pass, "another long one")), "remove": second(a.RemovePassword(id, pass)),
		"copy": second(a.SaveToWorkspace(id, "x", true, false)),
	} {
		if !errors.Is(err, open.ErrLocked) {
			t.Errorf("%s on a locked file: %v", name, err)
		}
	}
	vs, _ := a.History(id)
	if len(vs) > 0 {
		if _, err := a.HistoryDiff(id, vs[0].ID); err == nil {
			t.Error("a version was shown while locked")
		}
	}

	// Wrong passwords wait longer each time, and a try too early isn't checked.
	r := ok[UnlockResult](t)(a.Unlock(id, []string{"Hollow-Ember"}, false))
	if r.Kind != "wrong" || r.Wait != 1 {
		t.Fatalf("%+v", r)
	}
	if r = ok[UnlockResult](t)(a.Unlock(id, []string{pass}, false)); r.Kind != "wait" {
		t.Fatalf("no wait: %+v", r)
	}
	time.Sleep(1100 * time.Millisecond)
	if r = ok[UnlockResult](t)(a.Unlock(id, []string{"wrong again"}, false)); r.Kind != "wrong" || r.Wait != 2 {
		t.Fatalf("%+v", r)
	}
	time.Sleep(2100 * time.Millisecond)
	// The page also sends the text in Unicode's other forms.
	if r = ok[UnlockResult](t)(a.Unlock(id, []string{"not it", pass}, false)); r.Kind != "open" {
		t.Fatalf("%+v", r)
	}
	if e := ok[Text](t)(a.Restore(id)); e.Text != "typed "+secret {
		t.Fatalf("%+v", e)
	}
	if hits() != 1 {
		t.Error("search should find it again")
	}
	if err := a.Rename(nodeOf(c, f+".enc"), "b"); err != nil {
		t.Fatal(err)
	}
	if hits() != 1 {
		t.Error("search lost it after a rename")
	}
	a.Close(id)
	if hits() != 0 {
		t.Error("search still finds the text after the tab closed")
	}
	log, _ := filepath.Glob(filepath.Join(p.data, "logs", "*"))
	all := get(t, log[0])
	for _, bad := range []string{secret, strings.ToLower(secret), pass, "Hollow-Ember", "wrong again"} {
		if strings.Contains(all, bad) {
			t.Errorf("the log holds %q", bad)
		}
	}
	for _, want := range []string{"lock_file", `"lock"`, "unlock_failed", `"unlock"`} {
		if !strings.Contains(all, want) {
			t.Errorf("the log misses %s", want)
		}
	}
	if es := a.ActivityLog(); len(es) < 5 || es[0].Time.Before(es[len(es)-1].Time) {
		t.Errorf("%d log entries, or not newest first", len(es))
	}
}

func countHits(a *API) ([]int, error) {
	h, err := a.Search("zircon-lantern")
	return make([]int, len(h)), err
}

func nodeOf(c *Core, path string) string { sp, _ := c.workspace(); return sp.Find(path) }

func second[T any](_ T, err error) error { return err }

func TestLockWithUnsavedSecret(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# Plain start\r\n")
	c, a := p.start()
	id := openTab(t, c, f).ID
	ok[Text](t)(a.Edit(id))
	text := "# Plain start\nset psksecret " + secret + "-42\n"
	if err := a.Draft(id, text, 1); err != nil {
		t.Fatal(err)
	}
	save(t, a, id, text, SaveOptions{Confirmed: true}, "secrets")
	r := ok[LockResult](t)(a.LockFile(id, pass, LockOptions{Text: text, Edited: true}))
	if r.Kind != "locked" || r.Tab.Unsaved {
		t.Fatalf("%+v", r)
	}
	if left := p.find(secret, "Plain start"); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
	if got := versionTexts(t, c, a, id); len(got) != 1 || got[0] != "# Plain start\r\n" {
		t.Fatalf("the text it replaced: %q", got)
	}
	if text, _, err := format.Decrypt([]byte(get(t, f+".enc")), format.Unlock{Password: []byte(pass)}, nil); err != nil || string(text) != "# Plain start\r\nset psksecret "+secret+"-42\r\n" {
		t.Fatalf("%q %v", text, err)
	}
	// Secrets are fine in a locked file.
	save(t, a, id, text+"password: "+secret+"\n", SaveOptions{}, "saved")
}

// Words typed while the file is being locked arrive in the middle of it. They
// must be kept, and must not reach the disk readable.
func TestTextTypedWhileLocking(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "start\n")
	c, a := p.start()
	id := openTab(t, c, f).ID
	ok[Text](t)(a.Edit(id))
	typed := make(chan error, 1)
	sent := false
	c.step = func(string) error {
		if !sent {
			sent = true
			go func() { typed <- a.Draft(id, "start\n"+secret+"\n", 5) }()
			time.Sleep(20 * time.Millisecond)
		}
		return nil
	}
	if r := ok[LockResult](t)(a.LockFile(id, pass, LockOptions{})); r.Kind != "locked" {
		t.Fatalf("%+v", r)
	}
	if err := <-typed; err != nil {
		t.Fatal(err)
	}
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
	if r := ok[Text](t)(a.Restore(id)); r.Text != "start\n"+secret+"\n" || r.Moved {
		t.Fatalf("%+v", r)
	}
}

func TestLockRefuses(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "one\n")
	c, a := p.start()
	id := openTab(t, c, f).ID
	for _, bad := range []string{"", "short", "سبعةحر", strings.Repeat("x", 1025), "bad\xff\xfebytes"} {
		if _, err := a.LockFile(id, bad, LockOptions{}); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	other := put(t, f+".enc", "someone else's")
	before := p.files()
	if _, err := a.LockFile(id, pass, LockOptions{}); err == nil || !strings.Contains(err.Error(), "already a file") {
		t.Fatalf("%v", err)
	}
	if diff := changed(before, p.files()); diff != "" || get(t, other) != "someone else's" {
		t.Fatal(diff)
	}
	os.Remove(other)
	// The file changes on disk while the user types: show it first.
	ok[Text](t)(a.Edit(id))
	put(t, f, "theirs\n")
	r := ok[LockResult](t)(a.LockFile(id, pass, LockOptions{Text: "mine\n", Edited: true}))
	if r.Kind != "conflict" || r.Diff == nil || get(t, f) != "theirs\n" {
		t.Fatalf("%+v", r)
	}
	r = ok[LockResult](t)(a.LockFile(id, pass, LockOptions{Text: "mine\n", Edited: true, Overwrite: r.Token}))
	if r.Kind != "locked" || versionTexts(t, c, a, id)[0] != "theirs\n" {
		t.Fatalf("%+v", r)
	}
	if _, err := a.LockFile(id, pass, LockOptions{}); err == nil {
		t.Error("locked twice")
	}
}

func changed(a, b map[string]string) string {
	for f, x := range a {
		if y, ok := b[f]; !ok {
			return "gone: " + f
		} else if x != y {
			return "changed: " + f
		}
	}
	for f := range b {
		if _, ok := a[f]; !ok {
			return "new: " + f
		}
	}
	return ""
}

func TestPasswordsOfEveryKind(t *testing.T) {
	for _, pw := range []string{"كلمة سر طويلة للتجربة", strings.Repeat("long password ", 73), "  spaces around  ", "émigré🔑 mixed عربي", `quotes " and \ slash`} {
		p := newPlace(t)
		f := put(t, filepath.Join(p.docs, "ملاحظات.md"), "# "+secret+" ملاحظات\n")
		c, a := p.start()
		id := openTab(t, c, f).ID
		ok[LockResult](t)(a.LockFile(id, pw, LockOptions{}))
		c.CloseAll()
		c, a = p.start()
		tab := openTab(t, c, f+".enc")
		if v := unlock(t, a, tab.ID, pw, "open"); !strings.Contains(v.HTML, "ملاحظات") {
			t.Errorf("%q", pw)
		}
	}
}

func TestChangeAndRemovePassword(t *testing.T) {
	const next = "another made-up sentence"
	p := newPlace(t)
	f := lived(t, p)
	c, a := p.start()
	id := tabFor(t, c, f)
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	if _, err := a.ChangePassword(id, pass, next); err == nil {
		t.Fatal("changed with unsaved text waiting")
	}
	if err := a.Discard(id); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ChangePassword(id, "not the password", next); err == nil {
		t.Fatal("changed without the current password")
	}
	c.throttle.Right(f + ".enc")
	if _, err := a.ChangePassword(id, pass, "short"); err == nil {
		t.Fatal("a short one was accepted")
	}
	r := ok[LockResult](t)(a.ChangePassword(id, pass, next))
	if r.Warning != "" || !strings.Contains(r.Tab.HTML, "two") {
		t.Fatalf("%+v", r)
	}
	if got := versionTexts(t, c, a, id); len(got) != 2 {
		t.Fatalf("%q", got)
	}
	// The old password opens nothing any more: not the file, not a copy.
	n := 0
	for name, body := range p.files() {
		if !strings.HasPrefix(body, format.Magic) {
			continue
		}
		n++
		if _, _, err := format.Decrypt([]byte(body), format.Unlock{Password: []byte(pass)}, nil); err == nil {
			t.Errorf("%s still opens with the old password", name)
		}
		if _, _, err := format.Decrypt([]byte(body), format.Unlock{Password: []byte(next)}, nil); err != nil {
			t.Errorf("%s doesn't open with the new one: %v", name, err)
		}
	}
	if n != 4 { // the file, two versions, one in the trash
		t.Errorf("%d locked copies", n)
	}

	r = ok[LockResult](t)(a.RemovePassword(id, next))
	if r.Tab.Encrypted || r.Tab.Name != "vpn.md" || get(t, f) != "# "+secret+" two\n" {
		t.Fatalf("%+v", r.Tab)
	}
	if _, err := os.Stat(f + ".enc"); !errors.Is(err, fs.ErrNotExist) {
		t.Error("the locked file is still there")
	}
	if got := versionTexts(t, c, a, id); len(got) != 2 {
		t.Fatalf("%q", got)
	}
	ok[Text](t)(a.Edit(id))
	save(t, a, id, "# after\n", SaveOptions{}, "saved")
}

// steps are where a change can be stopped.
var steps = []string{"journal", "history", "copies", "written", "committing", "committed", "adopted", "cleaned"}

// An error at any step before the point of no return leaves everything as it was.
func TestFailedLockChangesNothing(t *testing.T) {
	for _, at := range steps[:5] {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			p := newPlace(t)
			f := lived(t, p)
			c, a := p.start()
			before := p.files()
			c.step = func(s string) error {
				if s == at {
					return errors.New("stopped by the test")
				}
				return nil
			}
			id := tabFor(t, c, f)
			if _, err := a.LockFile(id, pass, LockOptions{}); err == nil {
				t.Fatal("no error")
			}
			if d := changed(before, p.files()); d != "" {
				t.Fatal(d)
			}
			c.step = nil
			ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
			if left := p.find(secret); len(left) != 0 {
				t.Fatalf("readable in %v", left)
			}
		})
	}
}

type crash struct{}

// crashAt runs f and stops it dead at a step, like a power cut.
func crashAt(c *Core, at string, f func()) (crashed bool) {
	c.step = func(s string) error {
		if s == at {
			panic(crash{})
		}
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(crash); !ok {
				panic(r)
			}
			crashed = true
		}
	}()
	f()
	return false
}

// After a crash at any step the next start finds the file either as it was
// or completely changed, with every earlier version and the unsaved text.
func TestCrashWhileLocking(t *testing.T) {
	for _, edited := range []bool{false, true} {
		for _, at := range steps {
			t.Run(fmt.Sprintf("%s/edited=%v", at, edited), func(t *testing.T) {
				t.Parallel()
				p := newPlace(t)
				f := lived(t, p)
				c, a := p.start()
				id := tabFor(t, c, f)
				o := LockOptions{}
				if edited {
					ok[Text](t)(a.Restore(id))
					o = LockOptions{Text: "# " + secret + " newest\n", Edited: true}
				}
				if !crashAt(c, at, func() { _, _ = a.LockFile(id, pass, o) }) {
					t.Fatal("it didn't get there")
				}
				c.data.Close()

				c, a = p.start()
				want, versions, unsaved := "two", 2, "unsaved"
				if edited {
					unsaved = "newest"
				}
				if _, err := os.Stat(f); err == nil {
					// Undone: nothing locked stays behind, and it can be locked now.
					if _, err := os.Stat(f + ".enc"); err == nil {
						t.Fatal("both files are there")
					}
					id = tabFor(t, c, f)
				} else {
					if left := p.find(secret); len(left) != 0 {
						t.Fatalf("finished, but readable in %v", left)
					}
					if edited {
						want, unsaved = "newest", ""
					}
					id = openTab(t, c, f+".enc").ID
					unlock(t, a, id, pass, "open")
				}
				v, _ := c.view(id)
				if !strings.Contains(v.HTML, want) {
					t.Errorf("text %q, want %s", v.HTML, want)
				}
				if got := versionTexts(t, c, a, id); len(got) != versions {
					t.Errorf("versions %q", got)
				}
				if v.Unsaved != (unsaved != "") {
					t.Errorf("unsaved text: %v", v.Unsaved)
				} else if v.Unsaved {
					if e := ok[Text](t)(a.Restore(id)); !strings.Contains(e.Text, unsaved) {
						t.Errorf("unsaved text %q", e.Text)
					}
				}
				if len(a.Trash()) != 1 {
					t.Errorf("trash: %+v", a.Trash())
				}
				if left, _ := os.ReadDir(filepath.Join(p.data, "locking")); len(left) != 0 {
					t.Errorf("the journal is still there: %v", left)
				}
			})
		}
	}
}

func TestCrashWhileChangingOrRemoving(t *testing.T) {
	const next = "another made-up sentence"
	for _, op := range []string{lock.OpPassword, lock.OpRemove} {
		for _, at := range steps {
			if op == lock.OpPassword && at == "committing" {
				continue // it has no such step
			}
			t.Run(op+"/"+at, func(t *testing.T) {
				t.Parallel()
				p := newPlace(t)
				f := lived(t, p)
				c, a := p.start()
				id := tabFor(t, c, f)
				ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
				if err := a.Discard(id); err != nil {
					t.Fatal(err)
				}
				if !crashAt(c, at, func() {
					if op == lock.OpPassword {
						_, _ = a.ChangePassword(id, pass, next)
					} else {
						_, _ = a.RemovePassword(id, pass)
					}
				}) {
					t.Fatal("it didn't get there")
				}
				c.data.Close()
				c, a = p.start()
				raw, err := os.ReadFile(f + ".enc")
				plain, perr := os.ReadFile(f)
				if (err == nil) == (perr == nil) {
					t.Fatalf("exactly one form should be there: %v %v", err, perr)
				}
				if perr == nil {
					if string(plain) != "# "+secret+" two\n" {
						t.Fatalf("%q", plain)
					}
					id = openTab(t, c, f).ID
				} else {
					pw := pass
					if _, _, err := format.Decrypt(raw, format.Unlock{Password: []byte(next)}, nil); err == nil {
						pw = next
					}
					if op == lock.OpRemove && len(p.find(secret)) != 0 {
						t.Errorf("undone, but readable in %v", p.find(secret))
					}
					id = openTab(t, c, f+".enc").ID
					unlock(t, a, id, pw, "open")
				}
				if got := versionTexts(t, c, a, id); len(got) != 2 || !strings.Contains(got[0], "two") {
					t.Errorf("versions %q", got)
				}
				if left, _ := os.ReadDir(filepath.Join(p.data, "locking")); len(left) != 0 {
					t.Errorf("the journal is still there: %v", left)
				}
			})
		}
	}
}

// A new file under the old name appears between a crash and the next start
// (a sync tool, another editor). Neither it nor the locked file may go.
func TestCrashThenTheOldNameComesBack(t *testing.T) {
	p := newPlace(t)
	f := lived(t, p)
	c, a := p.start()
	id := tabFor(t, c, f)
	crashAt(c, "committed", func() { _, _ = a.LockFile(id, pass, LockOptions{}) })
	c.data.Close()
	put(t, f, "# A different file\n")
	c, a = p.start()
	if get(t, f) != "# A different file\n" {
		t.Fatal("the new file was touched")
	}
	id = openTab(t, c, f+".enc").ID
	if v := unlock(t, a, id, pass, "open"); !strings.Contains(v.HTML, "two") || len(versionTexts(t, c, a, id)) != 2 {
		t.Fatalf("%+v", v)
	}
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
}

// Kills a real process again and again while it locks, changes and removes a
// password. The text must always be there, in exactly one good form.
func TestKilledWhileLocking(t *testing.T) {
	const next = "another made-up sentence"
	text := "# " + secret + "\n" + strings.Repeat("one more line of text\n", 20000)
	if dir := os.Getenv("NAJM_LOCK_DIR"); dir != "" {
		p := &place{t: t, docs: filepath.Join(dir, "docs"), data: filepath.Join(dir, "Najm")}
		c, a := p.start()
		f := filepath.Join(p.docs, "a.md")
		if _, err := os.Stat(f); err != nil {
			f += ".enc"
		}
		id := openTab(t, c, f).ID
		if v, _ := c.view(id); v.Locked {
			for _, pw := range []string{pass, next} {
				c.throttle.Right(f)
				if r, _ := a.Unlock(id, []string{pw}, false); r.Kind == "open" {
					if _, err := a.RemovePassword(id, pw); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
		}
		put(t, filepath.Join(dir, "ready"), "")
		for {
			if _, err := a.LockFile(id, pass, LockOptions{}); err != nil {
				t.Fatal(err)
			}
			if _, err := a.ChangePassword(id, pass, next); err != nil {
				t.Fatal(err)
			}
			if _, err := a.RemovePassword(id, next); err != nil {
				t.Fatal(err)
			}
		}
	}
	p := newPlace(t)
	dir := filepath.Dir(p.docs)
	f := put(t, filepath.Join(p.docs, "a.md"), text)
	// Kill at every part of the cycle, however slow this computer is. A new
	// process is up to twice as slow as this one, which already has the memory
	// that making a key takes, so the kills spread over two cycles.
	probe := newPlace(t)
	put(t, filepath.Join(probe.docs, "a.md"), text)
	c, a := probe.start()
	id := openTab(t, c, filepath.Join(probe.docs, "a.md")).ID
	begin := time.Now()
	_, err1 := a.LockFile(id, pass, LockOptions{})
	_, err2 := a.ChangePassword(id, pass, next)
	_, err3 := a.RemovePassword(id, next)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	cycle := time.Since(begin)
	c.CloseAll()

	const rounds = 20
	seen := map[string]int{}
	unfinished := 0
	for i := 0; i < rounds; i++ {
		os.Remove(filepath.Join(dir, "ready"))
		cmd := exec.Command(os.Args[0], "-test.run=^TestKilledWhileLocking$")
		cmd.Env = append(os.Environ(), "NAJM_LOCK_DIR="+dir)
		var said bytes.Buffer
		cmd.Stdout = &said
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for until := time.Now().Add(30 * time.Second); ; time.Sleep(2 * time.Millisecond) {
			if _, err := os.Stat(filepath.Join(dir, "ready")); err == nil {
				break
			}
			if time.Now().After(until) {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				t.Fatalf("round %d: the other process never started: %s", i, said.String())
			}
		}
		time.Sleep(2 * cycle * time.Duration(i) / rounds)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if js, _ := filepath.Glob(filepath.Join(p.data, "locking", "*.json")); len(js) > 0 {
			unfinished++
		}
		data, err := appdata.Open(p.data)
		if err != nil {
			t.Fatal(err)
		}
		c := New(&fakeHost{}, nil, time.Now(), data)
		c.recoverChanges()
		c.CloseAll()
		data.Close()
		good := 0
		if b, err := os.ReadFile(f); err == nil && string(b) == text {
			good++
			seen["plain"]++
		}
		if b, err := os.ReadFile(f + ".enc"); err == nil {
			for _, pw := range []string{pass, next} {
				if got, _, err := format.Decrypt(b, format.Unlock{Password: []byte(pw)}, nil); err == nil && string(got) == text {
					good++
					seen[pw]++
				}
			}
			if len(p.find(secret)) != 0 {
				t.Fatalf("round %d: locked, but readable in %v", i, p.find(secret))
			}
		}
		if good != 1 {
			t.Fatalf("round %d: %d good copies", i, good)
		}
	}
	t.Logf("%d kills, %d in the middle of a change; found %v", rounds, unfinished, seen)
	if len(seen) < 2 || unfinished == 0 {
		t.Error("it was never stopped in the middle, so this proved nothing")
	}
}

func TestDamagedLockedFile(t *testing.T) {
	for name, damage := range map[string]func(b []byte) []byte{
		"text":   func(b []byte) []byte { b[len(b)-3] ^= 1; return b },
		"cut":    func(b []byte) []byte { return b[:len(b)-5] },
		"key":    func(b []byte) []byte { b[60] ^= 1; return b },
		"header": func(b []byte) []byte { b[0] = 'X'; return b },
		"empty":  func([]byte) []byte { return []byte{} },
		"zeros":  func(b []byte) []byte { return make([]byte, len(b)) }, // what a power cut can leave on some disks
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPlace(t)
			f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+" first\n")
			c, a := p.start()
			id := openTab(t, c, f).ID
			ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
			save(t, a, id, "# "+secret+" second\n", SaveOptions{}, "saved")
			c.CloseAll()
			bad := damage([]byte(get(t, f+".enc")))
			put(t, f+".enc", string(bad))

			c, a = p.start()
			id = openTab(t, c, f+".enc").ID
			if r := ok[UnlockResult](t)(a.Unlock(id, []string{"wrong password"}, false)); r.Kind != "wrong" {
				t.Fatalf("%+v", r)
			}
			c.throttle.Right(f + ".enc")
			v := unlock(t, a, id, pass, "damaged")
			if !v.Locked || !v.Held || !v.Damaged || v.HTML != "" {
				t.Fatalf("%+v", v)
			}
			vs := ok[[]int](t)(versions(a, id))
			if len(vs) != 2 {
				t.Fatalf("%d versions", len(vs))
			}
			list, _ := a.History(id)
			if d, err := a.HistoryDiff(id, list[0].ID); err != nil || d.Added == 0 {
				t.Fatalf("%+v %v", d, err)
			}
			r := ok[SaveResult](t)(a.HistoryRestore(id, list[0].ID))
			if r.Kind != "saved" || r.Tab.Locked || !strings.Contains(r.Tab.HTML, "second") {
				t.Fatalf("%+v", r)
			}
			items := a.Trash()
			if len(items) != 1 {
				t.Fatalf("the damaged file should be in the trash: %+v", items)
			}
			if _, b, _ := c.trash.Read(items[0].ID); !bytes.Equal(b, bad) {
				t.Error("the trash holds something else")
			}
			if left := p.find(secret); len(left) != 0 {
				t.Fatalf("readable in %v", left)
			}
		})
	}
	// Without earlier versions there is nothing to offer.
	p := newPlace(t)
	put(t, filepath.Join(p.docs, "x.md.enc"), "not a locked file")
	c, _ := p.start()
	if _, err := c.openOne(filepath.Join(p.docs, "x.md.enc"), "test"); !errors.Is(err, open.ErrNotLocked) {
		t.Errorf("%v", err)
	}
}

func TestAutoLockKeepsUnsavedText(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+"\n")
	g := put(t, filepath.Join(p.docs, "plain.md"), "# Plain\n")
	c, a := p.start()
	a.Ready()
	id, plain := openTab(t, c, f).ID, openTab(t, c, g).ID
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	ok[Text](t)(a.Edit(id))
	if err := a.Draft(id, "typed "+secret, 1); err != nil {
		t.Fatal(err)
	}

	// The page is stuck: Najm locks by itself.
	c.grace = 50 * time.Millisecond
	c.AutoLock("windows")
	if p.host.count(EventLock) != 1 {
		t.Error("the page wasn't told")
	}
	if v, _ := c.view(id); v.Locked {
		t.Error("the page got no time to hand over its text")
	}
	wait(t, "the lock", func() bool { v, _ := c.view(id); return v.Locked })
	wait(t, "the page being told that it is locked", func() bool { return p.host.count(EventTab) > 0 })
	if v, _ := c.view(plain); v.Locked || v.HTML == "" {
		t.Error("a plain file was touched")
	}
	unlock(t, a, id, pass, "open")
	if e := ok[Text](t)(a.Restore(id)); e.Text != "typed "+secret {
		t.Fatalf("%+v", e)
	}

	// The page answers, and the user unlocks again before the time is up.
	c.grace = 300 * time.Millisecond
	c.AutoLock("sleep")
	if err := a.Draft(id, "typed to the end "+secret, 1); err != nil {
		t.Fatal(err)
	}
	ok[Tab](t)(a.Relock(id))
	unlock(t, a, id, pass, "open")
	time.Sleep(500 * time.Millisecond)
	if v, _ := c.view(id); v.Locked {
		t.Error("the old countdown locked a file that was unlocked since")
	}
	if e := ok[Text](t)(a.Restore(id)); e.Text != "typed to the end "+secret {
		t.Fatalf("%+v", e)
	}
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
}

func wait(t *testing.T, what string, f func() bool) {
	t.Helper()
	for until := time.Now().Add(10 * time.Second); !f(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(until) {
			t.Fatalf("%s never came", what)
		}
	}
}

func TestIdleLock(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+"\n")
	c, a := p.start()
	id := openTab(t, c, f).ID
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	if a.Settings().IdleMinutes != 5 {
		t.Errorf("default %d", a.Settings().IdleMinutes)
	}
	if _, err := a.SetIdleMinutes(7); err == nil {
		t.Error("a time that isn't offered was accepted")
	}
	c.idleTest = 400 * time.Millisecond
	go c.watchIdle(20 * time.Millisecond)
	for i := 0; i < 8; i++ { // someone keeps using it
		time.Sleep(100 * time.Millisecond)
		a.Active()
	}
	if v, _ := c.view(id); v.Locked {
		t.Fatal("locked while in use")
	}
	wait(t, "the idle lock", func() bool { v, _ := c.view(id); return v.Locked })
	c.CloseAll()

	c, a = p.start()
	ok[Settings](t)(a.SetIdleMinutes(0))
	c.CloseAll()
	if _, a = p.start(); a.Settings().IdleMinutes != 0 {
		t.Error("the choice wasn't kept")
	}
}

func TestRememberedPassword(t *testing.T) {
	p := newPlace(t)
	c, a := p.start()
	var enc []string
	for _, n := range []string{"a.md", "b.md", "c.md"} {
		f := put(t, filepath.Join(p.docs, n), "# "+secret+"\n")
		id := openTab(t, c, f).ID
		pw := pass
		if n == "c.md" {
			pw = "quite another one"
		}
		ok[LockResult](t)(a.LockFile(id, pw, LockOptions{}))
		a.Close(id)
		enc = append(enc, f+".enc")
	}
	id := openTab(t, c, enc[0]).ID
	if r := ok[UnlockResult](t)(a.Unlock(id, []string{pass}, true)); r.Kind != "open" {
		t.Fatalf("%+v", r)
	}
	if openTab(t, c, enc[1]).Locked || !openTab(t, c, enc[2]).Locked {
		t.Error("the remembered password should open b and not c")
	}
	c.AutoLock("idle") // the page isn't there, so at once
	wait(t, "the lock", func() bool { v, _ := c.view(id); return v.Locked })
	a.Close(tabFor(t, c, enc[1]))
	if !openTab(t, c, enc[1]).Locked {
		t.Error("the password was still remembered after Najm locked")
	}
}

func TestLockedFileChangedElsewhere(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+"\n")
	c, a := p.start()
	if err := c.setSpace(p.docs); err != nil {
		t.Fatal(err)
	}
	id := openTab(t, c, f).ID
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	other := func(pw, text string) {
		b, err := format.Encrypt([]byte(text), format.Lock{Password: []byte(pw)}, nil)
		if err != nil {
			t.Fatal(err)
		}
		put(t, f+".enc", string(b))
	}
	// Majarra saved it with the same password: compare, as with plain files.
	ok[Text](t)(a.Edit(id))
	other(pass, "theirs\n")
	r := save(t, a, id, "mine\n", SaveOptions{}, "conflict")
	if r.Diff.Added != 1 || r.Diff.Removed != 1 {
		t.Fatalf("%+v", r.Diff)
	}
	save(t, a, id, "mine\n", SaveOptions{Overwrite: r.Token}, "saved")
	if v := ok[Tab](t)(a.Reload(id)); !strings.Contains(v.HTML, "mine") {
		t.Fatalf("%+v", v)
	}
	// Someone gave it another password: never replaced, and the text can go elsewhere.
	other("someone else's password", "hidden\n")
	theirs := get(t, f+".enc")
	if _, err := a.Save(id, "mine again\n", SaveOptions{}); err == nil || get(t, f+".enc") != theirs {
		t.Fatalf("%v", err)
	}
	cp := ok[SaveResult](t)(a.SaveToWorkspace(id, "mine again\n", true, false))
	if cp.Tab.Name != "a (2).md.enc" || cp.Tab.Locked || !strings.Contains(cp.Tab.HTML, "mine again") {
		t.Fatalf("%+v", cp.Tab)
	}
	if v := ok[Tab](t)(a.Reload(id)); !v.Locked || v.HTML != "" {
		t.Fatalf("%+v", v)
	}
	unlock(t, a, id, "someone else's password", "open")
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
}

func TestUnsavedTextOfALockedFileThatIsGone(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+"\n")
	c, a := p.start()
	id := openTab(t, c, f).ID
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	if err := a.Draft(id, "last words "+secret, 1); err != nil {
		t.Fatal(err)
	}
	c.CloseAll()
	os.Remove(f + ".enc")
	c, a = p.start()
	if err := c.setSpace(p.docs); err != nil {
		t.Fatal(err)
	}
	items := a.Trash()
	if len(items) != 1 || !items[0].Unsaved {
		t.Fatalf("%+v", items)
	}
	tab := ok[Tab](t)(a.TrashRestore(items[0].ID))
	if v := unlock(t, a, tab.ID, pass, "open"); !strings.Contains(v.HTML, "last words") {
		t.Fatalf("%+v", v)
	}
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
}

// When Najm's own folder can't be written, a locked file's unsaved text
// survives a lock in memory, encrypted.
func TestAutoLockWithAFullDisk(t *testing.T) {
	p := newPlace(t)
	f := put(t, filepath.Join(p.docs, "a.md"), "# "+secret+"\n")
	c, a := p.start()
	id := openTab(t, c, f).ID
	ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
	drafts := filepath.Join(p.data, "drafts")
	os.RemoveAll(drafts)
	put(t, drafts, "in the way") // a file where the folder should be
	if err := a.Draft(id, "typed "+secret, 1); err == nil {
		t.Fatal("the page must hear that it couldn't be kept on disk")
	}
	ok[Tab](t)(a.Relock(id))
	unlock(t, a, id, pass, "open")
	if e := ok[Text](t)(a.Restore(id)); e.Text != "typed "+secret {
		t.Fatalf("%+v", e)
	}
	os.Remove(drafts)
	c.CloseAll() // tries once more
	c, _ = p.start()
	if v, _ := c.view(tabFor(t, c, f+".enc")); !v.Unsaved {
		t.Error("the text wasn't written when there was room again")
	}
}
