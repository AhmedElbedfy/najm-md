# history

Version: 0.3.0
Code-SHA256: d3932d9c1ce2bb65ae3c5eea274be06ccfcf71cfa838436bccd923b33fd99cb9

**What it does:** keeps earlier versions of the files Najm saves. The old content is stored before a save if history doesn't have it, the new one after.

**Files:** `history.go`, `history_test.go`.

**Interface:** `New(dir)`, `Add`, `List`, `Read`, `Move`, `Clear`, `Prune`. Limits: 30 days, 200 versions and 64 MB for one file.

**How to change it:** version IDs come back from the page, so keep checking them against `idRe`.

**Gotchas:** a version ages from the moment the next one replaced it, not from when it was written. `Read` checks the content against the hash in its name. Versions are plain text until the lock arrives (v0.4); the page offers to delete them after a secret was removed.
