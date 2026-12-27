package open

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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
	b, err := json.Marshal(f.Doc())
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

// Every method the page calls must exist, with the right number of values:
// a typo would show only when someone presses that button.
func TestPageCallsRealMethods(t *testing.T) {
	src := ""
	for _, f := range []string{"viewer.go", "edit.go", "lock.go", "space.go"} {
		b, err := os.ReadFile("../viewer/" + f)
		if err != nil {
			t.Fatal(err)
		}
		src += string(b)
	}
	methods := map[string]int{}
	for _, m := range regexp.MustCompile(`func \(a \*API\) ([A-Z]\w*)\(([^)]*)\)`).FindAllStringSubmatch(src, -1) {
		n := 0
		if strings.TrimSpace(m[2]) != "" {
			n = strings.Count(m[2], ",") + 1
		}
		methods[m[1]] = n
	}
	called := map[string]bool{}
	for _, f := range []string{"app.js", "edit.js", "lock.js", "side.js", "tools.js", "diagrams.js", "icons.js"} {
		b, err := os.ReadFile("../../frontend/dist/" + f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`\bapi\("(\w+)"`).FindAllStringSubmatchIndex(string(b), -1) {
			name := string(b[m[2]:m[3]])
			called[name] = true
			want, ok := methods[name]
			if !ok {
				t.Errorf("%s calls %s, which isn't in viewer.API", f, name)
				continue
			}
			if got := args(string(b[m[3]+1:])); got != want {
				t.Errorf("%s calls %s with %d values, it takes %d", f, name, got, want)
			}
		}
	}
	for name := range methods {
		if !called[name] {
			t.Errorf("viewer.API.%s is open to the page but never used; remove it", name)
		}
	}
}

// args counts the values up to the bracket that ends the call.
func args(s string) int {
	n, depth := 0, 0
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				return n
			}
			depth--
		case ',':
			if depth == 0 {
				n++
			}
		}
	}
	return n
}
