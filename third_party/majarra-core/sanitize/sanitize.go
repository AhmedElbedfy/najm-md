// Package sanitize turns untrusted HTML into HTML that is safe to show in
// Najm and Majarra. It is an allow-list: anything not listed is removed.
package sanitize

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	reDir        = regexp.MustCompile(`^(auto|ltr|rtl)$`)
	reHeadingID  = regexp.MustCompile(`^h-[\p{L}\p{N}_-]{1,120}$`)
	reFootnoteID = regexp.MustCompile(`^fn(ref\d*)?:\d{1,5}$`)
	reLangClass  = regexp.MustCompile(`^language-[A-Za-z0-9_+#-]{1,40}$`)
	reAlign      = regexp.MustCompile(`^(left|right|center)$`)
	reCheckbox   = regexp.MustCompile(`^checkbox$`)
	reRemoteCls  = regexp.MustCompile(`^mj-remote-image$`)
	reRemoteSrc  = regexp.MustCompile(`^https?://[^\s"'<>]+$`)
	reFnClass    = regexp.MustCompile(`^(footnotes|footnote-ref|footnote-backref)$`)
	reFnRole     = regexp.MustCompile(`^(doc-endnotes|doc-noteref|doc-backlink)$`)
)

// Policy returns a new copy of the allow-list policy.
//
// Allowed: text formatting, headings, lists, task-list checkboxes (disabled),
// tables, code blocks with a language class, block quotes, links (http,
// https, mailto, relative, #fragment) with rel="nofollow noreferrer",
// local or data:image images, footnotes, dir="auto|ltr|rtl", and the
// remote-image placeholder made by the render package.
//
// Never allowed: scripts, styles, style attributes, event handlers, forms,
// iframes, objects, SVG, MathML, meta/base/link tags, and any URL scheme
// other than the ones above.
func Policy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	p.AllowElements("p", "br", "hr", "em", "strong", "del", "s", "code", "pre", "blockquote",
		"h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "li", "sup", "sub", "kbd", "mark",
		"table", "thead", "tbody", "tr", "th", "td", "div", "section", "span", "a", "img", "input")

	p.AllowAttrs("dir").Matching(reDir).Globally()
	p.AllowAttrs("id").Matching(reHeadingID).OnElements("h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowAttrs("id").Matching(reFootnoteID).OnElements("li", "sup", "a")
	p.AllowAttrs("class").Matching(reLangClass).OnElements("code")
	p.AllowAttrs("class").Matching(reFnClass).OnElements("div", "section", "a")
	p.AllowAttrs("role").Matching(reFnRole).OnElements("div", "section", "a")
	p.AllowAttrs("align").Matching(reAlign).OnElements("th", "td")
	p.AllowAttrs("start").Matching(regexp.MustCompile(`^\d{1,6}$`)).OnElements("ol")

	p.AllowAttrs("type").Matching(reCheckbox).OnElements("input")
	p.AllowAttrs("checked", "disabled").Matching(regexp.MustCompile(`^(|checked|disabled)$`)).OnElements("input")

	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("title").Matching(bluemonday.Paragraph).OnElements("a", "img")
	p.AllowAttrs("src").OnElements("img")
	p.AllowAttrs("alt").Matching(bluemonday.Paragraph).OnElements("img")

	p.AllowAttrs("class").Matching(reRemoteCls).OnElements("span")
	p.AllowAttrs("data-remote-src").Matching(reRemoteSrc).OnElements("span")

	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowRelativeURLs(true)
	p.RequireParseableURLs(true)
	// Only raster data: images. bluemonday's own helper also allows SVG,
	// which can carry scripts, so it is not used.
	p.AllowURLSchemeWithCustomPolicy("data", safeDataImage)
	p.RequireNoFollowOnLinks(true)
	p.RequireNoReferrerOnLinks(true)
	return p
}

var reDataImage = regexp.MustCompile(`^image/(png|jpeg|gif|webp);base64,[A-Za-z0-9+/]+={0,2}$`)

func safeDataImage(u *url.URL) bool {
	return reDataImage.MatchString(strings.TrimSpace(u.Opaque))
}

var shared = Policy()

// HTML returns s with everything outside the allow-list removed.
// It is safe to call from many goroutines.
func HTML(s string) string { return shared.Sanitize(s) }
