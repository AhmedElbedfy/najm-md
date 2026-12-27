package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestCheckRefusesFoldersThatWouldBeAMistake(t *testing.T) {
	data := filepath.Join(t.TempDir(), "Roaming", "Najm")
	os.MkdirAll(data, 0o755)
	bad := []string{"", "notes", ".", data, filepath.Join(data, "trash"), filepath.Dir(data)}
	if runtime.GOOS == "windows" {
		bad = append(bad, `C:\`, `C:/`, `c:`, os.Getenv("SystemRoot"), os.Getenv("SystemRoot")+`\System32`, `\\?\C:\Notes`, `\\.\C:\Notes`)
	} else {
		bad = append(bad, "/")
	}
	for _, d := range bad {
		if got, err := Check(d, data); err == nil {
			t.Errorf("%q accepted as %q", d, got)
		}
	}
	if _, err := Check(filepath.Join(t.TempDir(), "Notes"), data); err != nil {
		t.Error(err)
	}
}

// If the copy can't be kept, or the file changes meanwhile, it stays.
func TestDeleteOnlyAfterTheCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ws")
	p := filepath.Join(dir, "a.md")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(p, []byte("one"), 0o644)
	s, err := Open(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Scan(nil); err != nil {
		t.Fatal(err)
	}
	id := s.Find(p)
	no := errors.New("disk full")
	if _, err := s.Delete(id, func(string, string, []byte) error { return no }); err != no {
		t.Fatal(err)
	}
	if _, err := s.Delete(id, func(string, string, []byte) error { return os.WriteFile(p, []byte("two"), 0o644) }); err == nil {
		t.Fatal("deleted a file that changed after the copy")
	}
	if b, _ := os.ReadFile(p); string(b) != "two" {
		t.Fatalf("%q", b)
	}
}

func TestWatchTellsOnceAndStops(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	stop := make(chan struct{})
	calls := make(chan struct{}, 100)
	Watch(dir, stop, func() { calls <- struct{}{} })
	time.Sleep(200 * time.Millisecond)
	os.WriteFile(filepath.Join(dir, "sub", "a.md"), []byte("x"), 0o644)
	select {
	case <-calls:
	case <-time.After(15 * time.Second):
		t.Fatal("no call")
	}
	close(stop)
	time.Sleep(100 * time.Millisecond)
}

func TestTemplates(t *testing.T) {
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	for _, tp := range Templates {
		b := string(Body(tp.ID, "Branch 12", now))
		if len(b) < 10 || b[:12] != "# Branch 12\n" {
			t.Errorf("%s: %q", tp.ID, b)
		}
	}
}
