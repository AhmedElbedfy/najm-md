# AGENTS.md

Guide for any AI or person working on majarra-core. Read SPEC.md first.

## Map

| Folder | Holds |
|---|---|
| `crypto/` | Primitives: AES-256-GCM, key wrap, Argon2id, random, zeroing |
| `format/` | `.md.enc` reader and writer (SPEC.md), fuzz tests |
| `render/` | Markdown to sanitized HTML, headings, front matter, remote-image placeholders |
| `sanitize/` | Allow-list HTML sanitizer |
| `fsguard/` | Folder-confined file access on `os.Root`, name policy, atomic writes |
| `secrets/` | Secret scanner and redaction rules |
| `theme/` | Five shared themes as CSS variables, contrast test |
| `vectors/` | Loader for `testdata/vectors` plus the test that opens every vector |
| `internal/genvectors/` | Generates the vector files |
| `testdata/vectors/` | Sample encrypted files, good and damaged, and `vectors.json` |
| `scripts/notes.sh` | Checks and stamps each folder's NOTES.md |

## Rules

1. Every change updates the folder's NOTES.md, then run `scripts/notes.sh stamp`. CI runs `scripts/notes.sh check`.
2. Every change adds or updates tests. Run `go test -race ./...` before a PR.
3. The file format is frozen per version. A byte-level change is a new format version; readers keep every old version.
4. Pure Go, no cgo. Dependencies: `golang.org/x/crypto` (Argon2id), `github.com/yuin/goldmark` (Markdown), `github.com/microcosm-cc/bluemonday` (sanitizer) and their own requirements. Adding any other dependency needs the owner's yes.
5. Examples use documentation IPs only (192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24).
6. Never tag, release, choose a license or make the repo public without the owner's explicit yes.
7. Version is in README, CHANGELOG and each NOTES.md; bump them together.

## Threat model

**Protects:** the content of Markdown files locked by Najm or Majarra, at rest (disk, file share, backups, copies).

**Who can reach it:** anyone who gets a copy of an encrypted file, or can change one on a share.

| Risk | Handling |
|---|---|
| Copied file read offline | AES-256-GCM; password files use Argon2id (64 MiB, 3 passes by default) to slow guessing |
| File changed, truncated or swapped | GCM over content; header in wrap AAD; content nonce and extra AAD in content AAD; tests flip every byte |
| Majarra file moved to another space or path | App passes space ID and path as extra AAD |
| Crafted header causes huge memory or CPU use | Argon2id bounds checked before deriving; size limit before parsing body |
| Malicious Markdown runs script in the app (XSS) | Raw HTML dropped, allow-list sanitizer, only safe URL schemes, no style attributes, no SVG; payload suite and a fuzz test that checks every tag and attribute |
| Tracking images leak that a file was opened | Remote images replaced by a placeholder; the app loads one only after a click |
| Headings overwrite page globals (DOM clobbering) | Heading IDs always start with `h-` |
| Huge or crafted Markdown freezes the app | 8 MiB limit; worst cases tested (about 1 s at the limit) |
| A file name or link reads or writes outside the workspace | fsguard: `os.Root` plus name policy (no `..`, drives, UNC, ADS, device names, outside symlinks) |
| A save overwrites edits made on a share by someone else | `WriteFileAtomic` with an expected hash returns ErrChanged |
| Half-written file after a crash | Temp file, fsync, rename |
| Secrets pasted into plain docs or exports | secrets.Scan warns, Redact on export |
| Unreadable themes (accessibility) | WCAG AA contrast test over every theme and mode |
| Malformed input crashes the app | Fuzz tests for header parsing and decryption |
| Nonce reuse | New random file key for every encryption; random nonces |
| Keys left in memory | Zeroed after use (best effort in Go) |
| Weak passwords | Out of scope for the library; apps enforce length and warn |
| Malicious dependency | One dependency from the Go team, pinned in go.sum, govulncheck in CI |

**Not protected:** file size and the fact that a file is encrypted; content while an app has it open; a password the user gives away.

## Security checklist for this phase (v0.3.0)

| Item from the playbook | Status |
|---|---|
| Threat model | Done, above |
| Least privilege, no telemetry, no outbound calls | Library makes no network calls |
| Secrets not in code, logs or examples | Only test keys and passwords, in `testdata/vectors`, allow-listed |
| Input validation | Header fully validated before any crypto; Markdown size limit; HTML allow-list |
| File access | All paths through fsguard; extensions allow-listed per app |
| Output encoding (XSS) | All HTML passes the sanitizer; other fields documented as text to escape |
| Supply chain | Three pinned dependencies (plus their requirements), CI runs govulncheck, gosec, staticcheck, gitleaks |
| Web headers, CSRF, sessions, accounts, audit log, syslog | Not applicable: library, no server |
| Release checksums, install script | Not applicable yet: no release in v0.1.0 |
| SECURITY.md | Done |
