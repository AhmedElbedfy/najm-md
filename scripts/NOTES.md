# scripts

Version: 0.2.2
Code-SHA256: a0d91cb87f2c5088a207fa66c1ba5aff4640910a4ad516dcc01ca82b340cf086

**What it does:** repo checks and the Windows release build.

**Files:**
- `notes.sh`: NOTES.md stamp check (`check`) and update (`stamp`).
- `core-copy.sh`: fails if `third_party/majarra-core` differs from its original commit.
- `package.ps1`: builds `najm.exe` and packs `dist\najm-<version>-windows.zip` with its `.sha256`.
- `desktop.ps1`: helpers for the two desktop checks (this folder's and `installer/check.ps1`): UI Automation, screenshots, `Check`, results. Dot-source it from a script with an `$Out` parameter.
- `windows-check.ps1`: starts the packed Najm on a Windows desktop, reads the window through UI Automation, and saves screenshots and `results.txt`.

**Interface:** run by `.github/workflows/build.yml`. `windows-check.ps1 -Zip <zip> -Out <folder>` exits 1 if any check fails.

**How to change it:** add a `Check 'name' { condition }` line for each new way a user opens or sees something. A condition is retried until it is true or the time is up. Use `Visible`, not `Find`, for anything the user must see without scrolling: v0.2.0 had the document in the window but below the fold.

**Gotchas:** `windows-check.ps1` needs Windows PowerShell 5.1 (UI Automation) and a throwaway machine: it writes to HKCU and `%APPDATA%\Najm`. Keep both `.ps1` files ASCII, because PowerShell 5.1 misreads UTF-8 without a BOM.
