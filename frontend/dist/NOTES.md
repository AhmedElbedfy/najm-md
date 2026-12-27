# frontend

Version: 0.4.0
Code-SHA256: 9ed7c0f7fd493cf87dc9bd140152d2cc93a0503eb5cec768c97be373c97b2ec9

**What it does:** the window's page. Plain HTML, CSS and JavaScript with no build step. The only third-party code is the packed editor in `vendor/` (from `frontend/editor`), loaded at the first edit. Talks to Go only through `/wails/runtime.js` (`Call.ByName`, `Events.On`).

**Files:** `index.html`, `app.css`, `app.js` (tabs, read view, start), `edit.js` (editor, saving, history), `side.js` (tree, search, trash), `lock.js` (locking, unlocking, passwords, settings, activity log), `base.js` (calls to Go, questions, messages), `icon.svg`; generated `theme.css`, `themes.json` (don't edit by hand).

**Interface:** calls `viewer.API` methods; listens for the `najm:` events. A test fails if the page calls a method that doesn't exist, or a method is never called.

**How to change it:** no inline scripts or `style=` attributes (CSP); set styles from JS through `element.style`. Parse document HTML with `DOMParser` before inserting. Every link click goes to Go (`Link`); never set `location` or open windows. Ask questions with `ask()`: the first button is the safe one and has the focus. Check syntax with `node --check`.

**Gotchas:** when a file locks, `ed.forget` must run: it destroys the editor, its undo steps and the preview, so no text stays on the page. `document.title` stays "Najm", because the browser engine writes page titles to its history file on disk; the window title is set through Wails, and shows a locked file's name, not its heading. A password goes to Go and is wiped from its field; JavaScript can't promise that no copy stays in memory. Mermaid is shown as text (a renderer would be a new dependency). Theme choice is saved in the window's localStorage. Esc in a dialog is handled in `app.js`, not left to the browser: in the first Windows run a dialog stayed open after Esc. Clicking the bar above a document never takes the cursor out of the editor.
