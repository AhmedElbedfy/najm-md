# gensyso

Version: 0.2.1
Code-SHA256: fe1ef16ba6221c5ae49ea97a816323a9e3bf9334e7fd7d60e0d63aaf2caae6c9

**What it does:** writes `rsrc_windows_amd64.syso` and `rsrc_windows_arm64.syso` (icon, manifest, version info). Go links them into Windows builds automatically.

**Files:** `main.go`.

**Interface:** `go run ./internal/tools/gensyso` from the repo root, after genassets.

**How to change it:** run it after changing the icon, `build/windows/najm.exe.manifest` or `viewer.Version`.

**Gotchas:** uses github.com/tc-hib/winres (the library the Wails CLI uses). It is not linked into najm.exe.
