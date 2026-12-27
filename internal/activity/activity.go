// Package activity keeps Najm's local activity log: one JSON object per line
// in <config dir>/Najm/logs/activity-YYYY-MM.jsonl (on Windows,
// %APPDATA%\Najm\logs). It records what Najm did, never file contents,
// passwords, search words or anything typed into a document. Nothing leaves
// the PC. Lines are kept for 90 days.
package activity

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// MaxFile caps one month's log. When it is full, new lines are dropped and a
// single "log_full" line is written, so the log can't fill the disk.
const MaxFile = 5 << 20

// MaxAge is how long a line is kept.
const MaxAge = 90 * 24 * time.Hour

// Entry is one log line.
type Entry struct {
	Time   time.Time `json:"time"`
	Event  string    `json:"event"`
	Path   string    `json:"path,omitempty"`
	Detail string    `json:"detail,omitempty"`
}

// Log writes entries to a folder. The zero value and a nil *Log drop
// everything, so callers never need to check.
type Log struct {
	mu   sync.Mutex
	dir  string
	now  func() time.Time
	full map[string]bool
}

// DefaultDir is %APPDATA%\Najm\logs on Windows (os.UserConfigDir elsewhere).
func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Najm", "logs"), nil
}

// New opens (and creates) the log folder. The folder is private to the user
// (0700; on Windows it inherits the per-user %APPDATA% permissions).
func New(dir string) (*Log, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Log{dir: dir, now: time.Now, full: map[string]bool{}}, nil
}

// Dir is the log folder.
func (l *Log) Dir() string {
	if l == nil {
		return ""
	}
	return l.dir
}

// Add writes one entry. Errors are swallowed on purpose: a log problem must
// never stop the user from reading a file.
func (l *Log) Add(event, path, detail string) {
	if l == nil || l.dir == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now().UTC()
	name := filepath.Join(l.dir, "activity-"+t.Format("2006-01")+".jsonl")
	if l.full[name] {
		return
	}
	e := Entry{Time: t, Event: clean(event, 40), Path: clean(path, 1024), Detail: clean(detail, 300)}
	if fi, err := os.Stat(name); err == nil && fi.Size() >= MaxFile {
		l.full[name] = true
		e = Entry{Time: t, Event: "log_full", Detail: "monthly activity log reached its size limit"}
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(b, '\n'))
}

// files lists the monthly logs, newest first.
func (l *Log) files() []string {
	es, err := os.ReadDir(l.dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range es {
		if ok, _ := filepath.Match("activity-????-??.jsonl", e.Name()); ok && e.Type().IsRegular() {
			out = append(out, filepath.Join(l.dir, e.Name()))
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out
}

func parse(b []byte) (lines [][]byte, entries []Entry) {
	for _, line := range bytes.Split(b, []byte("\n")) {
		var e Entry
		if json.Unmarshal(line, &e) == nil && !e.Time.IsZero() {
			lines, entries = append(lines, line), append(entries, e)
		}
	}
	return lines, entries
}

// Read returns up to limit entries, newest first.
func (l *Log) Read(limit int) []Entry {
	out := []Entry{}
	if l == nil || l.dir == "" {
		return out
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := l.now().Add(-MaxAge)
	for _, f := range l.files() {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		_, es := parse(b)
		slices.Reverse(es)
		for _, e := range es {
			if len(out) >= limit || e.Time.Before(cutoff) {
				return out
			}
			out = append(out, e)
		}
	}
	return out
}

// Prune removes lines older than MaxAge. Run it once at start.
func (l *Log) Prune() {
	if l == nil || l.dir == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := l.now().Add(-MaxAge)
	for _, f := range l.files() {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		lines, es := parse(b)
		n := 0
		for n < len(es) && es[n].Time.Before(cutoff) {
			n++
		}
		switch {
		case n == 0:
		case n == len(es):
			_ = os.Remove(f)
		default:
			// Written beside it first, so a crash keeps one of the two whole.
			tmp := f + ".new"
			if os.WriteFile(tmp, append(bytes.Join(lines[n:], []byte("\n")), '\n'), 0o600) != nil || os.Rename(tmp, f) != nil {
				_ = os.Remove(tmp)
			}
		}
	}
}

// clean keeps log lines on one line and bounded in length.
func clean(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if len(s) > max {
		s = s[:max]
	}
	return s
}
