package open

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/AhmedElbedfy/majarra-core/format"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pngData(t *testing.T) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestKind(t *testing.T) {
	cases := map[string]string{
		"README.md": ".md", "notes.MARKDOWN": ".markdown", "vpn.md.enc": ".md.enc", "A.Md": ".md",
	}
	for in, want := range cases {
		got, err := Kind(in)
		if err != nil || got != want {
			t.Errorf("Kind(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"a.txt", "md", ".md", "a.md.exe", "a.html", "a.enc", "README"} {
		if _, err := Kind(bad); err == nil {
			t.Errorf("Kind(%q) accepted", bad)
		}
	}
}

func TestCheckPathRefusesDangerousPaths(t *testing.T) {
	for _, p := range []string{
		"", " ", `\\?\C:\docs\a.md`, `\\.\pipe\x.md`, `\??\C:\a.md`, `//?/C:/a.md`,
		`C:\docs\a.md:secret`, `a.md:stream.md`, "a\x00.md", `C:\docs\a.exe`, `C:\docs\a.md.lnk`,
		strings.Repeat("a", 5000) + ".md",
	} {
		if _, err := CheckPath(p); err == nil {
			t.Errorf("CheckPath(%q) accepted", p)
		}
	}
	if runtime.GOOS != "windows" {
		if got, err := CheckPath("/tmp/docs/../docs/README.md"); err != nil || got != "/tmp/docs/README.md" {
			t.Errorf("clean path: %q %v", got, err)
		}
	}
}

func TestLoadRendersSafely(t *testing.T) {
	dir := t.TempDir()
	md := "---\ntitle: Branch VPN runbook\n---\n# VPN\n\nPeer 192.0.2.10\n\n<script>alert(1)</script>\n\n" +
		"<img src=x onerror=alert(1)>\n\n![shot](https://example.com/a.png)\n\n## Steps\n"
	write(t, filepath.Join(dir, "README.md"), []byte(md))
	f, err := Load(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := f.Doc()
	if d.Title != "Branch VPN runbook" || d.Locked || d.Name != "README.md" {
		t.Fatalf("doc = %+v", d)
	}
	low := strings.ToLower(d.HTML)
	for _, bad := range []string{"<script", "onerror", "javascript:"} {
		if strings.Contains(low, bad) {
			t.Errorf("HTML contains %q", bad)
		}
	}
	if d.RemoteImages != 1 || len(d.Headings) != 2 || d.Headings[0].ID != "h-vpn" {
		t.Errorf("remote=%d headings=%+v", d.RemoteImages, d.Headings)
	}
}

func TestLoadTitleFallbacks(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.markdown"), []byte("text only"))
	f, err := Load(filepath.Join(dir, "a.markdown"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if f.Doc().Title != "a" {
		t.Errorf("title %q", f.Doc().Title)
	}
}

func TestLoadRefusesNonMarkdownAndTooLarge(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), []byte("x"))
	if _, err := Load(filepath.Join(dir, "a.txt")); err != ErrNotMarkdown {
		t.Errorf("txt: %v", err)
	}
	write(t, filepath.Join(dir, "big.md"), bytes.Repeat([]byte("a"), MaxDoc+1))
	if _, err := Load(filepath.Join(dir, "big.md")); err != ErrTooLarge {
		t.Errorf("big: %v", err)
	}
	if _, err := Load(filepath.Join(dir, "missing.md")); err == nil {
		t.Error("missing file opened")
	}
}

func TestLockedFile(t *testing.T) {
	dir := t.TempDir()
	enc, err := format.Encrypt([]byte("# secret"), format.Lock{AppKeyID: "k1", AppKey: bytes.Repeat([]byte{7}, 32)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "vpn.md.enc"), enc)
	f, err := Load(filepath.Join(dir, "vpn.md.enc"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if !f.Doc().Locked || f.Doc().HTML != "" || f.Doc().Title != "vpn" {
		t.Errorf("locked doc = %+v", f.Doc())
	}
	write(t, filepath.Join(dir, "fake.md.enc"), []byte("# not encrypted"))
	// Something else, or a damaged locked file: it opens as damaged, because
	// its earlier versions may still be whole.
	fake, err := Load(filepath.Join(dir, "fake.md.enc"))
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	if d := fake.Doc(); !d.Locked || !d.Damaged || d.HTML != "" {
		t.Errorf("fake .md.enc: %+v", d)
	}
}

func TestImages(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs")
	write(t, filepath.Join(dir, "README.md"), []byte("# x"))
	write(t, filepath.Join(dir, "img", "net map.png"), pngData(t))
	write(t, filepath.Join(dir, "fake.png"), []byte("<svg onload=alert(1)>"))
	write(t, filepath.Join(dir, "logo.svg"), []byte("<svg/>"))
	write(t, filepath.Join(root, "outside.png"), pngData(t))
	f, err := Load(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	u, err := f.Image("img/net%20map.png")
	if err != nil || !strings.HasPrefix(u, "data:image/png;base64,") {
		t.Fatalf("image: %q %v", u, err)
	}
	if b, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(u, "data:image/png;base64,")); !bytes.Equal(b, pngData(t)) {
		t.Error("image bytes differ")
	}
	if _, err := f.Image("./img/net map.png?x=1#y"); err != nil {
		t.Errorf("query/fragment: %v", err)
	}
	for _, bad := range []string{
		"../outside.png", "img/../../outside.png", "/etc/passwd", `C:\x.png`, `img\net map.png`,
		"file:///C:/x.png", "https://example.com/a.png", "//host/share/a.png", "fake.png", "logo.svg", "README.md", "",
	} {
		if _, err := f.Image(bad); err == nil {
			t.Errorf("Image(%q) allowed", bad)
		}
	}
}

func TestSymlinkOutsideFolderRefused(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs")
	write(t, filepath.Join(dir, "README.md"), []byte("# x"))
	write(t, filepath.Join(root, "secret", "s.png"), pngData(t))
	write(t, filepath.Join(root, "secret", "s.md"), []byte("# s"))
	if err := os.Symlink(filepath.Join(root, "secret"), filepath.Join(dir, "link")); err != nil {
		t.Skip("symlinks not available:", err)
	}
	f, err := Load(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Image("link/s.png"); err == nil {
		t.Error("image through symlink outside folder loaded")
	}
	if l := f.ResolveLink("link/s.md"); l.Kind != "blocked" {
		t.Errorf("link through symlink: %+v", l)
	}
}

func TestResolveLink(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs")
	write(t, filepath.Join(dir, "README.md"), []byte("# x"))
	write(t, filepath.Join(dir, "sub", "Other.md"), []byte("# o"))
	write(t, filepath.Join(dir, "run.bat"), []byte("x"))
	write(t, filepath.Join(root, "up.md"), []byte("# up"))
	f, err := Load(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	cases := []struct{ href, kind string }{
		{"#h-steps", "anchor"},
		{"https://example.com/x?y=1", "external"},
		{"http://198.51.100.7/admin", "external"},
		{"mailto:noc@example.com", "external"},
		{"sub/Other.md", "doc"},
		{"./sub/Other.md#h-o", "doc"},
		{"../up.md", "blocked"},
		{"missing.md", "blocked"},
		{"run.bat", "blocked"},
		{"javascript:alert(1)", "blocked"},
		{"file:///C:/Windows/win.ini", "blocked"},
		{"ms-settings:", "blocked"},
		{`\\server\share\a.md`, "blocked"},
		{"data:text/html,<script>", "blocked"},
		{"https://user:pw@example.com/", "blocked"},
	}
	for _, c := range cases {
		if got := f.ResolveLink(c.href); got.Kind != c.kind {
			t.Errorf("ResolveLink(%q) = %+v, want %s", c.href, got, c.kind)
		}
	}
	if l := f.ResolveLink("sub/Other.md"); l.Target != filepath.Join(dir, "sub", "Other.md") {
		t.Errorf("doc target %q", l.Target)
	}
}

func TestReload(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	write(t, p, []byte("# One"))
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	write(t, p, []byte("# Two"))
	if err := f.Reload(); err != nil || f.Doc().Title != "Two" {
		t.Fatalf("reload: %v %q", err, f.Doc().Title)
	}
}

func TestMapErrTellsMissingFromBlocked(t *testing.T) {
	if err := mapErr(&fs.PathError{Op: "open", Path: "a.md", Err: fs.ErrNotExist}); err != ErrNotFound {
		t.Errorf("missing file: %v", err)
	}
	if err := mapErr(&fs.PathError{Op: "open", Path: "a.md", Err: fs.ErrPermission}); err != ErrNoAccess {
		t.Errorf("file in use: %v", err)
	}
}
