# build/windows

Version: 0.2.0
Code-SHA256: bf0fdf353d9960a33efbc7b59bebc791aec8ba0bf392f8b89521aebdf97bca92

**What it does:** Windows packaging files: the app manifest (asInvoker, per-monitor DPI, long paths), the icon, and Open with register/unregister scripts (per user, HKCU, no admin).

**Files:** `najm.exe.manifest`, `icon.ico` (generated), `register-open-with.ps1`, `unregister-open-with.ps1`.

**Interface:** `powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1 [-ExePath path\to\najm.exe]`.

**How to change it:** the scripts must only add or remove Najm's own keys and values; use `CreateSubKey` (never wipes) and remove only `Najm.Markdown` values. Windows doesn't allow setting the default app from a script; leave that to the user.

**Gotchas:** `.md.enc` is not registered: Windows sees its extension as `.enc`, which would list Najm for every .enc file.
