package activity

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAddWritesOneLinePerEntry(t *testing.T) {
	dir := t.TempDir()
	l, err := New(filepath.Join(dir, "logs"))
	if err != nil {
		t.Fatal(err)
	}
	l.now = func() time.Time { return time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC) }
	l.Add("open", `C:\docs\README.md`, "line1\nline2")
	l.Add("close", `C:\docs\README.md`, "")
	f, err := os.Open(filepath.Join(dir, "logs", "activity-2026-12.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var got []Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		got = append(got, e)
	}
	if len(got) != 2 || got[0].Event != "open" || strings.Contains(got[0].Detail, "\n") {
		t.Fatalf("got %+v", got)
	}
}

func TestLogStopsWhenFull(t *testing.T) {
	dir := t.TempDir()
	l, _ := New(dir)
	l.now = func() time.Time { return time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC) }
	name := filepath.Join(dir, "activity-2026-01.jsonl")
	if err := os.WriteFile(name, make([]byte, MaxFile), 0o600); err != nil {
		t.Fatal(err)
	}
	l.Add("open", "a.md", "")
	l.Add("open", "b.md", "")
	fi, _ := os.Stat(name)
	if extra := fi.Size() - MaxFile; extra <= 0 || extra > 200 {
		t.Fatalf("expected exactly one log_full line, grew by %d", extra)
	}
}

func TestNilLogIsSafe(t *testing.T) {
	var l *Log
	l.Add("open", "x", "y")
	if l.Dir() != "" {
		t.Fatal("nil log has a dir")
	}
}

func TestReadAndPrune(t *testing.T) {
	l, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	for _, d := range []int{0, 5, 40, 95, 100} { // January 10 and 15, February 19, April 15 and 20
		now = time.Date(2026, 1, 10+d, 12, 0, 0, 0, time.UTC)
		l.Add("open", "/n/"+now.Format("0102")+".md", "")
	}
	if got := l.Read(10); len(got) != 3 || got[0].Path != "/n/0420.md" || got[2].Path != "/n/0219.md" {
		t.Fatalf("%+v", got)
	}
	if got := l.Read(1); len(got) != 1 {
		t.Fatalf("%d entries", len(got))
	}
	now = now.AddDate(0, 0, 87) // April 15 is 92 days old, April 20 is 87
	l.Prune()
	fs, _ := filepath.Glob(filepath.Join(l.Dir(), "*"))
	if len(fs) != 1 {
		t.Fatalf("%v", fs)
	}
	b, _ := os.ReadFile(fs[0])
	if strings.Count(string(b), "\n") != 1 || !strings.Contains(string(b), "0420") {
		t.Fatalf("%s", b)
	}
	l.Add("open", "/n/new.md", "")
	if got := l.Read(10); len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if (*Log)(nil).Read(5) == nil {
		t.Error("the page needs a list")
	}
	(*Log)(nil).Prune()
}
