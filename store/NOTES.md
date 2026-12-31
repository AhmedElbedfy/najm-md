# store

Version: 1.0.0
Code-SHA256: 756a7bfedbe6f693e24590ce8bed83ac8c13c58c4122ecc37e0c85e27af36c27

**What it does:** the Microsoft Store package (MSIX), built around the same `najm.exe` as the zip and the MSI. Microsoft signs it after its review, so people who install it from the Store get no SmartScreen warning.

**Files:**
- `AppxManifest.xml`: who the package is, its Start menu entry and its file types (`.md`, `.markdown`, `.enc`). Words between @ signs are filled in by `build.ps1`.
- `build.ps1`: draws the pictures from the logo and packs two packages with the same files inside: `-store.msix` to upload, and `-test.msix` to try on one PC, with a name of its own.
- `check.ps1`: CI only. Installs the test package beside the portable copy, opens, saves and locks files, and removes it.

**Interface:** the `store` job in `.github/workflows/build.yml`. The packages are in the run's `store-package` artifact, screenshots and results in `store-check`. A release doesn't publish them.

**How to upload:** Ahmed does it, in Partner Center > Najm > Packages, with `najm-X.Y.Z-store.msix`. Name, publisher and display name in `build.ps1` must stay what Partner Center shows under Product identity, and `DisplayName` must be a name reserved there.

**How to try it:** Windows 11, PowerShell as administrator: `Add-AppxPackage .\najm-X.Y.Z-test.msix -AllowUnsigned`. Remove it in Settings > Apps, or with `Get-AppxPackage Najm.StoreTest | Remove-AppxPackage`.

**Where it is:** https://apps.microsoft.com/detail/9nnrjlgsz163, as "Najm Markdown", since December 31, 2026.

**What is different in a Store copy** (`internal/winsetup/home.go`):
- Its own folder is `%LOCALAPPDATA%\Packages\<package>\LocalCache\Najm`, not `%APPDATA%\Najm`. **Windows deletes it when the app is uninstalled**, with history, trash and unsaved text. The user's own files stay.
- Its own single-instance ID, so it runs beside an installed or portable copy.
- The Store updates it. Najm itself still makes no connection.

**Gotchas:** the Store wants the last part of the version to be 0, and each new upload needs a higher version. A portable copy's Open with entries stay; the Store copy can't remove them, `unregister-open-with.ps1` does. Not checked in CI: the package with Microsoft's signature, and Windows 10.
