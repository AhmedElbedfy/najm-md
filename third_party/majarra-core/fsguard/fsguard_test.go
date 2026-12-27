package fsguard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T, opt Options) (*Guard, string, string) {
	t.Helper()
	base := t.TempDir()
	ws := filepath.Join(base, "workspace")
	outside := filepath.Join(base, "outside")
	for _, d := range []string{ws, outside, filepath.Join(ws, "Network")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(ws, "Network", "vpn.md"), []byte("# VPN"), 0o644)
	os.WriteFile(filepath.Join(outside, "secret.md"), []byte("outside secret"), 0o644)
	g, err := Open(ws, opt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { g.Close() })
	return g, ws, outside
}

func TestCleanRejects(t *testing.T) {
	bad := []string{
		"", ".", "..", "../x.md", "a/../../x.md", `..\x.md`, `a\..\..\x.md`, "/etc/passwd", `\\server\share\x.md`,
		"//server/share/x.md", `C:\Windows\win.ini`, "C:x.md", "notes.md:secret", "notes.md::$DATA",
		"CON", "con.md", "Network/nul.txt", "COM1.md", "lpt9", "com¹.md", "aux.tar.gz", "CONIN$",
		"trailing.", "trailing ", " leading.md", "bad\x00name.md", "tab\tname.md", "a<b.md", "a|b.md", "q?.md", "star*.md", `quote".md`,
		"evil\u202egpj.md", "zero\u200bwidth.md", ".hidden.md", "Network/.git/config",
		strings.Repeat("a", MaxComponentLen+1) + ".md", strings.Repeat("a/", 600) + "x.md", "bad\xffutf8.md",
	}
	g := &Guard{}
	for _, n := range bad {
		if c, err := g.Clean(n); !errors.Is(err, ErrBadName) {
			t.Errorf("%q accepted as %q", n, c)
		}
	}
}

func TestCleanAccepts(t *testing.T) {
	good := map[string]string{
		"notes.md": "notes.md", "Network/vpn.md": "Network/vpn.md", `Network\vpn.md`: "Network/vpn.md",
		"./Network//vpn.md": "Network/vpn.md", "ملاحظات الفريق.md": "ملاحظات الفريق.md", "console.md": "console.md",
		"com10.md": "com10.md", "con-notes.md": "con-notes.md", "a.b.c.md": "a.b.c.md", "v1.2/notes.md": "v1.2/notes.md",
	}
	g := &Guard{}
	for in, want := range good {
		if got, err := g.Clean(in); err != nil || got != want {
			t.Errorf("%q: got %q %v, want %q", in, got, err, want)
		}
	}
	if got, err := (&Guard{opt: Options{AllowHidden: true}}).Clean(".najm/settings.md"); err != nil || got != ".najm/settings.md" {
		t.Errorf("hidden allowed: %q %v", got, err)
	}
}

func TestReadInsideAndRefuseOutside(t *testing.T) {
	g, ws, outside := setup(t, Options{Extensions: []string{".md", ".md.enc"}})
	b, _, err := g.ReadFile("Network/vpn.md")
	if err != nil || string(b) != "# VPN" {
		t.Fatalf("read: %q %v", b, err)
	}
	// A symlink inside the folder that points outside must not be followed.
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(ws, "link.md")); err != nil {
		t.Skip("symlinks not available:", err)
	}
	if b, _, err := g.ReadFile("link.md"); err == nil {
		t.Fatalf("followed symlink outside: %q", b)
	}
	os.Symlink(outside, filepath.Join(ws, "dirlink"))
	if b, _, err := g.ReadFile("dirlink/secret.md"); err == nil {
		t.Fatalf("followed directory symlink outside: %q", b)
	}
	os.Symlink("../outside/secret.md", filepath.Join(ws, "rel.md"))
	if b, _, err := g.ReadFile("rel.md"); err == nil {
		t.Fatalf("followed relative symlink outside: %q", b)
	}
	if err := g.WriteFileAtomic("dirlink/new.md", []byte("x"), 0o600, nil); err == nil {
		t.Fatal("wrote through directory symlink")
	}
	if _, err := os.Stat(filepath.Join(outside, "new.md")); err == nil {
		t.Fatal("file created outside")
	}
	// A symlink that stays inside is fine.
	os.Symlink("Network/vpn.md", filepath.Join(ws, "inside.md"))
	if b, _, err := g.ReadFile("inside.md"); err != nil || string(b) != "# VPN" {
		t.Fatalf("inside symlink: %q %v", b, err)
	}
}

func TestReadRules(t *testing.T) {
	g, ws, _ := setup(t, Options{Extensions: []string{".md"}, MaxRead: 10})
	if _, _, err := g.ReadFile("Network"); !errors.Is(err, ErrBadType) {
		t.Errorf("folder read: %v", err)
	}
	os.WriteFile(filepath.Join(ws, "run.exe"), []byte("MZ"), 0o644)
	if _, _, err := g.ReadFile("run.exe"); !errors.Is(err, ErrBadType) {
		t.Errorf("exe read: %v", err)
	}
	os.WriteFile(filepath.Join(ws, "big.md"), make([]byte, 11), 0o644)
	if _, _, err := g.ReadFile("big.md"); !errors.Is(err, ErrTooLarge) {
		t.Errorf("big read: %v", err)
	}
	os.Mkdir(filepath.Join(ws, "dir.md"), 0o755)
	if _, _, err := g.ReadFile("dir.md"); !errors.Is(err, ErrNotFile) {
		t.Errorf("dir named .md: %v", err)
	}
	if _, _, err := g.ReadFile("missing.md"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing: %v", err)
	}
}

func TestWriteFileAtomicAndConflict(t *testing.T) {
	g, ws, _ := setup(t, Options{Extensions: []string{".md"}})
	if err := g.WriteFileAtomic("Network/vpn.md", []byte("v2"), 0o600, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(ws, "Network", "vpn.md"))
	if string(b) != "v2" {
		t.Fatalf("content %q", b)
	}
	old := Sum([]byte("v2"))
	os.WriteFile(filepath.Join(ws, "Network", "vpn.md"), []byte("edited elsewhere"), 0o600)
	if err := g.WriteFileAtomic("Network/vpn.md", []byte("v3"), 0o600, &old); !errors.Is(err, ErrChanged) {
		t.Fatalf("conflict not detected: %v", err)
	}
	cur := Sum([]byte("edited elsewhere"))
	if err := g.WriteFileAtomic("Network/vpn.md", []byte("v3"), 0o600, &cur); err != nil {
		t.Fatal(err)
	}
	if err := g.WriteFileAtomic("new.md", []byte("n"), 0o600, &cur); err != nil {
		t.Fatalf("new file with expect: %v", err)
	}
	if err := g.WriteFileAtomic("x.exe", []byte("n"), 0o600, nil); !errors.Is(err, ErrBadType) {
		t.Fatalf("exe written: %v", err)
	}
	if err := g.WriteFileAtomic("missingdir/x.md", []byte("n"), 0o600, nil); err == nil {
		t.Fatal("wrote into missing folder")
	}
	entries, _ := os.ReadDir(filepath.Join(ws, "Network"))
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Fatalf("temp file left: %s", e.Name())
		}
	}
}

func TestWalk(t *testing.T) {
	g, ws, outside := setup(t, Options{Extensions: []string{".md"}})
	os.WriteFile(filepath.Join(ws, "a.md"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(ws, "skip.exe"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(ws, ".hidden.md"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(ws, ".git"), 0o755)
	os.WriteFile(filepath.Join(ws, ".git", "c.md"), []byte("x"), 0o644)
	os.Symlink(outside, filepath.Join(ws, "out"))
	es, err := g.Walk(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range es {
		got[e.Path] = true
	}
	for _, want := range []string{"a.md", "Network", "Network/vpn.md"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	for _, no := range []string{"skip.exe", ".hidden.md", ".git/c.md", "out", "out/secret.md"} {
		if got[no] {
			t.Errorf("listed %s", no)
		}
	}
	if es, _ := g.Walk(".", 1); len(es) != 1 {
		t.Errorf("limit ignored: %d", len(es))
	}
}

func TestRenameMkdirRemove(t *testing.T) {
	g, ws, _ := setup(t, Options{Extensions: []string{".md"}})
	if err := g.MkdirAll("Guides/VPN"); err != nil {
		t.Fatal(err)
	}
	if err := g.Rename("Network/vpn.md", "Guides/VPN/vpn.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ws, "Guides", "VPN", "vpn.md")); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(ws, "b.md"), []byte("b"), 0o644)
	if err := g.Rename("b.md", "Guides/VPN/vpn.md"); !errors.Is(err, ErrExists) {
		t.Fatalf("rename onto an existing file: %v", err)
	}
	if err := g.Rename("missing.md", "c.md"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("renamed a missing file: %v", err)
	}
	if err := g.Rename("b.md", "b.exe"); !errors.Is(err, ErrBadType) {
		t.Fatalf("renamed to .exe: %v", err)
	}
	if err := g.Rename("b.md", "../b.md"); !errors.Is(err, ErrBadName) {
		t.Fatalf("renamed outside: %v", err)
	}
	if err := g.Remove("b.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Stat("b.md"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("still there: %v", err)
	}
}

// On Windows README.md and readme.md are one file, so a check for "already
// there" must not stop a change of case.
func TestRenameCaseOnly(t *testing.T) {
	g, ws, _ := setup(t, Options{Extensions: []string{".md"}})
	if err := os.WriteFile(filepath.Join(ws, "readme.md"), []byte("r"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := g.Rename("readme.md", "README.md"); err != nil {
		t.Fatal(err)
	}
	if err := g.Rename("Network", "NETWORK"); err != nil {
		t.Fatal(err)
	}
	es, err := os.ReadDir(ws)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	if got := strings.Join(names, " "); got != "NETWORK README.md" {
		t.Fatalf("names on disk: %s", got)
	}
	// Two different files whose names differ by case (Linux) stay two files.
	if err := os.WriteFile(filepath.Join(ws, "readme.md"), []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	if st, err := os.ReadDir(ws); err == nil && len(st) == 3 {
		if err := g.Rename("readme.md", "README.md"); !errors.Is(err, ErrExists) {
			t.Fatalf("overwrote another file: %v", err)
		}
	}
}

func FuzzClean(f *testing.F) {
	for _, s := range []string{"a.md", "../x", `a\..\b`, "con.md", "x:y", "ملف.md", "./a//b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		c, err := cleanName(s, false)
		if err != nil {
			return
		}
		if strings.Contains(c, `\`) || strings.HasPrefix(c, "/") || strings.Contains(c, ":") || strings.Contains(c, "\x00") {
			t.Fatalf("%q cleaned to unsafe %q", s, c)
		}
		for _, p := range strings.Split(c, "/") {
			if p == ".." || p == "." || p == "" || strings.HasPrefix(p, ".") || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") {
				t.Fatalf("%q cleaned to %q with bad part %q", s, c, p)
			}
		}
		if again, err := cleanName(c, false); err != nil || again != c {
			t.Fatalf("not stable: %q -> %q -> %q %v", s, c, again, err)
		}
	})
}
