# editor

Version: 0.3.0
Code-SHA256: d8e121ac73655d4f655be64c5e5b2a1b9ea900f49555b24479a425badee42c33

**What it does:** turns a file's bytes into text to edit and back without changing what the user didn't: line endings, byte order mark, last line. Finds secrets before a save (majarra-core `secrets`).

**Files:** `editor.go`, `editor_test.go`.

**Interface:** `Decode(bytes) (text, Format, error)`, `Format.Encode(text)`, `Secrets(text, keep)`, `Finding.Print`, `Redact(text)`, `ErrNotText`.

**How to change it:** a round trip must give the same bytes. Refuse what can't round trip (`ErrNotText`: other encodings, NUL bytes) instead of guessing.

**Gotchas:** a file with mixed line endings gets one kind at the first save; the status bar says so. `Finding` never holds the secret, only a masked line and a hash.
