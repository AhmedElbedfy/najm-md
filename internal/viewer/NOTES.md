# viewer

Version: 0.4.0
Code-SHA256: 5c8b2fdab5662b37e512a9beef7a32f184e0c90ee576f1317d2e7e87fc3e50b5

**What it does:** keeps the open tabs (`Core`) and exposes the only methods the page can call (`API`). The page uses tab IDs, never paths.

**Files:** `viewer.go` (tabs, links), `edit.go` (editing, saving, unsaved text, history, closing), `space.go` (workspace, search, trash, recent files), `lock.go` (locking, unlocking, locking by itself, changing the password, settings, the log), and their tests.

**Interface:** `Core`: `New`, `SetHost`, `Begin`, `OpenPaths(paths, source)`, `MayClose`, `CloseAll`. `API` is what the page can call. `Save` returns `saved`, or `confirm`, `secrets`, `conflict` or `gone` when the user has to decide first; nothing is written until then. Events: the `Event...` constants. `Host` interface for the shell. `Version`.

**How to change it:** don't add an `API` method that takes a path or folder. Opens before the page is ready are queued and returned by `Ready`. Log every refusal to the activity log.

**Locked files:** the password lives in `format.Keyring` inside `open.File`, only while the file is open. If the user ticks it, a copy stays in `Core.remembered` until Najm locks by itself, everything is locked, or Najm closes. When it is time to lock, Go sends `najm:lock`; the page hands over text that isn't saved and calls `Relock`. If the page doesn't answer in 10 seconds, Go locks anyway. Wrong passwords wait 1 to 30 seconds, counted in Go. `lock_disk_test.go` needs a small disk in `NAJM_SMALL_DISK` (CI makes one).

**Gotchas:** anything that shows, stores or logs text of a document must ask first whether it is locked. Never call into `workspace` or emit an event while holding `c.mu`: a scan needs it to finish. `tab.base` is the content the user's text was typed over; a save compares the disk with it. the bound method names are `github.com/AhmedElbedfy/najm-md/internal/viewer.API.<Method>`; renaming the package or type breaks the page. Same file opened twice focuses the existing tab (case-insensitive on Windows).
