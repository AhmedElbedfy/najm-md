//go:build !windows

package shell

// WatchSession does nothing outside Windows.
func WatchSession(uintptr) error { return nil }

// DarkMode does nothing outside Windows.
func DarkMode() bool { return false }
