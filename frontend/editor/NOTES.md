# frontend/editor

Version: 0.3.0
Code-SHA256: 4cb99ecc118684e37a24d332f36a584579ea026145646aae991ec5b568ae6f56

**What it does:** packs CodeMirror 6 into `frontend/dist/vendor/editor.js`, with its licenses in `LICENSES.txt`. The rest of Najm needs no npm: the packed file is committed.

**Files:** `editor.js` (Najm's editor on top of CodeMirror), `build.mjs`, `package.json` and `package-lock.json` (exact versions).

**Interface:** `create(host, {onChange, onScroll})` returns `state`, `show`, `current`, `text`, `replace`, `focus`, `ratio`, `line`.

**How to change it:** edit `editor.js`, then `npm ci --ignore-scripts && npm run build`, and commit the result. CI builds it again and fails if a single byte differs. A new library needs Ahmed's yes; `build.mjs` refuses anything that isn't MIT.

**Gotchas:** the editor lives in a shadow root. Outside one, CodeMirror adds inline `<style>` elements, which the CSP blocks. `spellcheck`, `writingsuggestions` and `translate` stay off: in some browsers those send text to a service.
