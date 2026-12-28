# scripts

Version: 0.5.0
Code-SHA256: 1ed8147d21b62a8b14603854caffd1d3ea97bf31d9a6fd12c47dad3de2b8c6be

**What it does:** repo checks and the Windows release build.

**Files:**
- `already-passed.sh`: says if a merge holds exactly the files its pull request was tested with, so `ci.yml` needn't repeat the desktop checks. Anything unclear is a "no", and they run.
- `notes.sh`: NOTES.md stamp check (`check`) and update (`stamp`).
- `core-copy.sh`: fails if `third_party/majarra-core` differs from its original commit.
- `package.ps1`: on Linux or Windows, builds `najm.exe` and packs `dist\najm-<version>-windows.zip` with its `.sha256`.
- `desktop.ps1`: helpers for the desktop checks (this folder's and `installer/check.ps1`): UI Automation, screenshots, `Check`, results. Dot-source it from a script with an `$Out` parameter.
- `edit-check.ps1`: edits, saves and organizes files on a Windows desktop with keyboard and mouse, and checks the files on disk.
- `lock-check.ps1`: locks and unlocks files on a Windows desktop, waits for the idle lock, locks Windows itself, and looks for readable copies in every file Najm and the browser engine keep.
- `windows-check.ps1`: starts the packed Najm on a Windows desktop, reads the window through UI Automation, and saves screenshots and `results.txt`.

**Interface:** run by `.github/workflows/build.yml`. `windows-check.ps1 -Zip <zip> -Out <folder>` exits 1 if any check fails.

**How to change it:** a script stops after 5 failed checks, because the rest would only wait. Add a `Check 'name' { condition }` line for each new way a user opens or sees something. A condition is retried until it is true or the time is up. Use `Visible`, not `Find`, for anything the user must see without scrolling: v0.2.0 had the document in the window but below the fold.

**Gotchas:** put the cursor in a field with `Focus`, which clicks. UI Automation's `SetFocus` made typed keys disappear in about one run of ten. `windows-check.ps1`, `edit-check.ps1` and `lock-check.ps1` need Windows PowerShell 5.1 (UI Automation) and a throwaway machine: they write to HKCU and `%APPDATA%\Najm`. Keep every `.ps1` file ASCII, because PowerShell 5.1 misreads UTF-8 without a BOM.
