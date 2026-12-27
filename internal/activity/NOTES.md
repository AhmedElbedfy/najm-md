# activity

Version: 0.4.0
Code-SHA256: d74926a94046eb7e36d931225a42925e18db17c0b9598440151dd4d0862a8021

**What it does:** local activity log, one JSON line per event in `%APPDATA%\Najm\logs\activity-YYYY-MM.jsonl`. Events, paths and times; never file contents, passwords or search words. Shown in Settings, kept 90 days.

**Files:** `activity.go`, `activity_test.go`.

**Interface:** `DefaultDir`, `New`, `(*Log).Add(event, path, detail)`, `Read(limit)` (newest first), `Prune`, `Dir`, `MaxFile` (5 MiB a month), `MaxAge`.

**How to change it:** a nil `*Log` must stay safe to use. Errors are swallowed so a log problem never blocks reading. Never log document text, passwords or keys; links and pictures inside a locked file count as its text (`viewer.quote`). A new event needs a name in `EVENTS` in `lock.js`.

**Gotchas:** when a month's file is full, one `log_full` line is written and later lines that month are dropped.
