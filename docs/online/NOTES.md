# docs/online

Version: 1.0.0
Code-SHA256: 9a24f9a9cd43589bf6ff7162c02a97e0a6ac2653f2938639ca33eda9e8ed8d9a

**What it does:** Najm online, at https://ahmedelbedfy.github.io/najm-md/online/ and `ar/online/`: the app's window on a web page. Markdown on one side, the finished page on the other, with Open, Save, Download, Copy and Clear, formatting buttons, a quick guide (F1), the app's six themes, counters and five stars.

**Files:** `index.html` (Arabic: `docs/ar/online/index.html`), `online.css`, `online.js` (the page), `look.js` (the kept theme and guide, before the first paint), `stars.js` (its top says how to take the stars out), `direction.js` (Auto, RTL and LTR for the text), `diagrams.js`, `worker.js` (runs Najm's Go code beside the page), share cards. Written by `node internal/online/build.mjs`, don't edit: `editor.js`, `diagram.js`, `licenses.txt`, `look.css` (the app's themes), `najm.wasm.gz`, `najm.wasm.txt`, `wasm_exec.js`, `examples.js`, the `.svg` files, and the parts of both pages between `<!-- example -->` and `<!-- result -->` marks.

**How to change it:** change the English and the Arabic page together, then `bash scripts/notes.sh stamp`. New text for `online.js` goes in both lists at its top. A new line in the quick guide needs only its button in both pages: `data-add` is what it adds, `data-pick` the part to select, `data-in` means inside a line.

**What it promises, and how:** the typed text stays in the page.

| Risk | How it is handled |
|---|---|
| Script in the text | The same cleaning as in the app (majarra-core), then an inert parse, then the policy at the top of the page: scripts only from this site and Athar, none inline. |
| The text leaks through a picture's address | Only pictures written inside the text (`data:`) load. Every other one becomes a line of words. |
| The text leaks through the page's address, which Athar records | Nothing typed is put there. Jumps inside the text are clicks, not links. `#try-NAME` holds only a name from `examples.js`. |
| A hostile diagram | As in the app: Mermaid's strict settings, and the drawing is shown as a picture, where nothing runs or loads. |
| A text that is too heavy | The reading runs in a worker that is stopped after 10 seconds. |
| The text is lost | The page keeps no copy, on purpose. It says so, the browser asks before leaving, the page's own links open beside it, and Clear and Open can be undone. |
| Save harms a file | Only UTF-8 text opens. Line ends are kept. A file that changed outside the page is not written over: Save asks where. Clear lets go of the file. |
| Kept choices | `localStorage` holds only `najm-online-look`, `najm-online-dir`, `najm-online-guide`, `najm-online-told` and the site's `najm-tone`. Never text or file names. |

**Gotchas:** the worker has no page policy of its own (GitHub Pages can't set one), so it switches off its network functions once it has loaded. That is why the page needs no `wasm-unsafe-eval` and no connection to its own site. Opening and saving the same file needs Chrome or Edge on a computer; other browsers, and a page inside a frame, get a file box and a download. `online.js` reaches the editor's own object through the same field CodeMirror's `findFromDOM` uses (`cmTile`), because the packed editor is an exact copy of the app's; check it after a CodeMirror update. `direction.js` does the same for the plugin that gives each line its direction (`view.plugins`, the one with `build` and `decorations`): RTL and LTR put their own lines in its place, with code lines kept left to right, and Auto leaves every line to its first letter except ticked tasks, where the x in the box would count as that letter (`ticked`). If that plugin is ever gone, the editor stays automatic and only the finished page turns.
