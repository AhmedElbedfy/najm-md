# render

Version: 0.5.0
Code-SHA256: 33c842fd1df8c46efc7185a1aa019ddbf8278d3dc80b48a785f94460cd760d2d

**What it does:** Markdown to sanitized HTML with goldmark (GFM tables, task lists, strikethrough, autolinks, footnotes). Adds `dir="auto"` to text blocks so Arabic reads right to left. Collects headings for a table of contents, reads front matter, and swaps remote images for a placeholder.

**Files:** `render.go` (Render, AST transformer, heading IDs), `frontmatter.go`, `render_test.go` (XSS payload suite and a browser-style output checker), `fuzz_test.go`.

**Interface:** `Render(src, *Options) (*Result, error)`, `Result{HTML, Headings, FrontMatter, RemoteImages}`, `ParseFrontMatter(src)`, `ErrTooLarge`.

**How apps use it:** insert `Result.HTML` as HTML; treat every other field as text and escape it. Remote images arrive as `<span class="mj-remote-image" data-remote-src="...">`: the app may offer "Load once" and fetch only after a click. Local image `src` values are relative paths: resolve them through fsguard (v0.3) before loading.

**Gotchas:** raw HTML in Markdown is dropped on purpose. Heading IDs always start with `h-` so a heading can't clobber page globals. The output always passes through `sanitize.HTML`; never skip it. Default size limit is 8 MiB (about 1 s to render on the cloud test box).
