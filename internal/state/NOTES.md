# state

Version: 0.3.0
Code-SHA256: 41b7bba0723ad257a1f0e905ef88f1085facd5506ada31ca78f4fa9f076a1fe3

**What it does:** remembers the workspace folder, 15 recent files and up to 100 favorites in `state.json`.

**Files:** `state.go`. Tested in `viewer/space_test.go`.

**Interface:** `Load(dir)`, `Workspace`, `SetWorkspace`, `Recent`, `Opened`, `Favorites`, `Star`, `Forget`, `Moved`.

**How to change it:** paths only, nothing from inside a file. Add fields with a default that suits an older file.

**Gotchas:** a damaged file is set aside as `state-damaged.json`. Write errors are ignored on purpose: a lost recent list must never stop a save. Theme choices are not here but in the window's localStorage.
