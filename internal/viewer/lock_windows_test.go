package viewer

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// hold opens a file the way many programs do, without letting others delete it.
func hold(t *testing.T, path string, share uint32) func() {
	t.Helper()
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, share, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	return func() { _ = windows.CloseHandle(h) }
}

func TestLockWhileAnotherProgramHoldsTheFile(t *testing.T) {
	for name, share := range map[string]uint32{"reading": windows.FILE_SHARE_READ, "sharing nothing": 0} {
		t.Run(name, func(t *testing.T) {
			p := newPlace(t)
			f := lived(t, p)
			c, a := p.start()
			id := tabFor(t, c, f)
			before := p.files()
			release := hold(t, f, share)
			if _, err := a.LockFile(id, pass, LockOptions{}); err == nil {
				t.Fatal("no error")
			} else {
				t.Log(err)
			}
			release()
			if d := changed(before, p.files()); d != "" {
				t.Fatal(d)
			}
			ok[LockResult](t)(a.LockFile(id, pass, LockOptions{}))
			if left := p.find(secret); len(left) != 0 {
				t.Fatalf("readable in %v", left)
			}
			// The same for the locked file.
			if err := a.Discard(id); err != nil {
				t.Fatal(err)
			}
			before = p.files()
			release = hold(t, f+".enc", share)
			if _, err := a.ChangePassword(id, pass, "another made-up sentence"); err == nil {
				t.Fatal("changed while it was in use")
			}
			if _, err := a.RemovePassword(id, pass); err == nil {
				t.Fatal("removed while it was in use")
			}
			release()
			if d := changed(before, p.files()); d != "" {
				t.Fatal(d)
			}
		})
	}
}

// Another program holds one of Najm's own plain copies: the lock works, says
// that something is left, and the next start removes it.
func TestLockWithAnOldCopyInUse(t *testing.T) {
	p := newPlace(t)
	f := lived(t, p)
	c, a := p.start()
	id := tabFor(t, c, f)
	olds, _ := filepath.Glob(filepath.Join(p.data, "history", "*", "*.md"))
	release := hold(t, olds[0], windows.FILE_SHARE_READ)
	r, err := a.LockFile(id, pass, LockOptions{})
	if err != nil || !strings.Contains(r.Warning, "next time it starts") {
		t.Fatalf("%+v %v", r, err)
	}
	release()
	c.CloseAll()
	c.data.Close()
	c, a = p.start()
	if left := p.find(secret); len(left) != 0 {
		t.Fatalf("readable in %v", left)
	}
	id = tabFor(t, c, f+".enc")
	unlock(t, a, id, pass, "open")
	if got := versionTexts(t, c, a, id); len(got) != 2 {
		t.Fatalf("%q", got)
	}
}
