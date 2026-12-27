# AGENTS.md: guide for any AI or person working on Najm

Najm is a Windows Markdown viewer and editor: Go + Wails v3 (WebView2) with a plain HTML/CSS/JS page and no build step. It depends on `github.com/AhmedElbedfy/majarra-core` (render, sanitize, fsguard, secrets, format, theme). Version 0.3.0.

## Map

| Path | What it is |
|---|---|
| `main.go` | Wails wiring only: window options, single instance, drop event, launch arguments. No logic worth testing. |
| `internal/open/` | Loads and writes one document through an fsguard rooted at its folder or the workspace; images; link resolution. |
| `internal/viewer/` | Open tabs (`Core`) and the only methods the page can call (`API`): tabs, editing, workspace. |
| `internal/editor/` | Bytes to text and back without other changes; secrets before a save. |
| `internal/workspace/` | The user's folder: tree, new, rename, move, delete, templates, watching for changes. |
| `internal/search/` | In-memory search over the workspace. |
| `internal/history/`, `internal/trash/`, `internal/drafts/`, `internal/state/` | Earlier versions, deleted files, unsaved text, and recent files and favorites, all in `%APPDATA%\Najm`. |
| `internal/appdata/` | Atomic, guarded access to that folder. |
| `internal/diff/` | Line comparison. |
| `internal/activity/` | Local activity log (JSON lines in `%APPDATA%\Najm\logs`). |
| `internal/shell/` | CSP and security headers, single-instance key, launch-argument parsing. |
| `internal/winsetup/` | At start: says so if WebView2 is missing; the installed copy removes a portable copy's Open with entries. |
| `internal/nonet/` | Test that Najm's code makes no network connections and the page loads nothing remote. |
| `internal/tools/genassets/` | Generates `frontend/dist/theme.css`, `themes.json`, `build/appicon.png`, `build/windows/icon.ico` and the installer's pictures. |
| `internal/tools/gensyso/` | Generates `rsrc_windows_*.syso` (icon, manifest, version). |
| `frontend/dist/` | The page: `index.html`, `app.js`, `edit.js`, `side.js`, `base.js`, `app.css`, generated theme files, `icon.svg`, and the packed editor in `vendor/`. |
| `frontend/editor/` | Source of the packed editor (CodeMirror 6) and its build. |
| `build/windows/` | Manifest, icon, Open with register/unregister scripts. |
| `installer/` | The MSI (WiX 5): package, build and its check on a real Windows desktop. |
| `scripts/` | NOTES.md stamp check, majarra-core copy check, zip packaging, the Windows check and the desktop helpers both checks share. |
| `release-files/` | Test documents that go into the download zip. |
| `release-notes/` | One `vX.Y.Z.md` per release, shown on its GitHub page. |
| `third_party/majarra-core/` | Exact copy of majarra-core v0.3.1. Never edit it; see `third_party/README.md`. |

Each folder with code has a NOTES.md. Read it before changing that folder.

## Rules

1. **The page never sends paths.** Paths come only from Windows (arguments), a second launch, a drop or Najm's own dialogs, on the Go side. The page works with IDs of tabs, workspace items, recent files, versions and trash items, plus single new names (never a path). Don't add an API method that takes a path or a directory.
2. **Every read and write goes through fsguard**, rooted at the document's folder, the workspace or `%APPDATA%\Najm`. Images and linked documents can't leave that root (no `..`, no symlinks or junctions outside, no absolute paths, no UNC, no ADS, no device names).
3. **No network.** No HTTP clients, no listeners, no remote assets. `internal/nonet` enforces this; never weaken it. Web links go to the default browser only after the user confirms, and only http, https and mailto.
4. **Rendered HTML is untrusted.** It comes from majarra-core render (sanitized). The page parses it with `DOMParser` (inert), rewrites images, then inserts it. Keep the CSP strict: no `unsafe-inline`, no `unsafe-eval`, no remote sources. The meta tag in `index.html` must match `shell.CSP` (tested).
5. **Release builds use `-tags production`** (DevTools off, no dev server env var).
6. **New dependencies need Ahmed's yes.** That includes npm packages. The page has no build step on purpose; only `frontend/editor` uses npm, and its packed result is committed and rebuilt by CI.
7. **Docs with every change:** update the folder's NOTES.md, run `bash scripts/notes.sh stamp`, add a CHANGELOG line, bump the version in `internal/viewer/viewer.go`, `build/windows/najm.exe.manifest`, README and CHANGELOG together.
8. **Examples** use documentation IPs (192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24) and made-up names.
9. **Never lose text.** Write a copy before removing or replacing anything, check it, and test the failure (disk full, file in use, changed on disk, killed in the middle). Nothing replaces content the user hasn't seen.
10. Never merge, tag, release, make the repo public or pick a license without Ahmed's explicit yes.

## Test

```bash
go test -race ./internal/...          # works on Linux, macOS, Windows
GOOS=windows CGO_ENABLED=0 go build -tags production -ldflags "-H windowsgui" .
bash scripts/notes.sh check
for f in app edit side base; do node --check frontend/dist/$f.js; done   # syntax only
```

CI (`.github/workflows/build.yml`) also builds the download zip and runs `scripts/windows-check.ps1`: it starts Najm on a real Windows desktop and checks what a user would see (screenshots are in the run's `windows-check` artifact). `scripts/edit-check.ps1` does the same for editing, saving and the workspace. When you change how files open or save, add a check there. It then builds the MSI around that same `najm.exe` and runs `installer/check.ps1`: install, update, use and remove, as a user and as SYSTEM (`msi-check` artifact). Push a branch named `check/...` to run all of it without a pull request.

CI builds with the newest Go 1.26 patch, not the minimum in `go.mod`, and govulncheck fails the build on a known Go bug that Najm's code reaches. Build releases only in CI.

**Release:** add `release-notes/vX.Y.Z.md`, get CI green on `main`, get Ahmed's yes, then push the tag `vX.Y.Z`, or publish a prerelease with that new tag on GitHub's Releases page. `release.yml` repeats the whole build and check, then publishes that zip and MSI as a prerelease.

The `main` package needs WebView2 (Windows) or WebKitGTK with cgo (Linux) to compile natively; CI builds it on Windows.

## Threat model

**What Najm protects:** the user's PC and files from a hostile Markdown file (one downloaded from the internet, a repo or a share), and the user's privacy (no network, no telemetry).

**What it protects since v0.3:** the user's text (a save or delete must not lose it) and secrets typed into notes.

**Who can reach it:** only the local user. Najm listens on no port. Input is files the user opens and the message a second Najm launch sends to the first.

| Risk | How it is handled |
|---|---|
| Script in a Markdown file (XSS) runs in the window and calls Go methods | majarra-core never passes raw HTML; output is sanitized by an allow-list. CSP `script-src 'self'` with no inline scripts. The page inserts HTML parsed inertly. Even if script ran, the API takes no paths: it could reach only open files, the workspace and recent files, the first change to a file outside the workspace is asked in the page itself, and every change leaves the old version in history or the trash. |
| File reads outside the document's folder through images or links (`../`, absolute paths, symlinks, junctions, UNC, ADS, device names) | fsguard (Go `os.Root` plus a name policy). Tested with symlinks (Linux and Windows) and junctions (Windows). |
| A save destroys work (crash, full disk, file changed or in use) | The file is replaced in one step; a changed file is compared first and the user decides; both versions go to history; if a save fails the text stays in the editor and in `drafts`. Tested by killing Najm during saves, on Linux and Windows. |
| Unsaved text is lost (crash, power cut, silent update, sign-out) | Kept on disk from the first change on and offered at the next start. Never replaces newer content without showing the difference. |
| A delete, rename or move hits the wrong thing | Items are chosen by ID, names are single and checked, nothing replaces an existing file, deleted files are copied to the trash and checked first, only empty folders can be deleted. |
| A workspace that is a whole drive, Windows or Najm's own folder | Refused. |
| A junction or symlink inside the workspace leads outside | Not listed, not followed (tested on Windows). Saving onto a symlink is refused. |
| Passwords or keys saved in notes | Scanned before a save, masked in the warning, never logged. A safety net, not a guarantee. |
| History, trash and unsaved text hold secrets | Plain text in `%APPDATA%\Najm`, readable by the user, administrators and programs the user runs. Kept 30 days (unsaved text 90), and versions can be deleted per file. Encryption for locked files comes in v0.4. |
| Code slipped into the packed editor | Exact versions in the lock file, installed without scripts, `npm audit`, and CI rebuilds it and compares every byte. |
| Spelling or text suggestion services see what is typed | Switched off on the editor and every field; the engine can't resolve names. |
| Dangerous link schemes (`file:`, `javascript:`, `ms-settings:`, custom protocols) | Only http, https and mailto, after a confirm dialog. Everything else is blocked and logged. |
| The window navigates away (clicked link, dropped file, back key, `window.open`) | All link clicks are intercepted; Wails stops drop navigation; back/forward keys, F5 and browser shortcuts are blocked; `window.open` is disabled. Note: Wails v3 has no native navigation block, so this relies on the page script plus CSP. |
| SVG or fake images carrying script | Only PNG/JPEG/GIF/WebP by extension **and** by content sniffing; returned as `data:` URLs. SVG is never loaded. |
| Huge files freeze the app | Markdown limit 8 MiB, images 10 MiB, 64 tabs, 64 launch arguments. |
| WebView2 features used by a page (camera, mic, location, notifications, clipboard read, autofill, password save) | All permissions set to Deny; autofill and password autosave off; Permissions-Policy header. |
| DevTools or a developer web server in a release | `-tags production` turns both off (checked in the build). |
| Background network from the browser engine | WebView2 started with `--disable-background-networking`, `--disable-component-update`, `--disable-domain-reliability`, `--disable-sync`, `--no-pings`, and no name resolution at all (`--host-resolver-rules`). The Windows check fails if it opens any TCP connection. |
| Another program on the same login sends files to the running Najm | The single-instance message is encrypted with a per-user random key in `%APPDATA%\Najm\instance.key`. A program running as the same user could still send paths; Najm treats them like a double-click (read-only, Markdown only), so the worst case is an unwanted tab. |
| Logs leak secrets | The activity log records events, paths and times, never file contents, secrets or search words. It stays local, capped at 5 MiB a month. |
| Elevation | The manifest asks for `asInvoker`; Najm never needs admin. The portable copy's Open with registration is per-user (HKCU). Only the MSI needs an administrator. It runs no program, script or download of Najm's with those rights: Windows Installer itself writes the file, the shortcut and the registry values. |
| Another program replaces the installed `najm.exe` | The MSI installs to Program Files only, where ordinary users can't write, and offers no other folder. The check fails if they could. |
| A tampered download | Not signed yet. Every release file has a SHA-256, and the MSI holds the exact `najm.exe` that passed the Windows check. Code signing is a later step. |
| The installed Najm deletes registry entries it shouldn't | Only when it is the copy the MSI installed, only for the current user, and only Najm's own keys and values (`internal/winsetup`, tested beside another app's entries). |

## Phase checklist (every PR)

Go through the playbook's security section and list in the PR anything that doesn't apply, with the reason. For v0.3: server mode, accounts, TLS, CSRF, rate limits and syslog don't apply (no server, no network). Encryption at rest doesn't apply yet: Najm stores no credentials of its own, and encrypted files, history and trash arrive with the lock in v0.4.
