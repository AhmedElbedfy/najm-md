# open

Version: 0.2.2
Code-SHA256: de0439dd5ff383520257c47d07e71d0c90701516d833922b485f4aff5b82909f

**What it does:** loads one Markdown file for the read view, always through a majarra-core fsguard rooted at the file's folder. Also returns local images as `data:` URLs and decides what a link points to.

**Files:** `open.go`, `open_test.go`, `bench_test.go` (load+render timing: about 3 ms for a 20 KB README, 29 ms for 200 KB, 0.3 s for 2 MB on a 2.3 GHz cloud CPU).

**Interface:** `Kind`, `CheckPath`, `Load` returning `*File` (`Doc`, `Image`, `ResolveLink`, `Reload`, `Close`), `ExternalURL`, `Document`, `Link`, errors, limits (`MaxDoc` 8 MiB, `MaxLocked` 64 MiB, `MaxImage` 10 MiB).

**How to change it:** never read a file without the guard. Keep images to PNG/JPEG/GIF/WebP checked by extension and by content. Keep external links to http, https, mailto. Add a test for every new case, especially hostile paths.

**Gotchas:** `CheckPath` allows plain UNC shares (`\\server\share\x.md`) but refuses `\\?\`, `\\.\` and ADS. `.md.enc` is only header-checked; there is no unlock until v0.4.
