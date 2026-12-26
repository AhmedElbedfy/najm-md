package open

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// A junction needs no admin rights, so it is the likeliest way out of the
// document's folder on Windows. Symlinks are covered in open_test.go.
func TestJunctionOutsideFolderRefused(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs")
	write(t, filepath.Join(dir, "README.md"), []byte("# x"))
	write(t, filepath.Join(root, "secret", "s.png"), pngData(t))
	write(t, filepath.Join(root, "secret", "s.md"), []byte("# s"))
	out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(dir, "link"), filepath.Join(root, "secret")).CombinedOutput()
	if err != nil {
		t.Fatalf("mklink /J: %v: %s", err, out)
	}
	f, err := Load(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Image("link/s.png"); err == nil {
		t.Error("image through a junction outside the folder loaded")
	}
	if l := f.ResolveLink("link/s.md"); l.Kind != "blocked" {
		t.Errorf("link through a junction: %+v", l)
	}
}
