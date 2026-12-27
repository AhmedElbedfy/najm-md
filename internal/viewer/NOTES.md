# viewer

Version: 0.3.0
Code-SHA256: 8098cd3b59ce77192484db9bc5e72a7fdfe38fd7c4d6f32eb2e23ffdcd51d4d9

**What it does:** keeps the open tabs (`Core`) and exposes the only methods the page can call (`API`). The page uses tab IDs, never paths.

**Files:** `viewer.go` (tabs, links), `edit.go` (editing, saving, unsaved text, history, closing), `space.go` (workspace, search, trash, recent files), and their tests.

**Interface:** `Core`: `New`, `SetHost`, `Begin`, `OpenPaths(paths, source)`, `MayClose`, `CloseAll`. `API` is what the page can call. `Save` returns `saved`, or `confirm`, `secrets`, `conflict` or `gone` when the user has to decide first; nothing is written until then. Events: the `Event...` constants. `Host` interface for the shell. `Version`.

**How to change it:** don't add an `API` method that takes a path or folder. Opens before the page is ready are queued and returned by `Ready`. Log every refusal to the activity log.

**Gotchas:** never call into `workspace` or emit an event while holding `c.mu`: a scan needs it to finish. `tab.base` is the content the user's text was typed over; a save compares the disk with it. the bound method names are `github.com/AhmedElbedfy/najm-md/internal/viewer.API.<Method>`; renaming the package or type breaks the page. Same file opened twice focuses the existing tab (case-insensitive on Windows).
