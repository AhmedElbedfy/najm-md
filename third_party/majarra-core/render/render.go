// Package render converts Markdown to safe HTML for Najm and Majarra.
//
// Raw HTML in the Markdown is never passed through. The output always goes
// through the sanitize package, so the result is safe to insert into a page
// that also has a strict Content-Security-Policy.
package render

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/AhmedElbedfy/majarra-core/sanitize"
)

// DefaultMaxSize is the largest Markdown source Render accepts.
const DefaultMaxSize = 8 << 20

// ErrTooLarge is returned when the source is bigger than the limit.
var ErrTooLarge = errors.New("render: document is too large")

// Heading is one entry for a table of contents.
type Heading struct {
	Level int
	Text  string
	ID    string
}

// Result is a rendered document. HTML is sanitized. All other fields are
// plain text: escape them before putting them in a page.
type Result struct {
	HTML         string
	Headings     []Heading
	FrontMatter  FrontMatter
	RemoteImages []string // http(s) images that were replaced by placeholders
}

// Options change how Render works. The zero value is the safe default.
type Options struct {
	MaxSize int // 0 means DefaultMaxSize
}

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.Strikethrough,
		extension.Linkify,
		extension.TaskList,
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
		extension.Footnote,
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized(&transformer{}, 1000)),
	),
	// Raw HTML is left out by default (no html.WithUnsafe), on purpose.
)

// Render converts Markdown to sanitized HTML.
func Render(src []byte, opt *Options) (*Result, error) {
	max := DefaultMaxSize
	if opt != nil && opt.MaxSize > 0 {
		max = opt.MaxSize
	}
	if len(src) > max {
		return nil, ErrTooLarge
	}
	fm, body := ParseFrontMatter(src)
	res := &Result{FrontMatter: fm}
	ctx := parser.NewContext(parser.WithIDs(newIDs()))
	ctx.Set(resultKey, res)
	doc := md.Parser().Parse(text.NewReader(body), parser.WithContext(ctx))
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, body, doc); err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	res.HTML = sanitize.HTML(buf.String())
	return res, nil
}

var resultKey = parser.NewContextKey()

// transformer adds dir="auto" to text blocks, collects headings, and swaps
// remote images for a placeholder the app can offer to load once.
type transformer struct{}

func (t *transformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	res, _ := pc.Get(resultKey).(*Result)
	src := reader.Source()
	var remote []*ast.Image
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Paragraph, *ast.Blockquote, *ast.ListItem, *ast.List:
			n.SetAttributeString("dir", []byte("auto"))
		case *ast.Heading:
			n.SetAttributeString("dir", []byte("auto"))
			if res != nil {
				id := ""
				if a, ok := v.AttributeString("id"); ok {
					if b, ok := a.([]byte); ok {
						id = string(b)
					}
				}
				res.Headings = append(res.Headings, Heading{Level: v.Level, Text: plainText(v, src), ID: id})
			}
		case *ast.Image:
			d := string(v.Destination)
			if isRemote(d) {
				remote = append(remote, v)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, img := range remote {
		d := string(img.Destination)
		if res != nil {
			res.RemoteImages = append(res.RemoteImages, d)
		}
		alt := plainText(img, src)
		if alt == "" {
			alt = "image"
		}
		ph := ast.NewString([]byte(`<span class="mj-remote-image" data-remote-src="` + escapeAttr(d) + `">` + escapeText("Remote image: "+alt) + `</span>`))
		ph.SetCode(true) // written as-is; the values above are escaped and the sanitizer runs after
		img.Parent().ReplaceChild(img.Parent(), img, ph)
	}
}

func isRemote(d string) bool {
	l := strings.ToLower(strings.TrimSpace(d))
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "//")
}

func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch t := c.(type) {
			case *ast.Text:
				b.Write(t.Segment.Value(src))
				if t.SoftLineBreak() {
					b.WriteByte(' ')
				}
			case *ast.String:
				b.Write(t.Value)
			case *ast.CodeSpan:
				for x := t.FirstChild(); x != nil; x = x.NextSibling() {
					if tx, ok := x.(*ast.Text); ok {
						b.Write(tx.Segment.Value(src))
					}
				}
				return ast.WalkSkipChildren, nil
			}
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

var attrEsc = strings.NewReplacer(`&`, "&amp;", `<`, "&lt;", `>`, "&gt;", `"`, "&quot;", `'`, "&#39;")

func escapeAttr(s string) string { return attrEsc.Replace(s) }
func escapeText(s string) string { return attrEsc.Replace(s) }

// ids makes heading IDs that always start with "h-", keep Arabic and other
// letters, and never repeat. The prefix stops headings from clobbering page
// globals such as "location" or "document".
type ids struct {
	used map[string]bool
	next map[string]int // next suffix to try for each base, keeps this linear
}

func newIDs() *ids { return &ids{used: map[string]bool{}, next: map[string]int{}} }

func (s *ids) Generate(value []byte, _ ast.NodeKind) []byte {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(string(value)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
		if b.Len() > 100 {
			break
		}
	}
	base := "h-" + strings.Trim(b.String(), "-")
	if base == "h-" {
		base = "h-section"
	}
	id := base
	for s.used[id] {
		s.next[base]++
		id = fmt.Sprintf("%s-%d", base, s.next[base])
	}
	s.used[id] = true
	return []byte(id)
}

func (s *ids) Put(value []byte) { s.used[string(value)] = true }
