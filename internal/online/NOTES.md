# internal/online

Version: 1.0.0
Code-SHA256: 195a4cafc57a5f7548f89b3b151c37c9ffe9b4a8391801ffe0b397b8bc24ca65

**What it does:** builds the files of Najm online (`docs/online`), the page on the website where anyone can type Markdown and see the result. The app doesn't use this folder.

**Files:** `main.go` (majarra-core's render and sanitize as WebAssembly, one function: `najmRender(text)` gives `{html}` or `{error}`), `build.mjs` (builds everything), `najm.mjs` (loads the result in Node), `test.mjs` (hostile texts against the files visitors get), `example.en.md` and `example.ar.md` (the text the page starts with). The guide's examples (`docs/guide/examples.json`) are built in too and open with `online/#try-NAME`.

**How to change it:** run `node internal/online/build.mjs` and `node internal/online/test.mjs`, then commit what changed in `docs/`. Do that after a change to majarra-core's render or sanitize, to `frontend/dist/vendor`, to an example, or to the app's themes (`frontend/dist/theme.css`). CI runs `build.mjs check` and fails when the page and the app are out of step.

**Gotchas:** the Go version is fixed in `build.mjs`, so the same sources give the same file. The limit is 1 MiB of text, not the app's 8. Go's stack in a browser is the browser's, so a text with thousands of quotes inside each other ends the worker; the page says so and starts a new one.
