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
