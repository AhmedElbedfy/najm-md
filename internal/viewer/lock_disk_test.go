package viewer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Locks, changes and removes a password on a small disk with less and less
// room, really full at some point. NAJM_SMALL_DISK is a folder on a disk of
// a few MB made for this (CI makes one).
func TestLockOnAFullDisk(t *testing.T) {
	dir := os.Getenv("NAJM_SMALL_DISK")
	if dir == "" {
		t.Skip("NAJM_SMALL_DISK is not set")
	}
	const next = "another made-up sentence"
	body := strings.Repeat(secret+" on every line of this text\n", 5000) // about 200 KB
	refused, worked := 0, 0
	for free := 0; free <= 2400; free += 80 { // KB
		p := &place{t: t, docs: filepath.Join(dir, "docs"), data: filepath.Join(dir, "Najm")}
		if err := os.MkdirAll(p.docs, 0o755); err != nil {
			t.Fatal(err)
		}
		f := put(t, filepath.Join(p.docs, "a.md"), "# one\n"+body)
		c, a := p.start()
		id := openTab(t, c, f).ID
		ok[Text](t)(a.Edit(id))
		save(t, a, id, "# two\n"+body, SaveOptions{Confirmed: true, KeepSecrets: true}, "saved")

		fill := filepath.Join(dir, "fill")
		try := func(what string, op func() error) bool {
			leave(t, fill, free<<10)
			before := p.files()
			err := op()
			after := p.files()
			_ = os.Remove(fill)
			if err == nil {
				worked++
				return true
			}
			refused++
			if d := changed(before, after); d != "" {
				t.Fatalf("%s with %d KB free failed (%v), and it %s", what, free, err, d)
			}
			return false
		}
		if try("locking", func() error { return second(a.LockFile(id, pass, LockOptions{})) }) {
			if left := p.find(secret); len(left) != 0 {
				t.Fatalf("%d KB free: readable in %v", free, left)
			}
			pw := pass
			if try("changing", func() error { return second(a.ChangePassword(id, pass, next)) }) {
				pw = next
			}
			// A save that doesn't fit keeps the old file whole.
			try("saving", func() error { return second(a.Save(id, "# three\n"+body, SaveOptions{})) })
			ok[Tab](t)(a.Relock(id))
			unlock(t, a, id, pw, "open")
			if got := versionTexts(t, c, a, id); len(got) < 2 || !strings.HasPrefix(got[len(got)-1], "# one") {
				t.Fatalf("%d KB free: %d versions", free, len(got))
			}
			try("removing", func() error { return second(a.RemovePassword(id, pw)) })
		}
		c.CloseAll()
		c.data.Close()
		for _, x := range []string{p.docs, p.data} {
			if err := os.RemoveAll(x); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Logf("%d changes didn't fit and left everything as it was, %d worked", refused, worked)
	if refused == 0 || worked == 0 {
		t.Error("the disk was never full, or always")
	}
}

// leave fills the disk until about n bytes are free.
func leave(t *testing.T, name string, n int) {
	t.Helper()
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	var size int64
	for _, step := range []int{1 << 20, 64 << 10, 4 << 10, 512} {
		b := make([]byte, step)
		for {
			m, err := f.WriteAt(b, size)
			if err != nil || m < step {
				break
			}
			size += int64(step)
		}
	}
	if err := f.Truncate(max(0, size-int64(n))); err != nil {
		t.Fatal(err)
	}
	_ = f.Sync()
	_ = f.Close()
	time.Sleep(5 * time.Millisecond)
}
