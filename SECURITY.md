# Security

Najm opens files that may come from anywhere, so it is built to treat every Markdown file as hostile. The full threat model is in [AGENTS.md](AGENTS.md#threat-model).

## Reporting a problem

Please report security issues privately through GitHub's **Report a vulnerability** button on this repository (Security tab), not in a public issue. Include the Najm version, Windows version and, if you can, a small Markdown file that shows the problem. Don't send a real locked file or its password. You will get a reply within 7 days.

## Supported versions

Only the latest release gets security fixes.

## What Najm does

- **No network.** It makes no connection and listens on no port. A test fails if code that could do so gets in, and the Windows check fails if the browser engine opens a connection.
- **A document can't run anything.** HTML in it is left out, the result is cleaned by an allow-list, and the page allows only Najm's own scripts. Diagrams are shown as pictures.
- **A document can't reach other files.** Its pictures and links stop at its own folder, or at the workspace.
- **Locked files** use AES-256-GCM with a key made from your password by Argon2id (64 MiB, 3 passes). Any changed byte is noticed.
- **No administrator rights** while it runs. The installer puts it where other programs can't change it.

## What it can't do

- Recover a lost password. It is never stored.
- Protect an open file from a malicious program that runs as you, or from someone who records your keys.
- Wipe the readable file from the disk, backups or cloud history when you lock it. It is deleted only.
- Hide a locked file's name, size and dates, or protect what you print or copy from it.
- Promise that the warning before a save finds every password in your text.

Nobody outside the project has audited the encryption.

## What Najm keeps on your PC

For a file locked with a password, earlier versions, deleted copies and unsaved text are encrypted with that password. For every other file they are plain text in `%APPDATA%\Najm` (a copy from the Microsoft Store: in its own package folder), for 30 days (unsaved text 90). Other ordinary users of the PC can't read them; administrators and programs you run can. The activity log there holds events, paths and times for 90 days, never text or passwords.

## Checking a download

The copy in the [Microsoft Store](https://apps.microsoft.com/detail/9nnrjlgsz163) is signed by Microsoft. The installer and the zip aren't signed yet. Every file on the Releases page has a `.sha256` file beside it:

```powershell
Get-FileHash .\najm-1.0.0.msi -Algorithm SHA256
```
