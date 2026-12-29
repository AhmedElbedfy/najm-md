# sanitize

Version: 0.5.0
Code-SHA256: 1bf2ae1cdb6fb5e064726cb97bb4dad021edc647d42b0f1adfe966abf84fafc2

**What it does:** an allow-list HTML sanitizer (bluemonday) for everything both apps show.

**Files:** `sanitize.go`, `sanitize_test.go`.

**Interface:** `HTML(s) string` (shared policy, safe for many goroutines), `Policy()` (a fresh copy to extend in tests only).

**Allowed:** text formatting, headings with `h-` IDs, lists, disabled task checkboxes, tables with `align`, code with `language-*` class, quotes, footnotes, links (http, https, mailto, relative, #) with `rel="nofollow noreferrer"`, images from relative paths or raster `data:image/(png|jpeg|gif|webp)`, `dir`, and the remote-image placeholder.

**How to change it:** adding an element or attribute is a security change. Add an XSS test for it first, in this package and in render's payload list.

**Gotchas:** bluemonday's own `AllowDataURIImages` also allows SVG, so a stricter check is used. No `style` attributes at all.
