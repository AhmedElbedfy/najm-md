package shell

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	Headers(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'self'", "script-src 'self'", "object-src 'none'", "frame-ancestors 'none'", "base-uri 'none'", "form-action 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP missing %q", want)
		}
	}
	for _, bad := range []string{"unsafe-inline", "unsafe-eval", "http:", "https:", "*"} {
		if strings.Contains(csp, bad) {
			t.Errorf("CSP contains %q", bad)
		}
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("nosniff missing")
	}
}

func TestPageMetaCSPMatches(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "frontend", "dist", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	// The meta tag can't carry frame-ancestors; everything else must match.
	want := strings.Replace(CSP, " frame-ancestors 'none';", "", 1)
	if !strings.Contains(string(b), `content="`+want+`"`) {
		t.Error("index.html CSP meta tag differs from shell.CSP")
	}
}

func TestInstanceKeyStable(t *testing.T) {
	dir := t.TempDir()
	a, err := InstanceKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := InstanceKey(dir)
	if err != nil || a != b || a == [32]byte{} {
		t.Fatal("key not stable or zero")
	}
	if runtime.GOOS != "windows" {
		fi, _ := os.Stat(filepath.Join(dir, "instance.key"))
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("key mode %v", fi.Mode().Perm())
		}
	}
	os.WriteFile(filepath.Join(dir, "instance.key"), []byte("short"), 0o600)
	c, err := InstanceKey(dir)
	if err != nil || c == a {
		t.Fatal("damaged key not replaced")
	}
}

func TestLaunchPaths(t *testing.T) {
	got := LaunchPaths([]string{"--flag", "README.md", "", "https://x.example/a.md", `C:\docs\a.md`, `\\server\share\b.md`}, "/work")
	if len(got) != 3 || got[0] != filepath.Join("/work", "README.md") || got[1] != `C:\docs\a.md` || got[2] != `\\server\share\b.md` {
		t.Fatalf("got %q", got)
	}
}

func TestLockReason(t *testing.T) {
	for _, c := range []struct {
		msg  uint32
		w    uintptr
		want string
	}{
		{0x02B1, 7, "windows"}, {0x02B1, 8, ""}, {0x02B1, 2, "windows"}, {0x02B1, 4, "windows"}, {0x02B1, 1, ""}, {0x02B1, 5, ""},
		{0x0218, 4, "sleep"}, {0x0218, 0x12, "sleep"}, {0x0218, 7, "sleep"}, {0x0218, 10, ""}, {0x0100, 7, ""},
	} {
		if got := LockReason(c.msg, c.w); got != c.want {
			t.Errorf("message %#x %#x: %q, want %q", c.msg, c.w, got, c.want)
		}
	}
}
