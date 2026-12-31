# docs

Version: 1.0.0
Code-SHA256: 3111469664ef747a11f8748f3e4922063c7bb5f1d08e1cd35eec2c5383baed6c

**What it does:** Najm's web page, served by GitHub Pages from this folder on `main` (Settings > Pages > Deploy from a branch > `main`, `/docs`), at https://ahmedelbedfy.github.io/najm-md/. The four `.png` files here are the README's pictures.

**Files:** `index.html` (English), `ar/index.html` (Arabic, the same text), `guide/index.html` and `ar/guide/index.html` (how to write Markdown and draw diagrams), `guide/examples.json` (the text of the guide's examples in both languages; Najm online opens them by name), `online/` and `ar/online/` (Najm online, with its own NOTES.md), `privacy.html` (the policy the Microsoft Store asks for), `404.html`, `sitemap.xml`, `llms.txt`, `assets/` (one stylesheet, one small script, IBM Plex Sans Arabic for text and Readex Pro for headings, both under the SIL Open Font License, pictures, icons, share cards).

**How to change it:** plain HTML and CSS, no build. The only script of its own is `assets/theme.js`, the light and dark switch; without it the page follows the system. Change the English and the Arabic page together. On a release, update the version in both pages (button, file names, `softwareVersion`), `llms.txt`, and the dates in `sitemap.xml`. The Microsoft Store address has no language or country in it, so each visitor gets their own. Then run `bash scripts/notes.sh stamp`.

**Diagrams on the page:** the `assets/diagram-*.svg` files are drawn by Najm's own drawer (`draw` in `frontend/dist/vendor/diagram.js`) in this page's colors, light and dark, English and Arabic. The text stands beside each picture, so after changing a text, draw its two pictures again.

**The guide:** each example stands in `examples.json` and in both guide pages, as text and as result. Change all of them together, and show only what Najm can show: check against majarra-core's `render` and the Mermaid version in `frontend/editor/package.json`.

**Gotchas:** the dark colours stand twice in `site.css`, for the system's choice and for the switch, and must match. `theme.js` keeps the choice in the browser's local storage, which the privacy page says. the page counts visits with Athar (one script tag, allowed by the policy at the top of each page); Najm, the app, has no counter and makes no network calls, and the page says so. The pictures come from Najm's test run on Linux, so their fonts differ a little from Windows. `robots.txt` has no effect in a subfolder of a `github.io` address, so there is none.
