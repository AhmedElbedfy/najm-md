# scripts

Version: 0.2.1
Code-SHA256: c6ad53ec3bd7921ae9d8f14d36fcc705368f7a256760a53887affe275f6143fd

**What it does:** repo checks and the Windows release build.

**Files:**
- `notes.sh`: NOTES.md stamp check (`check`) and update (`stamp`).
- `core-copy.sh`: fails if `third_party/majarra-core` differs from its original commit.
- `package.ps1`: builds `najm.exe` and packs `dist\najm-<version>-windows.zip` with its `.sha256`.
- `windows-check.ps1`: starts the packed Najm on a Windows desktop, reads the window through UI Automation, and saves screenshots and `results.txt`.

**Interface:** run by `.github/workflows/build.yml`. `windows-check.ps1 -Zip <zip> -Out <folder>` exits 1 if any check fails.

**How to change it:** add a `Check 'name' { condition }` line for each new way a user opens or sees something. A condition is retried until it is true or the time is up. Use `Visible`, not `Find`, for anything the user must see without scrolling: v0.2.0 had the document in the window but below the fold.

**Gotchas:** `windows-check.ps1` needs Windows PowerShell 5.1 (UI Automation) and a throwaway machine: it writes to HKCU and `%APPDATA%\Najm`. Keep it ASCII, because PowerShell 5.1 misreads UTF-8 without a BOM.
