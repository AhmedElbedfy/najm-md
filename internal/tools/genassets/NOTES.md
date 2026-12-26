# genassets

Version: 0.2.2
Code-SHA256: 38c08ef9cb75732eabe95bde882e352d11ba8d46899e4611269d30e7366b5c7c

**What it does:** writes generated assets: `frontend/dist/theme.css` and `themes.json` from majarra-core theme, and the icon (`build/appicon.png`, `build/windows/icon.ico`) drawn in code: gold star on a night-indigo rounded square. Also the two pictures in the installer's windows (`installer/dialog.bmp`, `installer/banner.bmp`).

**Files:** `main.go`, `installer.go` (installer pictures and the BMP writer), `genassets_test.go`.

**Interface:** `go run ./internal/tools/genassets` from the repo root.

**How to change it:** change the drawing or theme source, run the tool, commit the outputs. The test fails if outputs are stale.

**Gotchas:** PNGs and BMPs are compared by pixels with a small tolerance (rounding and added metadata can change bytes).
