# search

Version: 0.4.0
Code-SHA256: 8e506febfd536932aaf814821d4be441720869d316a7ff280102c4a036d6682c

**What it does:** finds files by name and text, in memory only. Every word must match; "quotes" keep words together. Case, Arabic vowel marks and the usual spellings of alef, ya and ta marbuta make no difference.

**Files:** `search.go`, `search_test.go` (includes FuzzFind).

**Interface:** `New`, `Index.Set`, `Delete`, `Find(q) []Hit`. `workspace.Scan` keeps it up to date. A locked file is found by name; its text is in the index only while it is open (`Space.Reveal`, `Conceal`).

**How to change it:** never write the index or a query to disk or the log. Folding must keep one line per line, or line numbers go wrong.

**Gotchas:** above 200 MB of text, further files are found by name only.
