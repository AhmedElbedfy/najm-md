// Package lock is about files locked with a password (.md.enc): what a
// password must be, how long to wait after a wrong one, when an open file
// locks by itself, and swapping a file for its other form without ever
// losing it (change.go).
//
// The encryption itself is majarra-core's format package.
package lock

import (
	"errors"
	"sync"
	"time"
	"unicode/utf8"
)

// Limits for a new password. Files locked elsewhere open with any password.
const (
	MinPassword = 8    // characters
	MaxPassword = 1024 // bytes
)

// CheckNew says why password can't lock a file, or nil.
func CheckNew(password string) error {
	switch {
	case !utf8.ValidString(password):
		return errors.New("this password holds characters that can't be typed again")
	case utf8.RuneCountInString(password) < MinPassword:
		return errors.New("use a password of at least 8 characters; a sentence is easier to remember and harder to guess")
	case len(password) > MaxPassword:
		return errors.New("this password is too long")
	}
	return nil
}

// Throttle makes each wrong password for a file wait longer than the last.
// It slows someone at the keyboard. Someone who copied the file is slowed
// only by the password's own strength.
type Throttle struct {
	mu    sync.Mutex
	files map[string]tries
}

type tries struct {
	n     int
	until time.Time
}

const maxDelay = 30 * time.Second

// Wait returns how long the next try for path has to wait.
func (t *Throttle) Wait(path string, now time.Time) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return max(0, t.files[path].until.Sub(now))
}

// Wrong counts a wrong password and returns the wait before the next try:
// 1, 2, 4, 8, 16, then 30 seconds.
func (t *Throttle) Wrong(path string, now time.Time) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.files == nil {
		t.files = map[string]tries{}
	}
	f := t.files[path]
	d := maxDelay
	if f.n < 5 {
		d = time.Second << f.n
	}
	t.files[path] = tries{f.n + 1, now.Add(d)}
	return d
}

// Right forgets the wrong tries.
func (t *Throttle) Right(path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.files, path)
}

// Idle knows when Najm was last used.
type Idle struct {
	mu   sync.Mutex
	last time.Time
}

// Touch notes that Najm is being used.
func (i *Idle) Touch(now time.Time) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.last = now
}

// Over reports whether Najm wasn't used for limit. Time the PC was asleep
// counts too, whichever of Windows' clocks saw it.
func (i *Idle) Over(limit time.Duration, now time.Time) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if limit <= 0 {
		return false
	}
	wall := now.Round(0).Sub(i.last.Round(0)) // without the monotonic clock, which can stop in sleep
	return max(now.Sub(i.last), wall) >= limit
}
