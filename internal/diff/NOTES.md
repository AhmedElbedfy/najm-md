# diff

Version: 1.0.0
Code-SHA256: f1c21749e9a4e82ca160b03641c0668eb6332c991cce0bff697215bebf1ab5c7

**What it does:** compares two texts line by line (Myers), with three unchanged lines around each change. Used when a file changed on disk and in history.

**Files:** `diff.go`, `diff_test.go` (rebuilds both texts from the rows for 3,000 random pairs).

**Interface:** `Compare(old, new) Result`.

**How to change it:** keep the limits (`maxEdits`, `MaxLines`): two very different 8 MB files must not freeze the window.

**Gotchas:** line endings alone are not a difference. Above 1,000 edits the middle is shown as fully replaced.
