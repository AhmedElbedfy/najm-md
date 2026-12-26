# fsguard

Version: 0.3.0
Code-SHA256: 735e8f6e3cdb38926debff8a8be6f9f32944b0d7c4de677fb828f7ca802ec925

**What it does:** keeps all file access inside one folder. Built on Go's `os.Root` (blocks `..`, absolute paths and symlinks that leave the folder, without race windows on Linux and Windows), plus a strict name policy.

**Files:** `fsguard.go`, `sum.go`, `fsguard_test.go` (includes FuzzClean).

**Interface:** `Open(dir, Options)`, `Guard.Clean`, `ReadFile`, `WriteFileAtomic(name, data, perm, expect)`, `Walk`, `MkdirAll`, `Rename`, `Remove`, `Stat`, `Sum`, errors `ErrBadName`, `ErrBadType`, `ErrNotFile`, `ErrTooLarge`, `ErrChanged`, `ErrOutside`.

**Name policy (all platforms, so a workspace behaves the same on Windows and Linux):** no `..`, no absolute or drive paths, no UNC, no `: < > " | ? *` (stops NTFS alternate data streams), no control or invisible/direction-override characters, no leading/trailing spaces or trailing dots, no Windows device names (CON, NUL, COM1, LPT1 …, with any extension), no hidden names unless allowed, length limits. Backslashes count as separators.

**How apps use it:** open one Guard per workspace or space, set `Extensions` (for example `.md`, `.markdown`, `.md.enc`), pass `expect` to `WriteFileAtomic` with the hash of what the user opened so edits made elsewhere are never overwritten.

**Gotchas:** tested on Linux only so far; Windows junctions and reparse points rely on `os.Root` and need a test on a real Windows PC. `Rename` checks the target doesn't exist, then renames (a small race is possible). Walk skips symlinks entirely.
