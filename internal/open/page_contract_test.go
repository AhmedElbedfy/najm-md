package open

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The page reads headings as level, text and id. With other names the
// contents panel is empty (v0.2.0 bug).
func TestDocumentJSONMatchesPage(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.md")
	if err := os.WriteFile(p, []byte("# One\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := json.Marshal(f.Doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"headings":[{"level":1,"text":"One","id":"h-one"}]`) {
		t.Errorf("headings JSON changed: %s", b)
	}
}

// Without this rule the welcome screen covers every opened document
// (v0.2.0 bug): .empty and .locked set display, which beats [hidden].
func TestHiddenRule(t *testing.T) {
	b, err := os.ReadFile("../../frontend/dist/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "[hidden]{display:none!important}") {
		t.Error("app.css must keep [hidden]{display:none!important}")
	}
}
