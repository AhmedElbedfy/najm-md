# fsguard

Version: 0.3.1
Code-SHA256: 77e91534bb18f88e3da323ce17b9a0ac254aac1b643efcfe00e64ceb91ab0bbd

**What it does:** keeps all file access inside one folder. Built on Go's `os.Root` (blocks `..`, absolute paths and symlinks that leave the folder, without race windows on Linux and Windows), plus a strict name policy.

**Files:** `fsguard.go`, `sum.go`, `fsguard_test.go` (includes FuzzClean).

**Interface:** `Open(dir, Options)`, `Guard.Clean`, `ReadFile`, `WriteFileAtomic(name, data, perm, expect)`, `Walk`, `MkdirAll`, `Rename`, `Remove`, `Stat`, `Sum`, errors `ErrBadName`, `ErrBadType`, `ErrNotFile`, `ErrTooLarge`, `ErrChanged`, `ErrOutside`, `ErrExists`.

**Name policy (all platforms, so a workspace behaves the same on Windows and Linux):** no `..`, no absolute or drive paths, no UNC, no `: < > " | ? *` (stops NTFS alternate data streams), no control or invisible/direction-override characters, no leading/trailing spaces or trailing dots, no Windows device names (CON, NUL, COM1, LPT1 …, with any extension), no hidden names unless allowed, length limits. Backslashes count as separators.

**How apps use it:** open one Guard per workspace or space, set `Extensions` (for example `.md`, `.markdown`, `.md.enc`), pass `expect` to `WriteFileAtomic` with the hash of what the user opened so edits made elsewhere are never overwritten.

**Gotchas:** CI runs the tests on Linux and Windows (Najm's own tests cover junctions). `Rename` checks the target doesn't exist, then renames (a small race is possible); a name that differs only by case is allowed when it is the same file. `WriteFileAtomic` replaces the file, so a symlink inside the folder becomes a plain file and a file's own permissions are not kept: check with `Stat` first if that matters. Walk skips symlinks entirely.
