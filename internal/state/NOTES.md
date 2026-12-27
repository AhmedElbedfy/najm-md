# state

Version: 0.5.0
Code-SHA256: 9662d6266b7a7cd9973c4d93ded6e9640356d8a8dea40846f96cac81f38ae757

**What it does:** remembers the workspace folder, 15 recent files up to 100 favorites and the idle time before locked files lock again in `state.json`.

**Files:** `state.go`. Tested in `viewer/space_test.go`.

**Interface:** `Load(dir)`, `IdleMinutes`, `SetIdleMinutes`, `Workspace`, `SetWorkspace`, `Recent`, `Opened`, `Favorites`, `Star`, `Forget`, `Moved`.

**How to change it:** paths only, nothing from inside a file. Add fields with a default that suits an older file.

**Gotchas:** a damaged file is set aside as `state-damaged.json`. Write errors are ignored on purpose: a lost recent list must never stop a save. Theme choices are not here but in the window's localStorage.
