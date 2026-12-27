// Package state remembers the workspace folder, recent files, favorites and
// when open files lock, in Najm's own folder. It holds paths and nothing from
// inside any file.
package state

import (
	"errors"
	"io/fs"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/AhmedElbedfy/najm-md/internal/appdata"
)

// Limits.
const (
	MaxRecent    = 15
	MaxFavorites = 100
)

const file = "state.json"

type data struct {
	Workspace string   `json:"workspace,omitempty"`
	Recent    []string `json:"recent"`
	Favorites []string `json:"favorites"`
	Idle      *int     `json:"idleMinutes,omitempty"`
}

// State is safe for use from several goroutines. Problems writing it are
// ignored on purpose: a lost recent list must never stop a save.
type State struct {
	mu  sync.Mutex
	dir *appdata.Dir
	d   data
}

// Load reads the state. A damaged file is set aside, not overwritten.
func Load(dir *appdata.Dir) *State {
	s := &State{dir: dir}
	if err := dir.ReadJSON(file, &s.d); err != nil {
		s.d = data{}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, appdata.ErrOff) {
			_ = dir.Remove("state-damaged.json")
			_ = dir.Rename(file, "state-damaged.json")
		}
	}
	return s
}

func same(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func without(list []string, p string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(x string) bool { return same(x, p) })
}

func (s *State) change(f func(d *data)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.d)
	_ = s.dir.WriteJSON(file, s.d)
}

// DefaultIdle is when an open locked file locks by itself, in minutes.
const DefaultIdle = 5

// IdleChoices are what Settings offers. 0 means only when Windows locks or
// sleeps.
var IdleChoices = []int{1, 5, 15, 30, 60, 0}

// IdleMinutes is the chosen time, or 0 for only with Windows.
func (s *State) IdleMinutes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Idle == nil || !slices.Contains(IdleChoices, *s.d.Idle) {
		return DefaultIdle
	}
	return *s.d.Idle
}

// SetIdleMinutes takes one of IdleChoices.
func (s *State) SetIdleMinutes(m int) error {
	if !slices.Contains(IdleChoices, m) {
		return errors.New("choose one of the listed times")
	}
	s.change(func(d *data) { d.Idle = &m })
	return nil
}

// Workspace is the chosen folder, or "".
func (s *State) Workspace() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Workspace
}

// SetWorkspace remembers the folder ("" for none).
func (s *State) SetWorkspace(p string) { s.change(func(d *data) { d.Workspace = p }) }

// Recent lists the last opened files, newest first.
func (s *State) Recent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.d.Recent)
}

// Opened puts a file at the top of the recent list.
func (s *State) Opened(p string) {
	s.change(func(d *data) {
		d.Recent = append([]string{p}, without(d.Recent, p)...)
		if len(d.Recent) > MaxRecent {
			d.Recent = d.Recent[:MaxRecent]
		}
	})
}

// Favorites lists the starred files in the order they were added.
func (s *State) Favorites() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.d.Favorites)
}

// Star adds or removes a favorite.
func (s *State) Star(p string, on bool) error {
	if on && len(s.Favorites()) >= MaxFavorites {
		return errors.New("there are 100 favorites already; remove one first")
	}
	s.change(func(d *data) {
		d.Favorites = without(d.Favorites, p)
		if on {
			d.Favorites = append(d.Favorites, p)
		}
	})
	return nil
}

// Forget removes a file from both lists (it was deleted).
func (s *State) Forget(p string) {
	s.change(func(d *data) { d.Recent, d.Favorites = without(d.Recent, p), without(d.Favorites, p) })
}

// Moved follows a renamed file, or everything inside a renamed folder. to
// returns the new path, or "" for a path that didn't move.
func (s *State) Moved(to func(string) string) {
	s.change(func(d *data) {
		for _, list := range [][]string{d.Recent, d.Favorites} {
			for i, p := range list {
				if n := to(p); n != "" {
					list[i] = n
				}
			}
		}
	})
}
