# theme

Version: 0.5.0
Code-SHA256: d466c4f09dc793be0ace0f4b7f90d84386fd36ac282de0ac370d23dc08776c15

**What it does:** the six shared looks (Plain default, Night, Leaf, Bloom, Sprout, Ocean), each light and dark, as `--mj-*` CSS custom properties.

**Files:** `theme.go`, `theme_test.go`.

**Interface:** `All`, `Get(id)`, `Default`, `CSS()`. In the page: `<html data-mj-theme="leaf" data-mj-mode="auto|light|dark">`.

**How to change it:** edit the tokens, then run the tests. The contrast test checks WCAG AA (4.5:1 text, 3:1 focus ring) for text, muted text, links, button text, status colors, the top bar and the selected file, and 3:1 for the edge of a box you type in (`ctl`) and the unsaved dot, on every background, in both modes. `line` is decoration only: never the only sign of where a control is.

**Gotchas:** fonts are named, not loaded; each app bundles its own font files (no remote fonts). App icons never change with the theme. Night's light accent is darker than in the Najm prototype (#8a5200) to pass contrast.
