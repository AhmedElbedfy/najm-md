package render

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

// allowed lists every tag and attribute the output may contain. The test
// parses the output like a browser does and fails on anything else.
var allowed = map[string]map[string]bool{
	"p": {"dir": true}, "br": {}, "hr": {}, "em": {}, "strong": {}, "del": {}, "s": {}, "code": {"class": true},
	"pre": {}, "blockquote": {"dir": true}, "ul": {"dir": true}, "ol": {"dir": true, "start": true}, "li": {"dir": true, "id": true},
	"h1": {"id": true, "dir": true}, "h2": {"id": true, "dir": true}, "h3": {"id": true, "dir": true},
	"h4": {"id": true, "dir": true}, "h5": {"id": true, "dir": true}, "h6": {"id": true, "dir": true},
	"table": {}, "thead": {}, "tbody": {}, "tr": {}, "th": {"align": true}, "td": {"align": true},
	"a":   {"href": true, "rel": true, "class": true, "role": true, "id": true, "title": true},
	"img": {"src": true, "alt": true, "title": true}, "input": {"type": true, "checked": true, "disabled": true},
	"sup": {"id": true}, "div": {"class": true, "role": true}, "section": {"class": true, "role": true},
	"span": {"class": true, "data-remote-src": true}, "sub": {}, "kbd": {}, "mark": {},
}

var (
	reScheme     = regexp.MustCompile(`^([a-z][a-z0-9+.\-]*):`)
	reRasterData = regexp.MustCompile(`^data:image/(png|jpeg|gif|webp);base64,`)
)

// browserURL cleans a URL the way a browser does before reading its scheme:
// strip leading and trailing C0 controls and spaces, drop tabs and newlines.
func browserURL(v string) string {
	v = strings.TrimFunc(v, func(r rune) bool { return r <= 0x20 })
	v = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(v)
	return strings.ToLower(v)
}

func scheme(v string) string {
	if m := reScheme.FindStringSubmatch(v); m != nil {
		return m[1]
	}
	return ""
}

func checkSafe(t *testing.T, out string) {
	t.Helper()
	z := html.NewTokenizer(strings.NewReader(out))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		tok := z.Token()
		attrs, ok := allowed[tok.Data]
		if !ok {
			t.Fatalf("tag <%s> not allowed in output:\n%s", tok.Data, out)
		}
		for _, a := range tok.Attr {
			if !attrs[a.Key] {
				t.Fatalf("attribute %s on <%s> not allowed:\n%s", a.Key, tok.Data, out)
			}
			v := browserURL(a.Val)
			if a.Key == "href" || a.Key == "src" || a.Key == "data-remote-src" {
				sch := scheme(v)
				okScheme := sch == "" || sch == "http" || sch == "https" || sch == "mailto" ||
					(sch == "data" && a.Key == "src" && reRasterData.MatchString(v))
				if !okScheme || (a.Key == "data-remote-src" && sch != "http" && sch != "https") {
					t.Fatalf("unsafe URL %q in %s:\n%s", a.Val, a.Key, out)
				}
			}
			if tok.Data == "img" && a.Key == "src" && (strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "//")) {
				t.Fatalf("remote image loaded directly: %s", a.Val)
			}
			if tok.Data == "input" && a.Key == "type" && v != "checkbox" {
				t.Fatalf("input type %s", v)
			}
		}
	}
}

var xss = []string{
	"<script>alert(1)</script>",
	"<img src=x onerror=alert(1)>",
	"[click](javascript:alert(1))",
	"[click](JAVASCRIPT:alert(1))",
	"[click](java\tscript:alert(1))",
	"[click](&#106;avascript:alert(1))",
	"[click](data:text/html;base64,PHNjcmlwdD4=)",
	"[click](vbscript:msgbox)",
	"[click](file:///C:/Windows/win.ini)",
	"<javascript:alert(1)>",
	"[ref]\n\n[ref]: javascript:alert(1)",
	"![x](javascript:alert(1))",
	"![x](data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=)",
	"![x](https://tracker.example/pixel.gif)",
	"![x](//tracker.example/pixel.gif)",
	"<iframe src=https://example.com></iframe>",
	"<svg/onload=alert(1)>",
	"<details open ontoggle=alert(1)>",
	"<noscript><p title=\"</noscript><img src=x onerror=alert(1)>\">",
	"```\"><img src=x onerror=alert(1)>\ncode\n```",
	"```js onclick=alert(1)\ncode\n```",
	"| a |\n|---|\n| <img src=x onerror=alert(1)> |",
	"Note[^1]\n\n[^1]: <script>alert(1)</script>",
	"# location\n\n# document\n\n# __proto__",
	"<style>*{display:none}</style>",
	"[x](https://example.com \"title\\\" onmouseover=alert(1)\")",
	"<a href=\"https://example.com\" onclick=\"alert(1)\">x</a>",
	"- [x] <input type=text autofocus onfocus=alert(1)>",
	"<!-- --><script>alert(1)</script> -->",
	"<form action=https://evil.example><button>x</button></form>",
	"![a\" onerror=\"alert(1)](https://example.com/a.png)",
	"![a](https://example.com/a.png\" onerror=\"alert(1))",
}

func TestXSSPayloads(t *testing.T) {
	for _, p := range xss {
		r, err := Render([]byte(p), nil)
		if err != nil {
			t.Fatalf("%q: %v", p, err)
		}
		checkSafe(t, r.HTML)
		low := strings.ToLower(r.HTML)
		for _, bad := range []string{"<script", "<iframe", "<svg", "<style", "<img src=x"} {
			if strings.Contains(low, bad) {
				t.Errorf("%q produced %q", p, r.HTML)
			}
		}
	}
}

func TestFeatures(t *testing.T) {
	src := "---\ntitle: VPN runbook\ntype: how-to\nvendor: Fortinet\ntags: [vpn, fortigate]\nowner: netops\nreviewed: 2026-12-01\nsensitivity: Internal\nsite: lab\n---\n" +
		"# IPsec failover\n\n## الخطوات\n\n## Steps\n\n## Steps\n\n| a | b |\n|:--|--:|\n| 1 | 2 |\n\n- [x] done\n- [ ] todo\n\n" +
		"```fortios\nget vpn ipsec tunnel summary\n```\n\nSee [docs](https://docs.example.com) and https://example.org.\n\n" +
		"![shot](https://example.com/a.png) ![local](img/a.png)\n\nNote[^1].\n\n[^1]: A footnote.\n"
	r, err := Render([]byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	checkSafe(t, r.HTML)
	for _, want := range []string{
		`<h1 id="h-ipsec-failover" dir="auto">`, `id="h-الخطوات"`, `id="h-steps"`, `id="h-steps-1"`,
		`<th align="left">`, `<input checked="" disabled="" type="checkbox"`, `class="language-fortios"`,
		`href="https://docs.example.com" rel="nofollow noreferrer"`, `href="https://example.org"`,
		`data-remote-src="https://example.com/a.png"`, `Remote image: shot`, `src="img/a.png"`,
		`class="footnote-ref"`, `<p dir="auto">`,
	} {
		if !strings.Contains(r.HTML, want) {
			t.Errorf("missing %s in\n%s", want, r.HTML)
		}
	}
	if strings.Contains(r.HTML, "title: VPN") {
		t.Error("front matter rendered into the page")
	}
	fm := r.FrontMatter
	if fm.Title != "VPN runbook" || fm.Type != "how-to" || fm.Vendor != "Fortinet" || len(fm.Tags) != 2 ||
		fm.Owner != "netops" || fm.Reviewed != "2026-12-01" || fm.Sensitivity != "internal" || fm.Other["site"] != "lab" {
		t.Errorf("front matter %+v", fm)
	}
	if len(r.Headings) != 4 || r.Headings[1].Text != "الخطوات" || r.Headings[3].ID != "h-steps-1" || r.Headings[0].Level != 1 {
		t.Errorf("headings %+v", r.Headings)
	}
	if len(r.RemoteImages) != 1 || r.RemoteImages[0] != "https://example.com/a.png" {
		t.Errorf("remote images %v", r.RemoteImages)
	}
}

func TestFrontMatterListAndMissingEnd(t *testing.T) {
	fm, body := ParseFrontMatter([]byte("---\ntags:\n  - a\n  - b\ntitle: 'Quoted'\n---\nbody"))
	if len(fm.Tags) != 2 || fm.Title != "Quoted" || string(body) != "body" {
		t.Errorf("%+v %q", fm, body)
	}
	src := []byte("---\ntitle: never closed\n# Heading")
	if fm, body := ParseFrontMatter(src); fm.Title != "" || string(body) != string(src) {
		t.Errorf("unclosed block parsed: %+v", fm)
	}
	if _, body := ParseFrontMatter([]byte("# no front matter")); string(body) != "# no front matter" {
		t.Error("body changed")
	}
}

func TestRawHTMLDropped(t *testing.T) {
	r, _ := Render([]byte("Hello <b>bold</b> <div>block</div>"), nil)
	if strings.Contains(r.HTML, "<b>") || strings.Contains(r.HTML, "<div>block") {
		t.Errorf("raw HTML passed through: %s", r.HTML)
	}
}

// Many identical headings used to make ID generation quadratic.
func TestManyDuplicateHeadingsFast(t *testing.T) {
	src := strings.Repeat("## Heading\n\ntext\n\n", 20000)
	start := time.Now()
	r, err := Render([]byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("took %v", d)
	}
	if last := r.Headings[len(r.Headings)-1].ID; last != "h-heading-19999" {
		t.Fatalf("last id %s", last)
	}
}

func TestTooLarge(t *testing.T) {
	if _, err := Render(make([]byte, 101), &Options{MaxSize: 100}); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestArabicDirection(t *testing.T) {
	r, _ := Render([]byte("مراجعة سياسات الجدار الناري\n\n- بند أول"), nil)
	if strings.Count(r.HTML, `dir="auto"`) < 3 {
		t.Errorf("dir=auto missing: %s", r.HTML)
	}
}
