# theme

Version: 0.3.0
Code-SHA256: b81e16ba22d143f5f0ed65281f5fedfcb89ba039dc5f9375f7e777b28fe13790

**What it does:** the five shared looks (Night default, Leaf, Bloom, Sprout, Ocean), each light and dark, as `--mj-*` CSS custom properties.

**Files:** `theme.go`, `theme_test.go`.

**Interface:** `All`, `Get(id)`, `Default`, `CSS()`. In the page: `<html data-mj-theme="leaf" data-mj-mode="auto|light|dark">`.

**How to change it:** edit the tokens, then run the tests. The contrast test checks WCAG AA (4.5:1 text, 3:1 focus ring) for text, muted text, links, button text, status colors and the top bar, on every background, in both modes.

**Gotchas:** fonts are named, not loaded; each app bundles its own font files (no remote fonts). App icons never change with the theme. Night's light accent is darker than in the Najm prototype (#8a5200) to pass contrast.
