# frontend/editor

Version: 0.5.0
Code-SHA256: 1aa6c372dc90b4700afcb5a8b7e18025d5f9e81734da3c57161c5e6e8c498cf0

**What it does:** packs CodeMirror 6 into `frontend/dist/vendor/editor.js` and Mermaid 13 into `vendor/diagram.js`, with their licenses in `LICENSES.txt`. The rest of Najm needs no npm: the packed file is committed.

**Files:** `editor.js` (Najm's editor on top of CodeMirror), `markdown.js` (the Markdown it colors), `format.js` (the formatting buttons), `count.js` (words), `diagram.js` (Mermaid with Najm's fixed settings), `test.mjs` (`npm test`), `build.mjs`, `package.json` and `package-lock.json` (exact versions).

**Interface:** `create(host, {onChange, onScroll})` returns `state`, `show`, `current`, `text`, `replace`, `focus`, `ratio`, `line`, `measure`, `format`, `active`, `info`, `find`. `diagram.js` gives `draw(text, look)`: the drawing as SVG text with its size, or an error with a line.

**How to change it:** edit `editor.js`, then `npm ci --ignore-scripts && npm run build`, and commit the result. CI builds it again and fails if a single byte differs. A new library needs Ahmed's yes; `build.mjs` refuses anything that isn't MIT.

**Gotchas:** the editor lives in a shadow root. Outside one, CodeMirror adds inline `<style>` elements, which the CSP blocks. `spellcheck`, `writingsuggestions` and `translate` stay off: in some browsers those send text to a service.
