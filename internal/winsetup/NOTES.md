# winsetup

Version: 1.0.0
Code-SHA256: 222ed0797accc607e1009bb830fdb40cb139180bb8929e68dda70d76b2582517

**What it does:** at start, `FindHome` says where this copy keeps its own folder and which single-instance ID it uses: `%APPDATA%\Najm` and one ID for the installed and portable copies, its package's `LocalCache` and an ID of its own for a copy from the Microsoft Store. Then two checks. Without the WebView2 Runtime it shows a plain Windows message that says what to install, because Najm has no window without it (before 0.2.2 it just ended silently). And when the running copy is the one the MSI installed, it removes the per-user "Open with" entries that `register-open-with.ps1` made for a portable copy, because Windows prefers those over the MSI's.

**Files:** `home.go` (folder and ID), `winsetup.go` (message, path compare), `winsetup_windows.go` (registry), `winsetup_other.go` (stubs so it builds elsewhere), tests. The Windows tests use a throwaway key under `HKCU\Software`.

**Interface:** `FindHome()`, `HasWebView2()`, `Warn(text)`, `NoWebView2`, `DropPortableOpenWith()`. Called by `main.go` before Wails starts.

**How to change it:** the entries must stay the same in three places: here, `build/windows/register-open-with.ps1` and `installer/najm.wxs`. Only ever remove Najm's own keys and values. `webView2Keys` mirrors the loader inside Wails; compare it when Wails is updated.

**Gotchas:** never change the folder or ID of the installed and portable copies: people's history and unsaved text are there. The extensions are `.md`, `.markdown` and `.enc`. `HKLM\SOFTWARE\Najm\Program` (written by the MSI) is what makes a copy "the installed one". A portable copy never changes any entry. Najm never downloads WebView2; it only tells the user.
