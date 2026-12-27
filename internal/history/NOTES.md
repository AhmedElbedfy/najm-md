# history

Version: 0.4.0
Code-SHA256: a64a0d048d20953304786a0db17c98d4569b6d19dec987d7ed06335b4629f8e4

**What it does:** keeps earlier versions of the files Najm saves. The old content is stored before a save if history doesn't have it, the new one after.

**Files:** `history.go`, `history_test.go`.

**Interface:** `New(dir)`, `Add`, `List`, `Read`, `Move`, `Clear`, `Prune`; for `lock`: `Convert` (writes converted copies to a stage folder), `Adopt`, `Drop`. Limits: 30 days, 200 versions and 64 MB for one file.

**How to change it:** version IDs come back from the page, so keep checking them against `idRe`.

**Gotchas:** a version ages from the moment the next one replaced it, not from when it was written. `Read` checks the content against the hash in its name. Versions of a locked file are `.md.enc` files with its password (`Add` and `Read` say which kind); the hash in the name is of the stored bytes. Versions of other files are plain text; the page offers to delete them after a secret was removed.
