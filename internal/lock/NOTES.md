# lock

Version: 1.0.0
Code-SHA256: cf6b756722df9f95bfe6134cad6fe1698ec9506a5967d653ce9eea32ead4e98e

**What it does:** turns `notes.md` into `notes.md.enc` and back, or gives a locked file another password, together with every copy Najm keeps of it (history, trash, unsaved text). Also the password rules, the wait after wrong passwords, and the idle clock.

**Files:** `change.go` (the change and its journal), `lock.go` (`CheckNew`, `Throttle`, `Idle`), `full_*.go` (is the disk full), `lock_test.go`. The hard tests (a crash and an error at every step, a full disk, a kill in the middle) are in `viewer/lock_test.go` and `viewer/lock_disk_test.go`.

**Interface:** `Stores.Run(Change)`, `Stores.Recover(now)` at start, `LockedName`, `PlainName`, `CheckNew`, `Throttle`, `Idle`.

**How it works:** 1. write the journal; 2. write the new file beside the old one, read it back and open it; 3. write converted copies of history, trash and unsaved text to a stage folder and check them; 4. mark the journal `Committing`; 5. remove the old file, move the copies into place, delete the old ones; 6. remove the journal. Stopped before 4, the next start undoes it. Stopped after 4, the next start finishes it. Neither needs the password.

**How to change it:** no step before `Committing` may change or remove anything old, and every step after it must be safe to run again. Any new place where Najm keeps text of a document must be added to `Stores`, or a readable copy stays behind (`TestLockTakesEveryCopyAlong` looks for one).

**Gotchas:** every stored copy of a locked file is itself an ordinary `.md.enc` with the same password, so no second key is stored anywhere. The journal holds paths and hashes, never text. A readable file is deleted, not wiped: SSDs, NTFS and backups make wiping a promise nobody can keep, and the lock dialog says so.
