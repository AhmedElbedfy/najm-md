# drafts

Version: 0.3.0
Code-SHA256: 172a70d011dc480dac370413f6dde5bfa4b41f84be77b949a9368b8ace2e016b

**What it does:** keeps text that was typed but not saved, one JSON file per document, for 90 days. It is why a crash or a silent MSI update loses nothing.

**Files:** `drafts.go`. Tested in `viewer` (`TestUnsavedText...`) and on Windows by `installer/check.ps1`.

**Interface:** `New(dir)`, `Save`, `Load`, `Remove`, `Move`, `All(now)`.

**How to change it:** a draft must be on disk before anything can end Najm, so keep the page sending it at the first change, not only after a pause.

**Gotchas:** `Base` is the SHA-256 of the file the text was typed over. Saving restored text compares against it, so newer content on disk is never replaced silently. Drafts are plain text.
