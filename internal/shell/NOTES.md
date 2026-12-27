# shell

Version: 0.5.0
Code-SHA256: 35f8ce437f1caeae21d627963d50276fbf6bf4e287a0dfcf0b829fb6822c0877

**What it does:** Wails-free pieces of the desktop shell: the CSP and security headers on every page response, the per-user single-instance key, turning launch arguments into paths, telling when Windows locks, switches user or sleeps, and whether apps are dark in Windows.

**Files:** `shell.go`, `session.go` (which message means what), `session_windows.go` (asks Windows for them), `session_other.go`, `shell_test.go`.

**Interface:** `CSP`, `Headers` (middleware), `InstanceKey(dir)`, `LaunchPaths(args, workDir)`, `LockReason(msg, wParam)`, `WatchSession(hwnd)`, `DarkMode()`.

**How to change it:** the CSP meta tag in `frontend/dist/index.html` must match `CSP` minus `frame-ancestors` (a test checks). Never add `unsafe-inline`, `unsafe-eval` or remote sources.

**Gotchas:** the instance key file is created with `O_EXCL` so two first launches agree on one key.
