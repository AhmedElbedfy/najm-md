# docs

Version: 1.0.0
Code-SHA256: bcf2bdd7a5b1690fc360320510c279626bbe43d43261f682fd4ce634cf05e433

**What it does:** Najm's web page, served by GitHub Pages from this folder on `main` (Settings > Pages > Deploy from a branch > `main`, `/docs`), at https://ahmedelbedfy.github.io/najm-md/. The four `.png` files here are the README's pictures.

**Files:** `index.html` (English), `ar/index.html` (Arabic, the same text), `guide/index.html` and `ar/guide/index.html` (how to write Markdown and draw diagrams), `guide/examples.json` (the text of the guide's examples in both languages; Najm online opens them by name), `online/` and `ar/online/` (Najm online, with its own NOTES.md), `privacy.html` (the policy the Microsoft Store asks for), `404.html`, `sitemap.xml`, `google58fc4720d6cef960.html` (shows Google Search Console whose site this is; keep it), `llms.txt`, `assets/` (one stylesheet, `docs.css`, two small scripts, IBM Plex Sans Arabic for text and Readex Pro for headings, both under the SIL Open Font License, pictures, icons, share cards).

**How to change it:** plain HTML and CSS, no build. Two scripts of its own: `assets/theme.js`, the light and dark switch, and `assets/docs.js`, which marks the section being read, closes the menus, copies examples and filters the list of signs. Without them every page still works and follows the system. Change the English and the Arabic page together. On a release, update the version in both pages (button, file names, `softwareVersion`), `llms.txt`, and the dates in `sitemap.xml`. The Microsoft Store address has no language or country in it, so each visitor gets their own. Then run `bash scripts/notes.sh stamp`.

**The menu:** the same four links stand in every page (Home, Guide, Najm online, Download for Windows), twice: in a row from 960 px, and in a `<details>` with a Menu button below that. Only pages go in it. Jumps within a page go in the side panel (`.sidebar`), which the home page and the guide have, and in its copy for phones (`.jump-bar`). Change all eight pages together, and both copies in each.

**Columns on the home page** go by the room beside the panel (`@container`), not by the window.

**Diagrams on the page:** the `assets/diagram-*.svg` files are drawn by Najm's own drawer (`draw` in `frontend/dist/vendor/diagram.js`) in this page's colors, light and dark, English and Arabic. The text stands beside each picture, so after changing a text, draw its two pictures again.

**The guide:** each example stands in `examples.json` and in both guide pages, as text and as result. Change all of them together, and show only what Najm can show: check against majarra-core's `render` and the Mermaid version in `frontend/editor/package.json`.

**Gotchas:** the dark colours stand twice in `docs.css`, for the system's choice and for the switch, and must match. `theme.js` keeps the choice in the browser's local storage, which the privacy page says. the page counts visits with Athar (one script tag, allowed by the policy at the top of each page); Najm, the app, has no counter and makes no network calls, and the page says so. The pictures come from Najm's test run on Linux, so their fonts differ a little from Windows. `robots.txt` has no effect in a subfolder of a `github.io` address, so there is none.
