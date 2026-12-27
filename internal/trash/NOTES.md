# trash

Version: 0.3.0
Code-SHA256: b4d6bd9aab3c46fd3d6db5ec623e0588648d8e2bdde534b87a8291f158e0cf26

**What it does:** holds deleted files for 30 days. The copy is written and read back first; only then may the original go.

**Files:** `trash.go`, `trash_test.go`.

**Interface:** `New(dir)`, `Put`, `List`, `Read`, `Remove`, `Prune`.

**How to change it:** keep the order: copy, check, then delete (`workspace.Delete` checks the original once more).

**Gotchas:** a crash between the copy and the delete leaves the file in both places, never in neither. Unsaved text whose file is gone also lands here (`Unsaved`).
