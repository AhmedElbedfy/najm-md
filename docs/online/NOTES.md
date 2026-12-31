# docs/online

Version: 1.0.0
Code-SHA256: 4d111f29707585f0010f5d6e8e8783fa96a8999f08f448d0c54e724d2e88c769

**What it does:** Najm online, at https://ahmedelbedfy.github.io/najm-md/online/ and `ar/online/`: Markdown on one side, the finished page on the other.

**Files:** `index.html` (Arabic: `docs/ar/online/index.html`), `online.css`, `online.js` (the page), `diagrams.js`, `worker.js` (runs Najm's Go code beside the page), share cards. Written by `node internal/online/build.mjs`, don't edit: `editor.js`, `diagram.js`, `licenses.txt`, `najm.wasm.gz`, `najm.wasm.txt`, `wasm_exec.js`, `examples.js`, the `.svg` files, and the parts of both pages between `<!-- example -->`, `<!-- result -->` and `<!-- flow -->` marks.

**How to change it:** change the English and the Arabic page together, then `bash scripts/notes.sh stamp`. New text for `online.js` goes in both lists at its top.

**What it promises, and how:** the typed text stays in the page.

| Risk | How it is handled |
|---|---|
| Script in the text | The same cleaning as in the app (majarra-core), then an inert parse, then the policy at the top of the page: scripts only from this site and Athar, none inline. |
| The text leaks through a picture's address | Only pictures written inside the text (`data:`) load. Every other one becomes a line of words. |
| The text leaks through the page's address, which Athar records | Nothing typed is put there. Jumps inside the text are clicks, not links. `#try-NAME` holds only a name from `examples.js`. |
| A hostile diagram | As in the app: Mermaid's strict settings, and the drawing is shown as a picture, where nothing runs or loads. |
| A text that is too heavy | The reading runs in a worker that is stopped after 10 seconds. |
| The text is lost | It isn't saved, on purpose. The page says so and the browser asks before leaving. |

**Gotchas:** the worker has no page policy of its own (GitHub Pages can't set one), so it switches off its network functions once it has loaded. That is why the page needs no `wasm-unsafe-eval` and no connection to its own site.
