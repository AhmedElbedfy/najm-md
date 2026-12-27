# trash

Version: 0.5.0
Code-SHA256: 8608feba8c082953feeb05ccade27485d5c71cb658b7031ef2323857b7a03fc8

**What it does:** holds deleted files for 30 days. The copy is written and read back first; only then may the original go.

**Files:** `trash.go`, `trash_test.go`.

**Interface:** `New(dir)`, `Put`, `Store` (an item made by `lock`), `List`, `Read`, `Remove`, `Prune`.

**How to change it:** keep the order: copy, check, then delete (`workspace.Delete` checks the original once more).

**Gotchas:** a crash between the copy and the delete leaves the file in both places, never in neither. Unsaved text whose file is gone also lands here (`Unsaved`). A deleted locked file stays locked here, and comes back locked.
