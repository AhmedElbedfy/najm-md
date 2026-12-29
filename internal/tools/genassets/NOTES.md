# genassets

Version: 1.0.0
Code-SHA256: f6dc2a4d3bfdeb419ff8bbea3d9ca1d5d8be3f495d0b8a5fc46d2c113be282bf

**What it does:** writes generated assets: `frontend/dist/theme.css` and `themes.json` from majarra-core theme, `frontend/dist/licenses.txt` (Najm's license and those of Go, the Go libraries and the packed JS libraries inside najm.exe), and the two pictures in the installer's windows (`installer/dialog.bmp`, `installer/banner.bmp`), drawn around the logo in `build/appicon.png`. The logo and the `.ico` files are finished files that this tool never writes.

**Files:** `main.go`, `installer.go` (installer pictures and the BMP writer), `licenses.go` (asks `go list` what is linked into the Windows program), `genassets_test.go`.

**Interface:** `go run ./internal/tools/genassets` from the repo root.

**How to change it:** change the drawing or theme source, run the tool, commit the outputs. The test fails if outputs are stale, or if an icon lacks a size Windows asks for. A new logo: replace `build/appicon.png`, `build/logo/`, `build/windows/*.ico` and `frontend/dist/icon*.svg` together, then run this and gensyso.

**Gotchas:** after changing `go.mod`, the Go version or the packed editor, run it again: the test compares `licenses.txt`. It stops at a license that is not MIT, BSD or ISC; read that one, check that it fits GPL-3.0, then add it to `fits`. the pictures are scaled with whole numbers only, so every PC writes the same bytes.
