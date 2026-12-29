// Package winsetup looks at how Najm was put on this PC. It answers three
// questions when Najm starts: where does this copy keep its own folder, is
// the WebView2 Runtime there, and did an older portable copy leave "Open with"
// entries that hide the installed one?
//
// It only reads the registry, with one exception: the installed copy removes
// Najm's own per-user entries (never another app's).
package winsetup

import (
	"path/filepath"
	"strings"
)

// NoWebView2 is shown when the WebView2 Runtime is missing. Without it Najm
// has no window to show an error in, so it would just seem not to start.
const NoWebView2 = "Najm needs the Microsoft Edge WebView2 Runtime, which is not on this PC.\n\n" +
	"Windows 11 and up-to-date Windows 10 PCs already have it. On a company PC, ask your IT team for it. " +
	"Otherwise, get the \"Evergreen\" WebView2 Runtime from Microsoft's website, install it and open Najm again.\n\n" +
	"Najm never downloads anything itself."

// samePath compares two Windows paths the way Windows does, near enough for
// an install path: any case, any slash.
func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	norm := func(p string) string { return filepath.Clean(strings.ReplaceAll(p, `\`, "/")) }
	return strings.EqualFold(norm(a), norm(b))
}
