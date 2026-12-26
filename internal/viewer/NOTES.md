# viewer

Version: 0.2.0
Code-SHA256: 1f58db887b9e01212390b0566ff47d9b84371dbe02df3bb310d060caa2a6a90c

**What it does:** keeps the open tabs (`Core`) and exposes the only methods the page can call (`API`). The page uses tab IDs, never paths.

**Files:** `viewer.go`, `viewer_test.go`.

**Interface:** `Core`: `New`, `SetHost`, `OpenPaths(paths, source)`, `CloseAll`. `API` (bound): `Ready`, `Close`, `Reload`, `Image`, `Link`, `OpenExternal`, `OpenDialog`, `Info`. Events: `najm:opened`, `najm:focus`, `najm:error`. `Host` interface for the shell. `Version`.

**How to change it:** don't add an `API` method that takes a path or folder. Opens before the page is ready are queued and returned by `Ready`. Log every refusal to the activity log.

**Gotchas:** the bound method names are `github.com/AhmedElbedfy/najm-md/internal/viewer.API.<Method>`; renaming the package or type breaks the page. Same file opened twice focuses the existing tab (case-insensitive on Windows).
