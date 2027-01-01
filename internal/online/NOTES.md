# internal/online

Version: 1.0.0
Code-SHA256: 1016a0688052cc0a9353cfffdfcfefb783173902acab65df5aa1f5dc83bd10ce

**What it does:** builds the files of Najm online (`docs/online`), the page on the website where anyone can type Markdown and see the result. The app doesn't use this folder.

**Files:** `main.go` (majarra-core's render and sanitize as WebAssembly, one function: `najmRender(text)` gives `{html}` or `{error}`), `build.mjs` (builds everything), `najm.mjs` (loads the result in Node), `test.mjs` (hostile texts against the files visitors get), `example.en.md` and `example.ar.md` (the text the page starts with). The guide's examples (`docs/guide/examples.json`) are built in too and open with `online/#try-NAME`.

**How to change it:** run `node internal/online/build.mjs` and `node internal/online/test.mjs`, then commit what changed in `docs/`. Do that after a change to majarra-core's render or sanitize, to `frontend/dist/vendor`, to an example, or to the app's themes (`frontend/dist/theme.css`). CI runs `build.mjs check` and fails when the page and the app are out of step.

**Gotchas:** the Go version is fixed in `build.mjs`, so the same sources give the same file. The limit is 1 MiB of text, not the app's 8. Go's stack in a browser is the browser's, so a text with thousands of quotes inside each other ends the worker; the page says so and starts a new one.
