# viewer

Version: 0.2.1
Code-SHA256: c9f6cc2175a787d0e8ae534df9162a16421dca08e5de2f80b5348b7f0fff81ad

**What it does:** keeps the open tabs (`Core`) and exposes the only methods the page can call (`API`). The page uses tab IDs, never paths.

**Files:** `viewer.go`, `viewer_test.go`.

**Interface:** `Core`: `New`, `SetHost`, `OpenPaths(paths, source)`, `CloseAll`. `API` (bound): `Ready`, `Close`, `Reload`, `Image`, `Link`, `OpenExternal`, `OpenDialog`, `Info`. Events: `najm:opened`, `najm:focus`, `najm:error`. `Host` interface for the shell. `Version`.

**How to change it:** don't add an `API` method that takes a path or folder. Opens before the page is ready are queued and returned by `Ready`. Log every refusal to the activity log.

**Gotchas:** the bound method names are `github.com/AhmedElbedfy/najm-md/internal/viewer.API.<Method>`; renaming the package or type breaks the page. Same file opened twice focuses the existing tab (case-insensitive on Windows).
