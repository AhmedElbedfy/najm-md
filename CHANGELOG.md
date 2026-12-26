# Changelog

## 0.2.2 (2026-12-26)

- New: an MSI installer, `najm-0.2.2.msi`. It installs Najm for everyone on the PC, with a Start menu entry and Open with for `.md` and `.markdown`, updates an older version in place, uninstalls cleanly and works silently or through Group Policy. The portable zip stays.
- New: without the Microsoft Edge WebView2 Runtime, Najm now says what is missing. Before, it ended without a word.
- The installed Najm takes over from a portable copy: it removes that copy's own Open with entries for the current user, so files don't keep opening in the old one.
- `register-open-with.ps1` changes nothing when Najm is already installed with the MSI.
- CI installs, updates, uses and removes the MSI on a real Windows desktop, as a user, as SYSTEM and by clicking through it. Releases now carry the MSI and its checksum.

## 0.2.1 (2026-12-26)

- Fixed: an opened file stayed hidden below the welcome screen, so Najm looked empty.
- Fixed: the contents panel stayed blank.
- Fixed: the window title and the taskbar now show the open document's title.
- The browser engine can no longer look up any address. It used to open an idle connection to port 80 on the same PC, without sending anything.
- Built with the newest Go 1.26 patch, which fixes known bugs in Go's own network code.
- CI builds the download zip and checks it on a real Windows desktop: start, second launch, Open button, Open with, drag and drop, and a junction that leads outside the folder.
- majarra-core v0.3.0 is now copied into `third_party/`, so the repo builds on its own.

## 0.2.0 (2026-12-26)

First real desktop build (read view).

- Wails v3.2.0 app with WebView2; one window with tabs; single instance (a second launch opens its files as tabs).
- Opens `.md` and `.markdown` by argument, Open with, drag and drop and the Open dialog; recognises `.md.enc` as locked.
- Read view via majarra-core render and sanitize: contents panel, Copy on code blocks, local pictures through fsguard, web picture placeholders, links to Markdown files in the same folder open as tabs, web links open in the browser after a confirm.
- Hardening: strict CSP (header and meta), Permissions-Policy, all WebView2 permissions denied, autofill and password save off, default context menu off, DevTools off in production builds, browser engine background networking off, navigation keys blocked.
- Local activity log in `%APPDATA%\Najm\logs`.
- Five themes with light, dark and auto.
- Open with registration scripts (per user, no admin).
- Tests for loading, paths, images, links, symlink escape, tabs, launch arguments, CSP, the instance key and a no-network check.
