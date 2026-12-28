# gensyso

Version: 1.0.0
Code-SHA256: 677224f3d22b475dcbbf1d4665a39887ac4d657e08edb9f52ec936a04537cf02

**What it does:** writes `rsrc_windows_amd64.syso` and `rsrc_windows_arm64.syso` (the app's icon as number 0, a Markdown file's as number 1, manifest, version info). Go links them into Windows builds automatically.

**Files:** `main.go`.

**Interface:** `go run ./internal/tools/gensyso` from the repo root, after genassets.

**How to change it:** run it after changing an icon, `build/windows/najm.exe.manifest` or `viewer.Version`.

**Gotchas:** uses github.com/tc-hib/winres (the library the Wails CLI uses). It is not linked into najm.exe.
