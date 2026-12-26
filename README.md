# Najm

**Najm** (نجم, "star") is a fast, offline Markdown viewer for Windows. Double-click any README and read it in a clean, safe read view. Version **0.2.1** (read view only; editing, a workspace and password lock come in later versions).

Najm is the desktop half of a pair: **Majarra** is the team docs server. Both share [majarra-core](https://github.com/AhmedElbedfy/majarra-core) for rendering, safe file access, themes and the encrypted file format.

## What it does (v0.2)

- Opens `.md` and `.markdown` files by double-click, **Open with**, drag and drop, the Open button (Ctrl+O) or the command line.
- One window: opening another file while Najm runs adds a tab.
- Read view with a contents panel, code blocks with a Copy button, tables, task lists, footnotes and right-to-left text (Arabic).
- Pictures from the file's own folder (PNG, JPEG, GIF, WebP). Web pictures are never downloaded; they show as a placeholder.
- Links to other Markdown files in the same folder open in a new tab. Web links open in your browser after you confirm.
- `.md.enc` files (Najm/Majarra locked files) are recognised and shown as locked. Unlocking arrives in v0.4.
- Five themes (Night, Leaf, Bloom, Sprout, Ocean), each light, dark or auto.
- No internet, no telemetry, no account.

## Install (Windows 10/11)

Download `najm-<version>-windows.zip` from Releases and unzip it. Najm needs the Microsoft Edge WebView2 Runtime, which Windows 10 and 11 already include.

1. Copy `najm.exe` to a folder of your own, for example `%LOCALAPPDATA%\Programs\Najm`.
2. Optional, to add Najm to **Open with**: run the script next to `najm.exe` (in the source it is `build\windows\register-open-with.ps1`):
   ```powershell
   powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1
   ```
   This writes only to your own user's registry (HKCU) and needs no admin rights.
3. To make Najm the default for `.md`: right-click a `.md` file > **Open with** > **Choose another app** > **Najm** > tick **Always**. Windows only lets you make this choice yourself.

To remove: run `unregister-open-with.ps1`, then delete `najm.exe` and, if you like, `%APPDATA%\Najm` (logs and window settings).

## Keys

| Key | Action |
|---|---|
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

Always build releases with `-tags production`: it turns off DevTools and the developer web server.

After changing the theme or icon: `go run ./internal/tools/genassets`. After changing the icon, manifest or version: `go run ./internal/tools/gensyso`.

## Docs

- [AGENTS.md](AGENTS.md): map of the code, threat model, rules for changes (for people and AI).
- [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md), [SECURITY.md](SECURITY.md).

License: not chosen yet.
