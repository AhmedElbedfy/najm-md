# AGENTS.md: guide for any AI or person working on Najm

Najm is a Windows Markdown viewer and editor: Go + Wails v3 (WebView2) with a plain HTML/CSS/JS page and no build step. It depends on `github.com/AhmedElbedfy/majarra-core` (render, sanitize, fsguard, secrets, format, theme). Version 1.0.0.

## Map

| Path | What it is |
|---|---|
| `main.go` | Wails wiring only: window options, single instance, drop event, launch arguments. No logic worth testing. |
| `internal/open/` | Loads and writes one document through an fsguard rooted at its folder or the workspace; images; link resolution. |
| `internal/viewer/` | Open tabs (`Core`) and the only methods the page can call (`API`): tabs, editing, workspace, locking. |
| `internal/lock/` | Locks a file with a password, or removes or changes it, together with its history, trash and unsaved text; survives a crash at any step. Password rules, idle clock. |
| `internal/editor/` | Bytes to text and back without other changes; secrets before a save. |
| `internal/workspace/` | The user's folder: tree, new, rename, move, delete, templates, watching for changes. |
| `internal/search/` | In-memory search over the workspace. |
| `internal/history/`, `internal/trash/`, `internal/drafts/`, `internal/state/` | Earlier versions, deleted files, unsaved text, and recent files and favorites, all in `%APPDATA%\Najm`. |
| `internal/appdata/` | Atomic, guarded access to that folder. |
| `internal/diff/` | Line comparison. |
| `internal/activity/` | Local activity log (JSON lines in `%APPDATA%\Najm\logs`), shown in Settings. |
| `internal/shell/` | CSP and security headers, single-instance key, launch-argument parsing, Windows lock and sleep. |
| `internal/winsetup/` | At start: finds the folder and ID of this copy (`home.go`: a Store copy has its own; where these pages say `%APPDATA%\Najm`, it means that folder); says so if WebView2 is missing; the installed copy removes a portable copy's Open with entries. |
| `internal/nonet/` | Test that Najm's code makes no network connections and the page loads nothing remote. |
| `internal/tools/genassets/` | Generates `frontend/dist/theme.css`, `themes.json` and the installer's pictures, from majarra-core's themes and the logo in `build/`. |
| `internal/tools/gensyso/` | Generates `rsrc_windows_*.syso` (both icons, manifest, version). |
| `frontend/dist/` | The page: `index.html`, `app.js`, `edit.js`, `tools.js`, `diagrams.js`, `side.js`, `lock.js`, `icons.js`, `base.js`, `app.css`, generated theme files, the logo, and in `vendor/` the packed editor and the packed Mermaid. |
| `frontend/editor/` | Source of the packed editor (CodeMirror 6) and diagram drawer (Mermaid 13), their build and tests. |
| `build/logo/` | The logo as drawings: the # and star, its small sizes, the file icon and the name. |
| `build/windows/` | Manifest, the icons of the app and of a Markdown file, Open with register/unregister scripts. |
| `installer/` | The MSI (WiX 5): package, build and its check on a real Windows desktop. |
| `store/` | The Microsoft Store package (MSIX): manifest, build and its check on a real Windows desktop. |
| `scripts/` | NOTES.md stamp check, majarra-core copy check, zip packaging, the Windows check and the desktop helpers both checks share. |
| `release-files/` | Test documents that go into the download zip. |
| `docs/` | The web page (GitHub Pages) and the pictures in the README, with made-up content. Not part of the app. |
| `docs/online/`, `docs/ar/online/` | Najm online: a page where anyone can type Markdown and see the result. Not part of the app. |
| `internal/online/` | Najm's reading code for that page (WebAssembly) and the script that builds the page's files. |
| `release-notes/` | One `vX.Y.Z.md` per release, shown on its GitHub page. |
| `third_party/majarra-core/` | Exact copy of majarra-core v0.5.0. Never edit it; see `third_party/README.md`. |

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
9. **Never lose text.** Write a copy before removing or replacing anything, check it, and test the failure (disk full, file in use, changed on disk, killed in the middle). Nothing replaces content the user hasn't seen. Typing never stops for a save, a lock or a reload, so what is typed meanwhile must be carried over: `API.Draft` takes the number of the text it follows, and locking holds the `typing` mutex.
10. **A locked file never touches the disk readable.** Not in a temporary file, history, trash, unsaved text, the log, a page title or the browser engine's folder. Encrypt in memory first, with majarra-core's `format`; never write crypto here. `scripts/lock-check.ps1` and `TestLockTakesEveryCopyAlong` look for a marker word in every file.
11. Never merge, tag, release, make the repo public or change the license (GPL-3.0) without Ahmed's explicit yes. A new library must fit GPL-3.0: `genassets` stops at a license it doesn't know.

## Test

```bash
go test ./internal/...                # works on Linux, macOS, Windows; add -race for one package at a time
GOOS=windows CGO_ENABLED=0 go build -tags production -ldflags "-H windowsgui" .
bash scripts/notes.sh check
for f in app edit tools diagrams side lock icons base; do node --check frontend/dist/$f.js; done   # syntax only
(cd frontend/editor && npm ci --ignore-scripts && npm test)                   # formatting, counting, diagrams
```

CI (`.github/workflows/build.yml`) also builds the download zip on Linux (the same commit gives the same `najm.exe`, byte for byte, as on Windows) and runs `scripts/windows-check.ps1`: it starts Najm on a real Windows desktop and checks what a user would see (screenshots are in the run's `windows-check` artifact). `scripts/edit-check.ps1` does the same for editing, saving, the workspace, diagrams and find, and `scripts/lock-check.ps1` for locking. A test that fills a real disk runs when `NAJM_SMALL_DISK` names a small one. When you change how files open or save, add a check there. Beside those, it builds the MSI around that same `najm.exe` and runs `installer/check.ps1`: install, update, use and remove, as a user and as SYSTEM (`msi-check` artifact). Push a branch named `check/...` to run all of it without a pull request; once the pull request is open, push only there, or everything runs twice.

What runs when (`static`, `editor`, `test`, `race`, `package`, `desktop`, `lock`, `msi`, `store` are the jobs in `build.yml`):

| When | What runs |
|---|---|
| Pull request, `check/...` branch | Everything. A newer push stops the older run. |
| Merge to `main` | The tests, the code checks and the zip again, and the secret scan. The desktop checks (`desktop`, `lock`, `msi`, `store`) only if these exact files haven't passed on the pull request; `scripts/already-passed.sh` decides, and when in doubt they run. |
| Release tag | Everything, always. |

`package` first, then `desktop`, `lock`, `msi` and `store` side by side; the rest doesn't wait. Private repos have limited minutes and Windows ones cost more, so put a check that doesn't need Windows in `static`.

Tests must not provoke a nil access and recover from it: on some Intel server processors Go 1.26 on Windows ends the whole program there ("exception dispatched below goroutine stack bottom"), whatever the code. Give the code something that returns an error instead.

CI builds with the newest Go 1.26 patch, not the minimum in `go.mod`, and govulncheck fails the build on a known Go bug that Najm's code reaches. Build releases only in CI.

**Release:** add `release-notes/vX.Y.Z.md`, get CI green on `main`, get Ahmed's yes, then push the tag `vX.Y.Z`, or publish a prerelease with that new tag on GitHub's Releases page. `release.yml` repeats the whole build and check, then publishes that zip and MSI as a prerelease.

The `main` package needs WebView2 (Windows) or WebKitGTK with cgo (Linux) to compile natively; CI builds it on Windows.

## Threat model

Reviewed against the code for 1.0.0 (Dec 28, 2026), with staticcheck and gosec. What gosec still lists is on purpose: Najm's own folder and key file by path (G304), three Windows calls (G103), and errors that nothing can be done about, like a log line that can't be written (G104).

**What Najm protects:** the user's PC and files from a hostile Markdown file (one downloaded from the internet, a repo or a share), and the user's privacy (no network, no telemetry).

**What it protects since v0.3:** the user's text (a save or delete must not lose it) and secrets typed into notes.

**What it protects since v0.4:** the text of a locked file, from someone who gets the file, the folder, a backup or the whole disk but not the password. It does **not** protect against a program running as the same user while the file is open or the password is typed (malware, a keylogger), an administrator doing the same, or a weak password.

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
| History, trash and unsaved text hold secrets | For a locked file they are encrypted with its password, including copies made before it was locked. For other files they are plain text in `%APPDATA%\Najm`, readable by the user, administrators and programs the user runs. Kept 30 days (unsaved text 90), and versions can be deleted per file. |
| Someone gets a locked file and guesses the password | AES-256-GCM with a key from Argon2id (64 MiB, 3 passes), from majarra-core, checked in CI against its published test vectors. At least 8 characters; the dialog says when one is easy to guess. The strength of the password is the user's. In Najm wrong passwords wait up to 30 s, which slows a person at the keyboard, not someone with a copy of the file. |
| The password is lost | Nobody can recover it: no recovery key, no copy, no hint. Said before every lock and password change. |
| Locking, unlocking or changing a password destroys the file (crash, full disk, file in use) | The new form is written, read back and opened before anything old goes. A journal finishes or undoes a stopped change at the next start. Tested with a crash and an error at every step, random kills, and a really full disk on Linux and Windows. |
| A readable copy stays behind after locking | History, trash and unsaved text are converted with the file, and CI searches every file for a marker word. The old readable file is **deleted, not wiped**: recovery tools, backups, shadow copies, and OneDrive or file server versions may still have it. The dialog says so, and suggests locking new files while they are empty. |
| A damaged or tampered locked file | Any changed byte is detected; Najm shows nothing from it, says that it is damaged, and offers the earlier versions. A file can still be replaced by an older copy of itself with the same password; Najm shows that as a change on disk when it is open, not otherwise. |
| An unlocked file is left open | Locks after 5 minutes without use (1 to 60, or only with Windows), when Windows locks or switches user, and on sleep. Text that isn't saved is kept encrypted. If the page hangs, Go locks after 10 seconds. |
| Text or passwords in memory | Kept only while the file is open (a password longer if the user ticks "Try this password on other locked files too", until Najm locks), then dropped and overwritten where Go and the browser engine allow it, which is not everywhere. Windows can write memory to disk (page file, hibernation, crash reports). BitLocker covers that; Najm can't. |
| What a locked file still shows | Its name, size, dates and that it is locked. Recent files, favorites and the log show its path. |
| Copying from a locked file | The Windows clipboard keeps it, and clipboard history may too. Najm doesn't clear it. |
| Code slipped into the packed editor or Mermaid | Exact versions in the lock file, installed without scripts, `npm audit`, and CI rebuilds them and compares every byte. |
| A hostile Mermaid diagram (script, links, styles, web addresses) | Mermaid runs with `securityLevel: "strict"` and settings in the file can't change it. It gives text, not page elements, and that text is shown as a picture (`<img>` with a `data:` address), where scripts, links and loads don't work. The CSP is the same as before. At most 50,000 characters a diagram, and the drawings are forgotten when a locked file locks or closes, whichever tab is on top. |
| Printing puts a locked file's text in a readable place | Najm asks first and says so: paper, the Windows print queue, or a PDF. |
| Spelling or text suggestion services see what is typed | Switched off on the editor and every field; the engine can't resolve names. |
| Dangerous link schemes (`file:`, `javascript:`, `ms-settings:`, custom protocols) | Only http, https and mailto, after a confirm dialog. Everything else is blocked and logged. The one exception is `ms-settings:defaultapps`, fixed in Go (`API.DefaultApps`), which the button in Settings opens. |
| The window navigates away (clicked link, dropped file, back key, `window.open`) | All link clicks are intercepted; Wails stops drop navigation; back/forward keys, F5 and browser shortcuts are blocked; `window.open` is disabled. Note: Wails v3 has no native navigation block, so this relies on the page script plus CSP. |
| SVG or fake images carrying script | Only PNG/JPEG/GIF/WebP by extension **and** by content sniffing; returned as `data:` URLs. SVG files are never loaded; the only SVG the page shows from a document is the picture Mermaid drew. |
| Huge files freeze the app | Markdown limit 8 MiB, images 10 MiB, 64 tabs, 64 launch arguments. |
| WebView2 features used by a page (camera, mic, location, notifications, clipboard read, autofill, password save) | All permissions set to Deny; autofill and password autosave off; Permissions-Policy header. |
| DevTools or a developer web server in a release | `-tags production` turns both off (checked in the build). |
| Background network from the browser engine | WebView2 started with `--disable-background-networking`, `--disable-component-update`, `--disable-domain-reliability`, `--disable-sync`, `--no-pings`, and no name resolution at all (`--host-resolver-rules`). The Windows check fails if it opens any TCP connection. |
| Another program on the same login sends files to the running Najm | The single-instance message is encrypted with a per-user random key in `%APPDATA%\Najm\instance.key`. A program running as the same user could still send paths; Najm treats them like a double-click (read-only, Markdown only), so the worst case is an unwanted tab. |
| Logs leak secrets | The activity log records events, paths and times, never file contents, secrets, passwords or search words, nor links and pictures inside a locked file. It stays local, for 90 days, capped at 5 MiB a month. |
| Elevation | The manifest asks for `asInvoker`; Najm never needs admin. The portable copy's Open with registration is per-user (HKCU). Only the MSI needs an administrator. It runs no program, script or download of Najm's with those rights: Windows Installer itself writes the file, the shortcut and the registry values. |
| Another program replaces the installed `najm.exe` | The MSI installs to Program Files only, where ordinary users can't write, and offers no other folder. The check fails if they could. |
| A tampered download | The Store copy is signed by Microsoft. The MSI and the zip are not signed yet. Every release file has a SHA-256, and the MSI holds the exact `najm.exe` that passed the Windows check. Code signing is a later step. |
| The installed Najm deletes registry entries it shouldn't | Only when it is the copy the MSI installed, only for the current user, and only Najm's own keys and values (`internal/winsetup`, tested beside another app's entries). |

## Phase checklist (every PR)

Go through the playbook's security section and list in the PR anything that doesn't apply, with the reason. For v1.0: the "load once" button for web pictures was left out, so nothing at all is downloaded; server mode, accounts, TLS, CSRF and syslog don't apply (no server, no network). Najm stores no credentials of its own: the password of a locked file is never written anywhere.
