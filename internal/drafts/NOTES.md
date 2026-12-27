# drafts

Version: 0.5.0
Code-SHA256: 78a61bada2e66c335730b7a4f001332b0ca596a2468cf2d9c2e366fddd5fcd8e

**What it does:** keeps text that was typed but not saved, one JSON file per document, for 90 days. It is why a crash or a silent MSI update loses nothing.

**Files:** `drafts.go`. Tested in `viewer` (`TestUnsavedText...`) and on Windows by `installer/check.ps1`.

**Interface:** `New(dir)`, `Save`, `Load`, `Remove`, `Move`, `Flush`, `All(now)`. `Draft.Sealed` holds the text of a locked file as `.md.enc` bytes; `Text` is then empty.

**How to change it:** a draft must be on disk before anything can end Najm, so keep the page sending it at the first change, not only after a pause.

**Gotchas:** `Base` is the SHA-256 of the file the text was typed over. Saving restored text compares against it, so newer content on disk is never replaced silently. A draft the disk refuses is held in memory (sealed for a locked file) and tried again by `Flush` when Najm closes. Drafts of files without a password are plain text.
