# workspace

Version: 0.5.0
Code-SHA256: 860cc0d0ab7cb4d70373ee1f27d1ed0d40f06a15af857d997aa08b1cdc84136e

**What it does:** the folder the user picked: its tree, new files from templates, rename, move, delete, restore, and noticing changes made by other programs.

**Files:** `workspace.go`, `templates.go`, `watch.go` (one call after a burst of changes), `watch_windows.go` (ReadDirectoryChangesW), `watch_other.go` (looks every 2 s), `os_windows.go`, `os_other.go`, tests.

**Interface:** `Check`, `Open(dir, dataDir)`, `Space`: `Scan`, `Tree`, `Watch`, `NewFile`, `NewFolder`, `Rename`, `Move`, `Delete(id, keep)`, `Import`, `Restore`, `Reveal`, `Conceal` (a locked file's text for search), `Path`, `Find`, `Close`; `Moved.Map`; `Suggested`, `Templates`, `Body`.

**How to change it:** the page sends IDs (an HMAC of the relative path) and single names. Never add a method that takes a path. Nothing here may replace an existing file. Names Windows reports are only a hint to list the folder again; don't use them as paths.

**Gotchas:** open documents of the workspace read through one shared root, so no tab holds a subfolder open and Windows can rename it. Junctions, symlinks, hidden names and other file types are not in the tree. A folder is deleted only when it is really empty, hidden files included. Files that OneDrive keeps online are found by name only, because reading them would download them. In `watch_windows.go` the memory Windows writes to while Najm waits is pinned; Go could move it otherwise. A network share that can't report changes is listed every 10 s.
