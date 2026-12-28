# genassets

Version: 1.0.0
Code-SHA256: e1d51ca7bd86e8740ae035f0d571c16961478afac2f5a5798c35799abf491f37

**What it does:** writes generated assets: `frontend/dist/theme.css` and `themes.json` from majarra-core theme, and the two pictures in the installer's windows (`installer/dialog.bmp`, `installer/banner.bmp`), drawn around the logo in `build/appicon.png`. The logo and the `.ico` files are finished files that this tool never writes.

**Files:** `main.go`, `installer.go` (installer pictures and the BMP writer), `genassets_test.go`.

**Interface:** `go run ./internal/tools/genassets` from the repo root.

**How to change it:** change the drawing or theme source, run the tool, commit the outputs. The test fails if outputs are stale, or if an icon lacks a size Windows asks for. A new logo: replace `build/appicon.png`, `build/logo/`, `build/windows/*.ico` and `frontend/dist/icon*.svg` together, then run this and gensyso.

**Gotchas:** the pictures are scaled with whole numbers only, so every PC writes the same bytes.
