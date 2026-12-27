# gensyso

Version: 0.3.0
Code-SHA256: 396e68925cc5092e607e022e1d578bcb181b77cd29ce389632952d4ce331d5c1

**What it does:** writes `rsrc_windows_amd64.syso` and `rsrc_windows_arm64.syso` (icon, manifest, version info). Go links them into Windows builds automatically.

**Files:** `main.go`.

**Interface:** `go run ./internal/tools/gensyso` from the repo root, after genassets.

**How to change it:** run it after changing the icon, `build/windows/najm.exe.manifest` or `viewer.Version`.

**Gotchas:** uses github.com/tc-hib/winres (the library the Wails CLI uses). It is not linked into najm.exe.
