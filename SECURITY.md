# Security

Najm opens files that may come from anywhere, so it is built to treat every Markdown file as hostile. See the threat model in [AGENTS.md](AGENTS.md).

## Reporting a problem

Please report security issues privately through GitHub's **Report a vulnerability** button on this repository (Security tab), not in a public issue. Include the Najm version, Windows version and, if you can, a small Markdown file that shows the problem. You will get a reply within 7 days.

## What Najm keeps on your PC

For a file locked with a password, earlier versions, deleted copies and unsaved text are encrypted with that password. For every other file they are plain text in `%APPDATA%\Najm`. Other ordinary users of the PC can't read them; administrators and programs you run can. The secret warning before a save uses patterns: it can miss a secret.

The password itself is never stored, and nobody can recover it. What the lock can't do is in the [README](README.md#lock-a-file-with-a-password) and the threat model.

## Supported versions

Only the latest release gets security fixes.
