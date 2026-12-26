# genassets

Version: 0.2.0
Code-SHA256: 3b8cba85c2690bf3e0352c51979c07ebc1a702223b570530f54ae5f9c9725bb5

**What it does:** writes generated assets: `frontend/dist/theme.css` and `themes.json` from majarra-core theme, and the icon (`build/appicon.png`, `build/windows/icon.ico`) drawn in code: gold star on a night-indigo rounded square.

**Files:** `main.go`, `genassets_test.go`.

**Interface:** `go run ./internal/tools/genassets` from the repo root.

**How to change it:** change the drawing or theme source, run the tool, commit the outputs. The test fails if outputs are stale.

**Gotchas:** PNGs are compared by pixels with a small tolerance (rounding and added metadata can change bytes).
