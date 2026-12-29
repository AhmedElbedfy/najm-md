//go:build !windows

package winsetup

// Najm ships for Windows only. These let it build elsewhere for development.

// packageFamily is always empty outside Windows.
func packageFamily() string { return "" }

// HasWebView2 is always true outside Windows.
func HasWebView2() bool { return true }

// Warn does nothing outside Windows.
func Warn(string) {}

// DropPortableOpenWith does nothing outside Windows.
func DropPortableOpenWith() (string, error) { return "", nil }
