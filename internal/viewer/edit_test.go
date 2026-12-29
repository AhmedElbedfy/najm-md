package viewer

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

func put(t *testing.T, p, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func get(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ok fails the test on an error and returns the value.
func ok[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func openTab(t *testing.T, c *Core, p string) Tab {
	t.Helper()
	tabs := c.OpenPaths([]string{p}, "argument")
	if len(tabs) != 1 {
		t.Fatalf("%s did not open", p)
	}
	return tabs[0]
}

func save(t *testing.T, a *API, id, text string, o SaveOptions, want string) SaveResult {
	t.Helper()
	r, err := a.Save(id, text, o)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if r.Kind != want {
		t.Fatalf("save said %q, want %q (%+v)", r.Kind, want, r)
	}
	return r
}

func TestEditAndSaveKeepsLineEndings(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "win.md"), "# One\r\n\r\ntext\r\n")
	tab := openTab(t, c, p)
	e := ok[Text](t)(a.Edit(tab.ID))
	if e.Text != "# One\n\ntext\n" || !e.CRLF {
		t.Fatalf("%+v", e)
	}
	// A file outside a workspace is changed only after the user agrees, once.
	save(t, a, tab.ID, "# Two\n\ntext\n", SaveOptions{}, "confirm")
	if get(t, p) != "# One\r\n\r\ntext\r\n" {
		t.Fatal("written before the user agreed")
	}
	r := save(t, a, tab.ID, "# Two\n\ntext\n", SaveOptions{Confirmed: true}, "saved")
	if get(t, p) != "# Two\r\n\r\ntext\r\n" || r.Tab.Title != "Two" || !strings.Contains(r.Tab.HTML, "Two") {
		t.Fatalf("%q %+v", get(t, p), r.Tab)
	}
	save(t, a, tab.ID, "# Three\n", SaveOptions{}, "saved")
	vs := ok[[]int](t)(versions(a, tab.ID))
	if len(vs) != 3 { // the original, and both saves
		t.Fatalf("%d versions", len(vs))
	}
}

func versions(a *API, id string) ([]int, error) {
	vs, err := a.History(id)
	out := make([]int, len(vs))
	return out, err
}

func TestConflictShowsDiffAndReplacesOnlyWhatWasSeen(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "a.md"), "one\ntwo\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))

	put(t, p, "one\ntheirs\n")
	r := save(t, a, tab.ID, "one\nmine\n", SaveOptions{Confirmed: true}, "conflict")
	if r.Diff == nil || r.Diff.Added != 1 || r.Diff.Removed != 1 || get(t, p) != "one\ntheirs\n" {
		t.Fatalf("%+v, disk %q", r.Diff, get(t, p))
	}
	// It changes once more while the user looks at the difference.
	put(t, p, "one\nnewer\n")
	r = save(t, a, tab.ID, "one\nmine\n", SaveOptions{Confirmed: true, Overwrite: r.Token}, "conflict")
	if get(t, p) != "one\nnewer\n" {
		t.Fatal("replaced a version the user never saw")
	}
	save(t, a, tab.ID, "one\nmine\n", SaveOptions{Confirmed: true, Overwrite: r.Token}, "saved")
	if get(t, p) != "one\nmine\n" {
		t.Fatalf("disk %q", get(t, p))
	}
	// What was replaced can come back.
	vs, _ := a.History(tab.ID)
	if len(vs) != 2 {
		t.Fatalf("%d versions", len(vs))
	}
	d, err := a.HistoryDiff(tab.ID, vs[1].ID)
	if err != nil || d.Added != 1 || d.Removed != 1 {
		t.Fatalf("%+v %v", d, err)
	}
	res, err := a.HistoryRestore(tab.ID, vs[1].ID)
	if err != nil || res.Kind != "saved" || get(t, p) != "one\nnewer\n" {
		t.Fatalf("restore: %+v %v, disk %q", res, err, get(t, p))
	}
	if vs, _ = a.History(tab.ID); len(vs) != 3 {
		t.Fatalf("restoring added %d versions", len(vs)-2)
	}
	if _, err := a.HistoryDiff(tab.ID, "../../state"); err == nil {
		t.Error("a made-up version ID was accepted")
	}
}

func TestTakeDiskKeepsMyTextInHistory(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "a.md"), "one\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))
	a.Draft(tab.ID, "mine\n", 1)
	put(t, p, "theirs\n")
	v := ok[Tab](t)(a.TakeDisk(tab.ID, "mine\n"))
	if v.Unsaved || !strings.Contains(v.HTML, "theirs") {
		t.Fatalf("%+v", v)
	}
	vs, _ := a.History(tab.ID)
	if len(vs) != 2 {
		t.Fatalf("%d versions", len(vs))
	}
	if b, _, err := c.history.Read(p, vs[1].ID); err != nil || string(b) != "mine\n" {
		t.Fatalf("%q %v", b, err)
	}
}

func TestDeletedMeanwhile(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "a.md"), "one\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))
	os.Remove(p)
	if got := a.CheckDisk(); len(got) != 1 {
		t.Errorf("changed tabs: %v", got)
	}
	save(t, a, tab.ID, "mine\n", SaveOptions{Confirmed: true}, "gone")
	save(t, a, tab.ID, "mine\n", SaveOptions{Confirmed: true, Recreate: true}, "saved")
	if get(t, p) != "mine\n" {
		t.Fatal("not written again")
	}
}

func TestSecretsAskOncePerSecret(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "a.md"), "x\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))
	text := "set psksecret Example-One-1\n"
	r := save(t, a, tab.ID, text, SaveOptions{Confirmed: true}, "secrets")
	j, _ := json.Marshal(r)
	if len(r.Findings) != 1 || bytes.Contains(j, []byte("Example-One")) || get(t, p) != "x\n" {
		t.Fatalf("%s, disk %q", j, get(t, p))
	}
	save(t, a, tab.ID, text, SaveOptions{Confirmed: true, KeepSecrets: true}, "saved")
	save(t, a, tab.ID, text+"more\n", SaveOptions{}, "saved")
	save(t, a, tab.ID, text+"set psksecret Example-Two-2\n", SaveOptions{}, "secrets")
	save(t, a, tab.ID, a.Redact(text), SaveOptions{}, "saved")
	if strings.Contains(get(t, p), "Example-One") {
		t.Fatal("placeholder not saved")
	}
	logs, _ := filepath.Glob(filepath.Join(dir, "logs", "*"))
	for _, l := range logs {
		if strings.Contains(get(t, l), "Example-") {
			t.Fatal("a secret reached the log")
		}
	}
}

func TestRefusesToDamageFiles(t *testing.T) {
	dir, c, a, _ := setup(t)
	arabic := put(t, filepath.Join(dir, "old.md"), "\xE3\xD1\xCD\xC8\xC7\n") // Windows-1256
	if _, err := a.Edit(openTab(t, c, arabic).ID); err == nil {
		t.Error("a file in another encoding opened in the editor")
	}
	ro := put(t, filepath.Join(dir, "ro.md"), "x\n")
	os.Chmod(ro, 0o444)
	defer os.Chmod(ro, 0o644) // so Windows can delete it
	tab := openTab(t, c, ro)
	if _, err := a.Edit(tab.ID); err == nil {
		t.Error("a read-only file opened in the editor")
	}
	if _, err := a.Save(tab.ID, "y\n", SaveOptions{Confirmed: true}); err == nil || get(t, ro) != "x\n" {
		t.Error("a read-only file was replaced")
	}
	target := put(t, filepath.Join(dir, "target.md"), "x\n")
	if err := os.Symlink("target.md", filepath.Join(dir, "link.md")); err != nil {
		t.Skip("symlinks not available:", err)
	}
	tab = openTab(t, c, filepath.Join(dir, "link.md"))
	if _, err := a.Save(tab.ID, "y\n", SaveOptions{Confirmed: true}); err == nil {
		t.Error("saving replaced a symbolic link")
	}
	if get(t, target) != "x\n" {
		t.Error("the link's target changed")
	}
}

// restart is Najm starting again on the same data.
func restart(t *testing.T, c *Core) (*Core, *API, *fakeHost) {
	t.Helper()
	path := c.data.Path()
	c.CloseAll()
	data, err := appdata.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(data.Close)
	log, _ := activity.New(t.TempDir())
	h := &fakeHost{}
	n := New(h, log, time.Now(), data)
	t.Cleanup(n.CloseAll)
	n.Begin()
	return n, NewAPI(n), h
}

func TestUnsavedTextSurvivesAndNeverOverwrites(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "a.md"), "one\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))
	if err := a.Draft(tab.ID, "one\ntyped but never saved\n", 1); err != nil {
		t.Fatal(err)
	}
	put(t, p, "changed by someone else\n") // while Najm is closed

	_, a2, _ := restart(t, c)
	st := a2.Ready()
	if len(st.Tabs) != 1 || !st.Tabs[0].Unsaved {
		t.Fatalf("the file with unsaved text did not come back: %+v", st)
	}
	id := st.Tabs[0].ID
	r := ok[Text](t)(a2.Restore(id))
	if r.Text != "one\ntyped but never saved\n" || !r.Moved || r.Typed.IsZero() {
		t.Fatalf("%+v", r)
	}
	save(t, a2, id, r.Text, SaveOptions{Confirmed: true}, "conflict")
	if get(t, p) != "changed by someone else\n" {
		t.Fatal("restored text replaced newer content without asking")
	}
	if err := a2.Discard(id); err != nil {
		t.Fatal(err)
	}
	if v, _ := a2.c.view(id); v.Unsaved {
		t.Error("discarded text is still offered")
	}
}

func TestUnsavedTextOfADeletedFileGoesToTheTrash(t *testing.T) {
	dir, c, a, _ := setup(t)
	p := put(t, filepath.Join(dir, "a.md"), "one\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))
	a.Draft(tab.ID, "precious\n", 1)
	os.Remove(p)
	c2, a2, _ := restart(t, c)
	if st := a2.Ready(); len(st.Problems) != 1 || !strings.Contains(st.Problems[0].Message, "trash") {
		t.Fatalf("%+v", st)
	}
	items := a2.Trash()
	if len(items) != 1 || !items[0].Unsaved {
		t.Fatalf("%+v", items)
	}
	if _, b, err := c2.trash.Read(items[0].ID); err != nil || string(b) != "precious\n" {
		t.Fatalf("%q %v", b, err)
	}
}

func TestClosingAsksOnlyForUnsavedText(t *testing.T) {
	dir, c, a, h := setup(t)
	a.Ready()
	tab := openTab(t, c, put(t, filepath.Join(dir, "a.md"), "one\n"))
	now := time.Now()
	if !c.MayClose(now) {
		t.Fatal("held back with nothing to save")
	}
	ok[Text](t)(a.Edit(tab.ID))
	a.Draft(tab.ID, "typed\n", 1)
	if c.MayClose(now) || h.count(EventQuit) != 1 {
		t.Fatal("closed over unsaved text without asking")
	}
	if c.MayClose(now.Add(time.Second)) {
		t.Fatal("a double click on X closed Najm")
	}
	a.StayOpen()
	if c.MayClose(now.Add(10 * time.Second)) {
		t.Fatal("cancel was forgotten")
	}
	if !c.MayClose(now.Add(20 * time.Second)) {
		t.Fatal("a stuck page would keep Najm open forever")
	}
	a.Quit()
	if h.quit != 1 || !c.MayClose(now) {
		t.Fatal("quit held back after the user decided")
	}
}

// The page may have text that Go hasn't heard of yet: closing always asks a
// page that has an editor open.
func TestClosingAsksThePageWhileAFileIsBeingEdited(t *testing.T) {
	dir, c, a, h := setup(t)
	a.Ready()
	tab := openTab(t, c, put(t, filepath.Join(dir, "a.md"), "one\n"))
	ok[Text](t)(a.Edit(tab.ID))
	save(t, a, tab.ID, "two\n", SaveOptions{Confirmed: true}, "saved")
	// Words typed right after Ctrl+S are only in the page now.
	if c.MayClose(time.Now()) || h.count(EventQuit) != 1 {
		t.Fatal("closed without asking the page, so words typed right after a save would be lost")
	}
}

// Text typed while a save runs reaches Go before the save ends. The end of
// the save must not throw it away.
func TestTextTypedDuringASaveIsKept(t *testing.T) {
	dir, c, a, _ := setup(t)
	a.Ready()
	p := put(t, filepath.Join(dir, "a.md"), "one\n")
	tab := openTab(t, c, p)
	ok[Text](t)(a.Edit(tab.ID))
	c.write.Lock() // the save starts and has to wait here
	saved := make(chan error)
	go func() {
		_, err := a.Save(tab.ID, "two\n", SaveOptions{Confirmed: true, Rev: 1})
		saved <- err
	}()
	time.Sleep(20 * time.Millisecond)
	if err := a.Draft(tab.ID, "two\nthree\n", 2); err != nil {
		t.Fatal(err)
	}
	c.write.Unlock()
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
	if get(t, p) != "two\n" {
		t.Fatal("not saved")
	}
	r, err := a.Restore(tab.ID) // as after a crash
	if err != nil || r.Text != "two\nthree\n" {
		t.Fatalf("the words typed during the save are gone: %q %v", r.Text, err)
	}
	if r.Moved {
		t.Error("they were typed over what was just saved, so there is nothing to compare")
	}
	save(t, a, tab.ID, r.Text, SaveOptions{Rev: 2}, "saved")
	if v, _ := a.c.view(tab.ID); v.Unsaved {
		t.Error("text that is saved now is still offered")
	}
}

// Kills Najm at random moments while it saves over and over. The file must
// always be one whole version, never empty or cut.
func TestCrashDuringSaveNeverDamagesTheFile(t *testing.T) {
	// One long code block: quick to render, slow enough to write.
	mk := func(v string) string {
		return "```\n" + strings.Repeat("version "+v+" of this line, long enough to need several writes\n", 8000) + "```\n"
	}
	a, b := mk("A"), mk("B")
	if p := os.Getenv("NAJM_CRASH_FILE"); p != "" {
		log, _ := activity.New(t.TempDir())
		c := New(&fakeHost{}, log, time.Now(), nil)
		api := NewAPI(c)
		tab := openTab(t, c, p)
		next := b
		if get(t, p) == b {
			next = a
		}
		for {
			if _, err := api.Edit(tab.ID); err != nil {
				t.Fatal(err)
			}
			save(t, api, tab.ID, next, SaveOptions{Confirmed: true}, "saved")
			if next == a {
				next = b
			} else {
				next = a
			}
		}
	}
	p := put(t, filepath.Join(t.TempDir(), "a.md"), a)
	seen, cut := map[string]int{}, 0
	for i := 0; i < 25; i++ {
		before, _ := os.Stat(p)
		cmd := exec.Command(os.Args[0], "-test.run=^TestCrashDuringSaveNeverDamagesTheFile$")
		cmd.Env = append(os.Environ(), "NAJM_CRASH_FILE="+p)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for until := time.Now().Add(20 * time.Second); ; time.Sleep(2 * time.Millisecond) { // it is saving now
			if now, err := os.Stat(p); err == nil && !now.ModTime().Equal(before.ModTime()) {
				break
			}
			if time.Now().After(until) {
				t.Fatal("the other process never saved")
			}
		}
		time.Sleep(time.Duration(i*37%400) * time.Millisecond)
		cmd.Process.Kill()
		cmd.Wait()
		switch got := get(t, p); got {
		case a, b:
			seen[got[4:13]]++
		default:
			t.Fatalf("the file was damaged: %d bytes", len(got))
		}
		tmp, _ := filepath.Glob(filepath.Join(filepath.Dir(p), ".a.md.tmp-*"))
		cut += len(tmp)
		for _, x := range tmp {
			os.Remove(x)
		}
	}
	t.Logf("25 kills, %d in the middle of a write; the file held %v (%s)", cut, seen, runtime.GOOS)
	if len(seen) != 2 {
		t.Error("the file never changed, so this proved nothing")
	}
}
