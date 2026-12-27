# build/windows

Version: 0.4.0
Code-SHA256: c69f56b1103696cc12709d6c4016663b0af5be89328b5b39159d2e937f349f1a

**What it does:** Windows packaging files: the app manifest (asInvoker, per-monitor DPI, long paths), the icon, and Open with register/unregister scripts (per user, HKCU, no admin).

**Files:** `najm.exe.manifest`, `icon.ico` (generated), `register-open-with.ps1`, `unregister-open-with.ps1`.

**Interface:** `powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1 [-ExePath path\to\najm.exe]`.

**How to change it:** the scripts must only add or remove Najm's own keys and values; use `CreateSubKey` (never wipes) and remove only `Najm.Markdown` values. Windows doesn't allow setting the default app from a script; leave that to the user. The same entries, for everyone on the PC, are in `installer/najm.wxs`, and `internal/winsetup` removes these: change all three together.

**Gotchas:** `register-open-with.ps1` stops without changing anything when the MSI's Najm is installed, because per-user entries would hide it. Windows sees only the last part of `name.md.enc`, so the scripts add Najm to Open with for `.enc`. It is only listed there, never the default, and Najm refuses an `.enc` file that isn't a locked Markdown file.
