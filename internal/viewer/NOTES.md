# viewer

Version: 0.2.1
Code-SHA256: 0829fc7e46336c07584bd7a5b78e8005af78a6d9e18f4b246eb1c7b7a308a7e0

**What it does:** keeps the open tabs (`Core`) and exposes the only methods the page can call (`API`). The page uses tab IDs, never paths.

**Files:** `viewer.go`, `viewer_test.go`.

**Interface:** `Core`: `New`, `SetHost`, `OpenPaths(paths, source)`, `CloseAll`. `API` (bound): `Ready`, `Close`, `Reload`, `Image`, `Link`, `OpenExternal`, `OpenDialog`, `Info`. Events: `najm:opened`, `najm:focus`, `najm:error`. `Host` interface for the shell. `Version`.

**How to change it:** don't add an `API` method that takes a path or folder. Opens before the page is ready are queued and returned by `Ready`. Log every refusal to the activity log.

**Gotchas:** the bound method names are `github.com/AhmedElbedfy/najm-md/internal/viewer.API.<Method>`; renaming the package or type breaks the page. Same file opened twice focuses the existing tab (case-insensitive on Windows).
