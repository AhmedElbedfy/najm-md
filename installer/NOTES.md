# installer

Version: 0.5.0
Code-SHA256: 82c6fbe9cd140427489c07a23df5afbc70c5f46029014a0018392fa6b5b5fd29

**What it does:** the Windows installer, `najm-X.Y.Z.msi`, built with WiX Toolset 5 like Fanar's. One MSI for everyone on the PC (per machine, needs an administrator). It holds the same `najm.exe` as the portable zip.

**Files:**

| File | Job |
|---|---|
| `najm.wxs` | The package: program, Start menu, Open with, update rules, dialogs |
| `setup-wix.ps1` | Installs the `wix` command (a .NET tool) and its UI extension at a fixed version |
| `build.ps1` | Builds the MSI around a given `najm.exe`, runs Windows Installer's own checks (ICE) and writes the `.sha256` |
| `dialog.bmp`, `banner.bmp` | Pictures in the installer's windows, drawn by `internal/tools/genassets` |
| `check.ps1` | CI only: installs, updates, uses and removes the MSI on a real Windows desktop |

**Interface:** the `msi` job in `.github/workflows/build.yml` takes the exe out of the portable zip the `windows` job made, builds the MSI, builds an older one (0.0.1, a slightly different exe) for the update test, downloads the last published MSI for a real update (with readable history and unsaved text from that version, which must be gone after locking), and runs `check.ps1`. Screenshots, `results.txt` and the Windows Installer logs are in the run's `msi-check` artifact.

## What it installs

| What | Where |
|---|---|
| Program | `%ProgramFiles%\Najm\najm.exe` |
| Start menu | `Najm`, for everyone |
| Open with | `HKLM\SOFTWARE\Classes`: `Najm.Markdown`, `Applications\najm.exe`, and `Najm.Markdown` in `OpenWithProgids` of `.md`, `.markdown` and `.enc` (Windows sees only the last part of `name.md.enc`). Never their default value, so no app loses the file type |
| Icon of a Markdown file | `najm.exe,1`, in `Najm.Markdown\DefaultIcon`; the app's own is `najm.exe,0` |
| Its own marker | `HKLM\SOFTWARE\Najm`: `Program` is the installed exe; `internal/winsetup` and `register-open-with.ps1` read it |

It never touches `%APPDATA%\Najm` (log, window settings, instance key, browser profile): that belongs to each person and stays after an uninstall. Markdown files are never part of the package.

## Decisions

- **Per machine only.** Group Policy's computer assignment needs it, and in Program Files no ordinary program can replace `najm.exe`. A per-user MSI beside it can't be updated by, or see, the per-machine one, so a PC could end up with two. Someone without administrator rights uses the portable zip and its script.
- **No folder choice.** `InstallDir` is a private name on purpose: a folder that users can write to would undo the point above.
- **WebView2 missing doesn't stop the install.** A company may push both in any order. The last page says so, and Najm says so when it starts. Nothing is downloaded.
- **A portable copy's entries** (HKCU, from the script) are removed for the person who runs the MSI. For other people, and for a push by SYSTEM, the installed Najm removes them the first time it starts. Until then a double-click still opens the portable copy.
- **`REBOOT=ReallySuppress`:** a silent install never restarts the PC. If a file is still in use, msiexec answers 3010.

## Updates

- `MajorUpgrade` with the fixed `UpgradeCode` `C7B07DCC-BBF7-436F-84C6-AA42B180BA9F`. **Never change it**, or a new MSI installs beside the old one.
- The old version is removed first, then the new one installed. A lower version is refused (exit code 1603).
- A running Najm is closed by Windows Installer: a silent update closes it without asking. Text that wasn't saved survives: Najm keeps it on disk while the user types and offers it at the next start (`internal/drafts`). `check.ps1` tests this.

## How to change it

- Build and test only on Windows: `pwsh installer/setup-wix.ps1`, then `pwsh installer/build.ps1 -Exe najm.exe`. Push a branch named `check/...` to have CI run `check.ps1`; never run it on a PC you use.
- A new setting goes in the `Program` component; a new file gets its own component. Add a check in `check.ps1` for both the install and the uninstall.
- WiX version: change it in `setup-wix.ps1` only. WiX 5 is free under MS-RL. From version 6, WiX's own downloads come with the Open Source Maintenance Fee terms, so moving up is Ahmed's decision. WiX 5 gets no more updates.

**Gotchas:** the MSI isn't signed, so SmartScreen may warn. Explorer may need a sign-out before "Open with" shows Najm, because the MSI writes the entries directly and doesn't tell Explorer. Keep `check.ps1` ASCII: Windows PowerShell 5.1 misreads UTF-8 without a BOM.
