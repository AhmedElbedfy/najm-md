# Changelog

## Next

- **In the Microsoft Store:** Najm is listed there as [Najm Markdown](https://apps.microsoft.com/detail/9nnrjlgsz163), signed by Microsoft and updated by the Store. The MSI and the zip stay on the Releases page.
- **Microsoft Store package:** `store/` builds an MSIX around the same `najm.exe`. A copy from the Store keeps history, settings and unsaved text in its own package folder, and runs beside an installed or portable copy. For those two nothing changes: same folder, same ID.
- CI installs the package beside the portable copy, uses it and removes it.
- **Website:** one menu on every page, a side panel for the home page and the guide, and layouts made for phones. Najm online has Auto, RTL and LTR for the direction of the text, and on Auto a ticked Arabic task starts on the right too. Nothing changes in the app.

## 1.0.0 (2026-12-29)

The first full release: a new look, the tools around the editor and a review of everything that keeps files safe. If you update from 0.3.0, locking files with a password (0.4.0, below) is new too.

- **The Plain look:** white, or black when Windows is dark, with line icons. It is the look for everyone who never chose a theme. A theme you chose stays, and the five themes are still in Settings.
- **New logo:** the # and star, in the window, the taskbar, the Start menu and the installer. Markdown files get an icon of their own. The start page has the name and its line, "Your notes, your PC".
- **Edit, Split and Read:** one switch, and a line in the middle to drag. Najm remembers both.
- **Formatting buttons** for headings, bold, italic, code, code block, link, list, quote and table. Pressing again takes the format off, and Alt+F10 reaches them from the keyboard.
- **Counts:** line, column and words, also of the selected text, in Arabic too.
- **Find in the document** (Ctrl+F, F3), **zoom** (Ctrl+plus, Ctrl+minus, Ctrl+0) and **print** (Ctrl+P): the document alone, in light colors. For a locked file Najm says what printing means first.
- **Mermaid diagrams** show as pictures, drawn on this PC by Mermaid 13, which is part of Najm now (2.4 MB). It loads only for a file that has a diagram. A broken diagram shows its text and the line. The page's strict rules didn't change.
- **Default app:** Settings opens the right page of Windows settings and says what to do there.
- **Fixed:** words typed in the moment after Ctrl+S could be lost if Najm closed right then. The same moment while a file was being locked, reloaded or given a new password is covered too, and such words never reach the disk readable.
- **Fixed:** lists, checkboxes, quotes and tables in Arabic start on the right.
- **Fixed:** the edges of boxes you type in were too faint, and a wide table no longer breaks an address in two; it scrolls.
- **Fixed in the security review:** a diagram drawn from a locked file stayed in Najm's memory after the file locked or closed while another tab was on top. It is dropped now, like the rest of the text.
- **License:** Najm is under the GNU General Public License, version 3. Its text and the licenses of the libraries inside are under How Najm works and in the zip.
- CI also runs staticcheck and gosec.
- majarra-core v0.5.0.
- CI is faster: the desktop, lock and installer checks run side by side, what doesn't need Windows runs on Linux, and a merge doesn't repeat desktop checks that passed on the same files. A release still runs every check.

## 0.4.0 (not published on its own, part of 1.0.0)

Files can be locked with a password.

- **Lock a file** (Ctrl+L): `notes.md` becomes `notes.md.enc`, encrypted with AES-256-GCM and a key made from your password with Argon2id. The readable file goes only after the locked one was written, read back and opened. A lost password can't be recovered by anyone, and Najm says so first.
- **Everything Najm keeps of a locked file is locked too:** earlier versions, deleted copies and unsaved text, including the readable ones v0.3 left.
- **Locks by itself** after 5 minutes without use (1 to 60 minutes, or never, in Settings), and when Windows locks, switches user or goes to sleep. Text you hadn't saved is kept, encrypted.
- **"Lock this file instead"** in the warning about passwords and keys, and "Lock it with a password before I type anything" for new files.
- **Change or remove the password.** A damaged locked file is recognised, and its earlier versions can still be opened with the password.
- **Search** finds the text of a locked file only while it is open, in memory only.
- **Activity log** in Settings: what Najm opened, saved, locked and refused, for 90 days, on this PC only.
- Open with lists Najm for `.enc`, never as the default.
- A crash, a kill or a full disk while locking loses nothing: the change is finished or undone at the next start.
- Page titles no longer reach the browser engine's history file.
- CI locks files on a real Windows desktop and looks for readable copies in every file, fills a real disk, and updates from the published 0.3.0.
- The file list keeps the keyboard on the same file when it redraws, also when a screen reader put it there.
- The memory Windows fills while Najm watches the workspace can no longer be moved by Go.
- majarra-core v0.4.0.

## 0.3.0 (2026-12-27)

Najm can write now, and keeps your notes in a workspace folder.

- **Editor** (Ctrl+E): colored Markdown, line numbers, find and replace, lists that continue on Enter, a live preview beside it, right-to-left lines for Arabic. It is CodeMirror 6, packed into Najm.
- **Safe saving** (Ctrl+S): a save replaces the file in one step and keeps its line endings. If the file changed on disk, Najm shows the difference and asks. A file outside the workspace is changed only after you agree. Files that aren't UTF-8, read-only files and symlinks are refused instead of damaged.
- **Unsaved text survives** a crash, a sign-out or a silent update, and is offered at the next start.
- **Secret warning:** passwords, keys and tokens stop a save, with a placeholder as the way out. Locking the file instead comes in v0.4.
- **Workspace:** one folder (Documents\Najm, or your own) as a tree with new files from templates, rename, move, search, favorites, recent files, and changes by other programs noticed by themselves. "Save to workspace" copies any open file there.
- **History and trash:** earlier versions with a comparison and "Go back to this version", and deleted files, for 30 days.
- **Links that go up a folder**, like `../README.md`, and pictures there, work for files in the workspace. For other files they are still refused.
- The contents panel moved to the right, and the sidebar with your files is on the left.
- CI types, saves, crashes and updates Najm on a real Windows desktop, including an update from the published 0.2.2. It also rebuilds the packed editor and compares it byte by byte.
- majarra-core v0.3.1.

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
