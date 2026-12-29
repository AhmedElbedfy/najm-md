// Package nonet holds one test: Najm's own code (outside tests) must not
// make network connections. CI runs it with every other test.
package nonet

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Imports Najm's code may never use.
var bannedImports = map[string]bool{
	"net/smtp": true, "net/rpc": true, "net/http/httputil": true, "net/http/cookiejar": true,
	"crypto/tls": true, "golang.org/x/net/websocket": true, "github.com/coder/websocket": true,
	"github.com/wailsapp/wails/v3/pkg/updater": true,
}

// Calls Najm's code may never make (package name, function or type).
var bannedCalls = map[string]map[string]bool{
	"net":  {"Dial": true, "DialTimeout": true, "DialTCP": true, "DialUDP": true, "DialIP": true, "DialUnix": true, "Listen": true, "ListenTCP": true, "ListenUDP": true, "ListenPacket": true, "Dialer": true, "ListenConfig": true, "LookupHost": true, "LookupIP": true, "ResolveTCPAddr": true},
	"http": {"Get": true, "Post": true, "PostForm": true, "Head": true, "NewRequest": true, "NewRequestWithContext": true, "Client": true, "DefaultClient": true, "Transport": true, "DefaultTransport": true, "ListenAndServe": true, "ListenAndServeTLS": true, "Serve": true, "Server": true},
}

func TestNoNetworkInNajmCode(t *testing.T) {
	root := filepath.Join("..", "..")
	checked := map[string]bool{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			n := d.Name()
			if n == ".git" || n == "frontend" || n == "node_modules" || (strings.HasPrefix(n, ".") && p != root) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		checked[filepath.ToSlash(rel)] = true
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, src, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		names := map[string]string{} // local name -> import path
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			if bannedImports[path] {
				t.Errorf("%s imports %s", p, path)
			}
			name := filepath.Base(path)
			if im.Name != nil {
				name = im.Name.Name
			}
			names[name] = path
		}
		full, err := parser.ParseFile(token.NewFileSet(), p, src, 0)
		if err != nil {
			return err
		}
		ast.Inspect(full, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			pkg := names[id.Name]
			short := map[string]string{"net": "net", "net/http": "http"}[pkg]
			if short != "" && bannedCalls[short][sel.Sel.Name] {
				t.Errorf("%s uses %s.%s (Najm must not use the network)", p, id.Name, sel.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Najm's own code, and the majarra-core copy that ships inside najm.exe.
	for _, must := range []string{
		"main.go", "internal/open/open.go", "internal/viewer/viewer.go", "internal/shell/shell.go",
		"internal/activity/activity.go", "internal/viewer/edit.go", "internal/viewer/space.go", "internal/workspace/watch_windows.go", "third_party/majarra-core/render/render.go", "third_party/majarra-core/fsguard/fsguard.go",
	} {
		if !checked[must] {
			t.Errorf("%s was not checked; is the walk broken?", must)
		}
	}
}

// The page must not reference anything outside the app. That includes the
// packed editor library.
func TestFrontendHasNoRemoteURLs(t *testing.T) {
	dir := filepath.Join("..", "..", "frontend", "dist")
	seen := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		seen[rel] = true
		if rel == "vendor/LICENSES.txt" || rel == "licenses.txt" { // plain text, shown as text
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		// XML namespaces are identifiers, not requests (SVG, and the C2PA
		// provenance namespace some tools add to generated files).
		s = strings.ReplaceAll(s, "http://www.w3.org/2000/svg", "")
		s = strings.ReplaceAll(s, "http://c2pa.org/manifest", "")
		if rel == "vendor/diagram.js" {
			// Mermaid's help texts for a mistake in a link. They are shown as
			// text; every other address in the file still fails this test.
			for _, help := range []string{"click A \"https://example.com\"", "click Shape href \"https://example.com\"", "href \"https://…\""} {
				s = strings.ReplaceAll(s, help, "")
			}
		}
		for _, bad := range []string{"http://", "https://", "//cdn", "fetch(\"http", "XMLHttpRequest", "WebSocket", "EventSource", "sendBeacon", "eval(", "new Function"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s contains %q", rel, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"index.html", "app.js", "edit.js", "side.js", "base.js", "tools.js", "diagrams.js", "icons.js", "vendor/editor.js", "vendor/diagram.js", "vendor/LICENSES.txt"} {
		if !seen[must] {
			t.Errorf("%s was not checked", must)
		}
	}
}
