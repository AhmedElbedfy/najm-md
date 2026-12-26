// Package shell holds the pieces of Najm's desktop shell that don't need
// Wails, so they can be tested anywhere: the security headers on every page
// response, the single-instance key and how launch arguments become paths.
package shell

import (
	"crypto/rand"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// CSP is the Content-Security-Policy for Najm's window. Nothing loads from
// outside the app: no remote scripts, styles, fonts, images or connections.
// Images are data: URLs that the Go side made from local files.
const CSP = "default-src 'self'; script-src 'self'; style-src 'self'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; " +
	"object-src 'none'; media-src 'none'; frame-src 'none'; worker-src 'none'; " +
	"form-action 'none'; frame-ancestors 'none'; base-uri 'none'"

// Headers adds Najm's security headers to every response of the window's
// asset server.
func Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", CSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), usb=(), serial=(), hid=(), bluetooth=(), payment=(), clipboard-read=()")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// InstanceKey returns this user's key for the encrypted message a second
// Najm launch sends to the first one (the files to open). It is 32 random
// bytes kept in dir/instance.key, readable only by the user. A key compiled
// into an open-source binary would protect nothing.
func InstanceKey(dir string) ([32]byte, error) {
	var key [32]byte
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return key, err
	}
	name := filepath.Join(dir, "instance.key")
	if b, err := os.ReadFile(name); err == nil && len(b) == 32 {
		copy(key[:], b)
		return key, nil
	}
	if _, err := rand.Read(key[:]); err != nil {
		return key, err
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		// Another launch made it a moment ago (or it was damaged): read it,
		// or replace a damaged one.
		if b, rerr := os.ReadFile(name); rerr == nil && len(b) == 32 {
			copy(key[:], b)
			return key, nil
		}
		if err := os.WriteFile(name, key[:], 0o600); err != nil {
			return key, err
		}
		return key, nil
	}
	if err != nil {
		return key, err
	}
	defer f.Close()
	if _, err := f.Write(key[:]); err != nil {
		return key, err
	}
	return key, nil
}

// LaunchPaths turns a launch's argument list (without the program name) into
// file paths. Relative paths are taken from workDir. Flags (starting with
// "-" or "/" followed by a letter and no more slashes, as Windows tools use)
// and URLs are ignored; Najm takes no command-line options yet.
func LaunchPaths(args []string, workDir string) []string {
	var out []string
	for _, a := range args {
		a = strings.TrimSpace(a)
		if a == "" || strings.HasPrefix(a, "-") || strings.Contains(a, "://") {
			continue
		}
		if !filepath.IsAbs(a) && !isWinAbs(a) && workDir != "" {
			a = filepath.Join(workDir, a)
		}
		out = append(out, a)
		if len(out) == 64 {
			break
		}
	}
	return out
}

func isWinAbs(p string) bool {
	return strings.HasPrefix(p, `\\`) || (len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/'))
}
