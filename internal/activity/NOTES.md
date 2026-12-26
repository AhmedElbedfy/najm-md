# activity

Version: 0.2.1
Code-SHA256: 4ae68d7f4233844a70dc2148d2b2596a3552a99c0befb039f9c1cc3a20c8bd9b

**What it does:** local activity log, one JSON line per event in `%APPDATA%\Najm\logs\activity-YYYY-MM.jsonl`. Events, paths and times; never file contents.

**Files:** `activity.go`, `activity_test.go`.

**Interface:** `DefaultDir`, `New`, `(*Log).Add(event, path, detail)`, `Dir`, `MaxFile` (5 MiB a month).

**How to change it:** a nil `*Log` must stay safe to use. Errors are swallowed so a log problem never blocks reading. Never log document text, passwords or keys.

**Gotchas:** when a month's file is full, one `log_full` line is written and later lines that month are dropped.
