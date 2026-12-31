# Najm

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="build/logo/najm-name-on-dark.svg">
  <img src="build/logo/najm-name-on-light.svg" alt="Najm, نجم" height="72">
</picture>

**Your notes, your PC**<br>
<span dir="rtl" lang="ar">ملاحظاتك على جهازك</span>

**Najm** (نجم, "star") is a fast, offline Markdown viewer and editor for Windows. Double-click any README and read it in a clean, safe read view, press Ctrl+E to change it, keep your own notes in one workspace folder, and lock the ones that hold secrets with a password. Version **1.0.0**.

**[Get it from the Microsoft Store](https://apps.microsoft.com/detail/9nnrjlgsz163)** · [Najm's web page](https://ahmedelbedfy.github.io/najm-md/) · [بالعربية](https://ahmedelbedfy.github.io/najm-md/ar/)

![Najm with the editor and the document side by side](docs/split-light.png)

| Dark | A locked file | Arabic |
|---|---|---|
| ![The same in dark](docs/split-dark.png) | ![Najm asks for the password](docs/locked-dark.png) | ![A document in Arabic, from right to left](docs/arabic.png) |

Rendering, safe file access, themes and the encrypted file format come from majarra-core, a shared library by the same author. A copy is in [third_party](third_party/README.md).

## What it does

- Opens `.md` and `.markdown` files by double-click, **Open with**, drag and drop, the Open button (Ctrl+O) or the command line.
- One window: opening another file while Najm runs adds a tab.
- Read view with a contents panel, code blocks with a Copy button, tables, task lists, footnotes and right-to-left text (Arabic).
- Pictures from the file's own folder (PNG, JPEG, GIF, WebP). Web pictures are never downloaded; they show as a placeholder.
- **Edit**, **Split** or **Read**: the editor alone, with the document beside it, or the document alone. Drag the line in the middle to give one side more room.
- Buttons for headings, bold, italic, code, links, lists, quotes and tables, and a count of lines, columns and words (Arabic too).
- Mermaid diagrams drawn as pictures, offline. A broken one shows its text and the line with the mistake.
- Find in the document, zoom from 50% to 200%, and print, or save as PDF from the print window.
- Safe saves, a comparison when the file changed on disk, and a warning before a password or key is saved as text.
- Text you didn't save comes back after a crash or an update.
- A workspace: your folder as a tree, with search, favorites, recent files, templates, 30 days of history and a trash.
- Links to other Markdown files near this one open in a new tab. In the workspace that includes `../README.md`. Web links open in your browser after you confirm.
- Lock a file with a password: see below.
- An activity log you can read in Settings: what Najm opened, saved, locked and refused. It never holds text or passwords.
- A plain look, white or black, that follows Windows. Five more themes (Night, Leaf, Bloom, Sprout, Ocean) are in Settings, each light, dark or auto.
- No internet, no telemetry, no account.

## Lock a file with a password

1. Open the file and press **Lock…** (Ctrl+L), or choose **Lock this file instead** when Najm warns about a password in it.
2. Type a password twice. `notes.md` becomes `notes.md.enc`, and Najm's own copies (history, trash, unsaved text) are encrypted too.
3. It stays open for you until 5 minutes pass without use (change it in **Settings**), Windows locks, the PC sleeps, or you press **Lock now**. Open it again with the password.

**A lost password can't be recovered. Not by Najm, not by its maker, not by anyone.** Keep it in your password manager.

What the lock can't do:

- The readable file is deleted, not wiped. Recovery tools, backups, and the version history of OneDrive or a file server may still have it. For real secrets, make a new file, tick **Lock it with a password before I type anything**, then type.
- While a file is open, its text is in memory, where a malicious program running as you could read it, and Windows may write memory to disk (page file, sleep). BitLocker covers the second.
- The file's name, size and dates stay visible.
- It is AES-256-GCM with Argon2id, from [majarra-core](third_party/majarra-core), tested against published test vectors. Nobody outside the project has audited it yet.

## Install (Windows 10/11, 64-bit)

| | [Microsoft Store](https://apps.microsoft.com/detail/9nnrjlgsz163) | Installer (`najm-<version>.msi`) | Portable (`najm-<version>-windows.zip`) |
|---|---|---|---|
| For | Most people | Everyone on the PC, or many company PCs | You, in any folder, without administrator rights |
| Goes in | Windows decides | `C:\Program Files\Najm` | Any folder you choose |
| Start menu | Yes | Yes | No |
| Open with | Yes | Yes | Run `register-open-with.ps1` |
| Update | The Store does it | Install the newer MSI over it | Replace the files |
| Signed | By Microsoft | Not yet | Not yet |

In the Store it is listed as **Najm Markdown**. That copy keeps its own settings and history, so it can run beside one of the other two.

The installer and the zip are on the [Releases page](https://github.com/AhmedElbedfy/najm-md/releases/latest) and hold the same `najm.exe`. They aren't signed yet, so Windows SmartScreen may warn you the first time. Each of them has a `.sha256` file beside it. To check one, compare this with it:

```powershell
Get-FileHash .\najm-1.0.0.msi -Algorithm SHA256
```

**WebView2:** Najm needs the Microsoft Edge WebView2 Runtime. Windows 11 and up-to-date Windows 10 have it. Without it, Najm tells you so when it starts. Neither Najm nor its installer downloads it for you.

### Installer

Double-click the MSI, or run this in a terminal opened as administrator:

```powershell
# Install, or update an older version. /qn shows no window.
msiexec /i najm-1.0.0.msi /qn /l*v "$env:TEMP\najm-install.log"

# Uninstall
msiexec /x najm-1.0.0.msi /qn
```

You can also uninstall it in **Settings > Apps**.

- **Exit codes:** 0 is done, 3010 is done but a restart finishes it, 1603 is failed or refused (for example, a newer Najm is already there). It never restarts the PC by itself.
- **A silent update or uninstall closes Najm** if it is open. Text you hadn't saved is offered again at the next start.
- **Coming from the portable copy?** Just install the MSI. It replaces the script's Open with entries, and you can delete the old folder.

### Company PCs (Group Policy)

1. Put the MSI on a share that **Domain Computers** can read, for example `\\server.example\software\najm-1.0.0.msi`.
2. In a GPO linked to the PCs: **Computer Configuration > Policies > Software Settings > Software installation > New > Package**. Pick the MSI by that network path, then **Assigned**.
3. Najm installs when each PC next starts (some PCs need a second restart). To update, add the newer MSI to the same GPO; it replaces the older one. To remove, use **All Tasks > Remove** on the package.

It installs for the whole PC, so use Computer Configuration, not User Configuration. Tools that run a command as SYSTEM can use the `msiexec` lines above.

If someone had registered a portable copy, their files keep opening in it until they start the installed Najm once from the Start menu.

### Portable

1. Unzip it and copy `najm.exe` to a folder of your own, for example `%LOCALAPPDATA%\Programs\Najm`.
2. Optional, to add Najm to **Open with**: run the script next to `najm.exe` (in the source it is `build\windows\register-open-with.ps1`):
   ```powershell
   powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1
   ```
   This writes only to your own user's registry (HKCU) and needs no admin rights.

To remove it: run `unregister-open-with.ps1`, then delete `najm.exe`.

### Make Najm the default

Right-click a `.md` file > **Open with** > **Choose another app** > **Najm** > **Always**. Windows only lets you make this choice yourself. Najm's **Settings** has a button that opens the right page of Windows settings, with the steps.

### What stays after you remove Najm

Your Markdown files are never touched. Locked files need Najm to open, so remove their passwords first if you won't use it again. Each person's log, settings, history, trash and unsaved text stay in `%APPDATA%\Najm`; delete that folder if you don't want them.

A copy from the Microsoft Store is different: Windows deletes everything Najm keeps, history and unsaved text included, when you uninstall it. Your own files stay.

## Keys

| Key | Action |
|---|---|
| Ctrl+E | Edit, or back to reading (Esc too) |
| Ctrl+S | Save |
| Ctrl+L | Lock the file with a password, or lock it again |
| Ctrl+Shift+L | Lock every open file again |
| Ctrl+, | Settings |
| Ctrl+F | Find in the document, or find and replace in the editor |
| F3, Shift+F3 | Next or previous one found |
| Ctrl+B, Ctrl+I | Bold, italic |
| Alt+F10 | Go to the formatting buttons |
| Ctrl++, Ctrl+-, Ctrl+0 | Larger, smaller, normal size |
| Ctrl+P | Print |
| Ctrl+N | New file in the workspace |
| Ctrl+Shift+F | Search the workspace |
| Ctrl+Shift+E | Show or hide your files |
| F2, Delete | Rename or delete, in the file list |
| Ctrl+O | Open files |
| Ctrl+W | Close tab |
| Ctrl+Tab / Ctrl+Shift+Tab | Next / previous tab |
| Ctrl+1 to 9 | Go to tab |
| F5 or Ctrl+R | Reload the file from disk |
| Ctrl+\ | Show or hide contents |
| F1 | How Najm works |

## Build

Needs Go 1.26 or later. majarra-core is still private, so an exact copy is in `third_party/`; there is nothing else to clone.

```bash
# Windows .exe from any OS (no C compiler needed)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -trimpath -ldflags "-s -w -H windowsgui" -o najm.exe .
# Tests
go test ./...
```

The installer is built on Windows with WiX 5: see [installer/NOTES.md](installer/NOTES.md).

Always build releases with `-tags production`: it turns off DevTools and the developer web server.

After changing the editor: [frontend/editor/NOTES.md](frontend/editor/NOTES.md). After changing the theme or the logo: `go run ./internal/tools/genassets`. After changing an icon, manifest or version: `go run ./internal/tools/gensyso`.

## Docs

- [AGENTS.md](AGENTS.md): map of the code, threat model, rules for changes (for people and AI).
- [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md), [SECURITY.md](SECURITY.md).

## License

Copyright (C) 2026 Ahmed Khaled. Najm is free software under the [GNU General Public License, version 3](LICENSE). It comes with no warranty. The shared code in `third_party/majarra-core` is by the same author and is under the same license here.

The libraries inside Najm keep their own licenses (MIT, BSD and ISC). They are all in [licenses.txt](frontend/dist/licenses.txt), which is also in the app, under How Najm works, and in the zip.
