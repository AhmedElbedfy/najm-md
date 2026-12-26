# frontend

Version: 0.2.0
Code-SHA256: d38d02f58e126f8f493d0fc2e65a256efd5d6a31e7c37c4613e7e18b682dc08f

**What it does:** the window's page. Plain HTML, CSS and JavaScript with no build step and no third-party code. Talks to Go only through `/wails/runtime.js` (`Call.ByName`, `Events.On`).

**Files:** `index.html`, `app.js`, `app.css`, `icon.svg`; generated `theme.css`, `themes.json` (don't edit by hand).

**Interface:** calls `viewer.API` methods; listens for `najm:opened`, `najm:focus`, `najm:error`.

**How to change it:** no inline scripts or `style=` attributes (CSP); set styles from JS through `element.style`. Parse document HTML with `DOMParser` before inserting. Every link click goes to Go (`Link`); never set `location` or open windows. Check syntax with `node --check app.js`.

**Gotchas:** Mermaid is shown as text (a renderer would be a new dependency). Theme choice is saved in the window's localStorage.
