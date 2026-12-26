# shell

Version: 0.2.2
Code-SHA256: 23d1073f8490f2b2685e2a47131646a0c749335b492e77aec7c803d530b6feb0

**What it does:** Wails-free pieces of the desktop shell: the CSP and security headers on every page response, the per-user single-instance key, and turning launch arguments into paths.

**Files:** `shell.go`, `shell_test.go`.

**Interface:** `CSP`, `Headers` (middleware), `InstanceKey(dir)`, `LaunchPaths(args, workDir)`.

**How to change it:** the CSP meta tag in `frontend/dist/index.html` must match `CSP` minus `frame-ancestors` (a test checks). Never add `unsafe-inline`, `unsafe-eval` or remote sources.

**Gotchas:** the instance key file is created with `O_EXCL` so two first launches agree on one key.
