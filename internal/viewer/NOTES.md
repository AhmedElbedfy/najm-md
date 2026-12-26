# viewer

Version: 0.2.2
Code-SHA256: dd5e4658265db6188aa6795060ce163305b9afdd7f5f129b3d6b91992a58b5bf

**What it does:** keeps the open tabs (`Core`) and exposes the only methods the page can call (`API`). The page uses tab IDs, never paths.

**Files:** `viewer.go`, `viewer_test.go`.

**Interface:** `Core`: `New`, `SetHost`, `OpenPaths(paths, source)`, `CloseAll`. `API` (bound): `Ready`, `Close`, `Reload`, `Image`, `Link`, `OpenExternal`, `OpenDialog`, `Info`. Events: `najm:opened`, `najm:focus`, `najm:error`. `Host` interface for the shell. `Version`.

**How to change it:** don't add an `API` method that takes a path or folder. Opens before the page is ready are queued and returned by `Ready`. Log every refusal to the activity log.

**Gotchas:** the bound method names are `github.com/AhmedElbedfy/najm-md/internal/viewer.API.<Method>`; renaming the package or type breaks the page. Same file opened twice focuses the existing tab (case-insensitive on Windows).
