package render

import "testing"

// FuzzRender checks that any Markdown renders without panics and that the
// output only ever contains allowed tags, attributes and URLs.
func FuzzRender(f *testing.F) {
	for _, s := range xss {
		f.Add(s)
	}
	f.Add("---\ntitle: x\n---\n# h\n\n| a |\n|---|\n| b |\n\n- [ ] t\n\n[^1]\n\n[^1]: n")
	f.Fuzz(func(t *testing.T, s string) {
		r, err := Render([]byte(s), &Options{MaxSize: 1 << 16})
		if err != nil {
			return
		}
		checkSafe(t, r.HTML)
	})
}
