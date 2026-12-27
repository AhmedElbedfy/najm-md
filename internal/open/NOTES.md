# open

Version: 0.3.0
Code-SHA256: 7fc2b2c4cd80362b309dd45be97a17a82c7d3c6c073ce4423e54088a1e1f6e55

**What it does:** loads one Markdown file and writes it back, always through a majarra-core fsguard. The guard is rooted at the file's own folder, or at the workspace for a file inside it. Also returns local images as `data:` URLs and decides what a link points to.

**Files:** `open.go`, `open_test.go`, `bench_test.go` (load+render timing: about 3 ms for a 20 KB README, 29 ms for 200 KB, 0.3 s for 2 MB on a 2.3 GHz cloud CPU).

**Interface:** `Kind`, `CheckPath`, `Root` (`OpenRoot`, `Rel`), `Load` and `LoadIn` returning `*File` (`Doc`, `Image`, `ResolveLink`, `Reload`, `Source`, `OnDisk`, `Changed`, `CanWrite`, `Write`, `Retarget`, `Close`), `Render`, `ExternalURL`, `Document`, `Link`, errors, limits (`MaxDoc` 8 MiB, `MaxLocked` 64 MiB, `MaxImage` 10 MiB).

**How to change it:** never read a file without the guard. Keep images to PNG/JPEG/GIF/WebP checked by extension and by content. Keep external links to http, https, mailto. Add a test for every new case, especially hostile paths.

**Gotchas:** `../` works only up to the root. `Write` replaces the file, so symlinks and read-only files are refused first (`CanWrite`), and a file's own Windows permissions become its folder's. If Najm is killed in the middle of a write, a file named `.name.md.tmp-...` can stay beside the original, which is whole. `CheckPath` allows plain UNC shares (`\\server\share\x.md`) but refuses `\\?\`, `\\.\` and ADS. `.md.enc` is only header-checked; there is no unlock until v0.4.
