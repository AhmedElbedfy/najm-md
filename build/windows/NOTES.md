# build/windows

Version: 0.2.1
Code-SHA256: 89d0c5d2d0766eab4a62b5caf803c47df89a773fda56ed640e8358b0264629b8

**What it does:** Windows packaging files: the app manifest (asInvoker, per-monitor DPI, long paths), the icon, and Open with register/unregister scripts (per user, HKCU, no admin).

**Files:** `najm.exe.manifest`, `icon.ico` (generated), `register-open-with.ps1`, `unregister-open-with.ps1`.

**Interface:** `powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1 [-ExePath path\to\najm.exe]`.

**How to change it:** the scripts must only add or remove Najm's own keys and values; use `CreateSubKey` (never wipes) and remove only `Najm.Markdown` values. Windows doesn't allow setting the default app from a script; leave that to the user.

**Gotchas:** `.md.enc` is not registered: Windows sees its extension as `.enc`, which would list Najm for every .enc file.
