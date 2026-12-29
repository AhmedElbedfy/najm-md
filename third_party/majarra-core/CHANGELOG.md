# Changelog

## 0.5.0 (unreleased)

- `theme`: a sixth look, **Plain** (white or black), is the default now. The five others stay.
- `theme`: new colors in every look: `brandink`, `ctl`, `dot`, `hl`, `sel`, `selink` and `star`. `ctl` is for the edge of a box you type in; `line`, used for it until now, had 1.3:1 where 3:1 is needed. The contrast test covers them.
- No format change and no new dependencies.

## 0.4.0 (unreleased)

- `format`: `Keyring` opens and writes many files with one password and runs Argon2id once per salt instead of once per file. Najm needs it for a locked file's history and unsaved text. The files are ordinary version 1 files, and every one still has its own file key and nonces.
- The test vectors are also opened through a `Keyring`.
- No format change and no new dependencies.

## 0.3.1 (unreleased)

- `fsguard`: `Rename` returns the new `ErrExists` when the target name is taken, and can change only the case of a name (`readme.md` to `README.md`) on Windows.
- `fsguard`: the `..` error text follows Go's style rule, which had stopped CI before the security scans.
- CI: newest Go 1.26 patch, tests on Windows too, and every check runs even when an earlier one fails. Actions are pinned to a commit.
- The first `gosec` run found nothing to fix in the library; three findings are marked with the reason they are safe.
- No format change and no new dependencies.

## 0.3.0 (unreleased)

- `fsguard` package: folder-confined file access built on Go's `os.Root`, a strict cross-platform name policy (no `..`, drives, UNC, alternate data streams, Windows device names, invisible characters, trailing dots), extension allow-list, size limits, atomic writes with an optional conflict check, safe Walk, Rename, MkdirAll, Remove.
- `secrets` package: 18 rules (FortiOS, Cisco, SNMP, private keys, cloud and chat tokens, JWTs, URL passwords, Bearer tokens, generic "password:"), masked findings, idempotent redaction.
- `theme` package: Night (default), Leaf, Bloom, Sprout and Ocean, light and dark, as `--mj-*` CSS variables, with a WCAG AA contrast test.
- Fuzz tests: FuzzClean, FuzzScanRedact. No new dependencies.

## 0.2.0 (unreleased)

- `render` package: Markdown to sanitized HTML with goldmark (tables, task lists, strikethrough, autolinks, footnotes), `dir="auto"` on text blocks, table-of-contents headings with `h-` IDs, front matter (title, type, vendor, tags, owner, reviewed, sensitivity), remote images swapped for a click-to-load placeholder, 8 MiB limit.
- `sanitize` package: allow-list sanitizer (bluemonday) with raster-only data images and no style attributes.
- 32-payload XSS suite, a browser-style output checker, and FuzzRender.
- Fixed before release: heading ID generation was quadratic with many identical headings.
- New dependencies: github.com/yuin/goldmark v1.8.8, github.com/microcosm-cc/bluemonday v1.0.27 (brings golang.org/x/net, github.com/aymerick/douceur, github.com/gorilla/css).

## 0.1.0 (unreleased)

- File format version 1 (SPEC.md): AES-256-GCM content, wrapped per-file key, password (Argon2id) or app-key unlock, extra AAD, re-wrap without re-encrypting.
- `crypto` package: seal, open, wrap, unwrap, Argon2id with bounds, random, zero.
- `format` package: Encrypt, Decrypt, Rewrap, ParseHeader, typed errors.
- `vectors` package and 21 test vectors (7 good, 14 damaged or wrong key).
- Fuzz tests: header parsing, decryption of arbitrary input, and tampering with valid files.
- Requires Go 1.26 and golang.org/x/crypto v0.62.0.
- CI: vet, staticcheck, gosec, govulncheck, gitleaks, race tests, fuzz smoke run, NOTES stamp check. Dependabot for Go modules and Actions.
