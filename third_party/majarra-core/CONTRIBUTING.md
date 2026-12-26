# Contributing

1. Open an issue first for anything that touches `crypto/` or `format/`.
2. Keep changes small: one feature or fix per pull request.
3. Add tests. Run `go test -race ./...` and `scripts/notes.sh check`.
4. Update the folder's NOTES.md, then `scripts/notes.sh stamp`.
5. Add a line to CHANGELOG.md under "Unreleased".
6. Never commit real secrets. Use documentation IPs in examples.

Report security problems privately, as SECURITY.md says, not in an issue.
