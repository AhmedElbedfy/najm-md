# build/windows

Version: 0.5.0
Code-SHA256: 7b4431f79e428dd997d30883a002b6ed8208a4e6db8168d8fa549e454833f402

**What it does:** Windows packaging files: the app manifest (asInvoker, per-monitor DPI, long paths), the icons, and Open with register/unregister scripts (per user, HKCU, no admin).

**Files:** `najm.exe.manifest`, `icon.ico` (the app), `file.ico` (a Markdown file; both are in `najm.exe`, as numbers 0 and 1), `register-open-with.ps1`, `unregister-open-with.ps1`.

**Interface:** `powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1 [-ExePath path\to\najm.exe]`.

**How to change it:** the scripts must only add or remove Najm's own keys and values; use `CreateSubKey` (never wipes) and remove only `Najm.Markdown` values. Windows doesn't allow setting the default app from a script; leave that to the user. The same entries, for everyone on the PC, are in `installer/najm.wxs`, and `internal/winsetup` removes these: change all three together.

**Gotchas:** `register-open-with.ps1` stops without changing anything when the MSI's Najm is installed, because per-user entries would hide it. Windows sees only the last part of `name.md.enc`, so the scripts add Najm to Open with for `.enc`. It is only listed there, never the default, and Najm refuses an `.enc` file that isn't a locked Markdown file.
