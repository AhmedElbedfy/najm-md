# Contributing

1. Read [AGENTS.md](AGENTS.md) first: the rules there (no paths from the page, fsguard for every read, no network, strict CSP) are not optional.
2. One change per pull request, with tests. Run `go test -race ./internal/...` and `bash scripts/notes.sh check`.
3. Update the NOTES.md of each folder you touch, then `bash scripts/notes.sh stamp`.
4. Add a CHANGELOG line.
5. No new dependencies (Go or npm) without the maintainer's agreement first.
6. Use documentation IP ranges and made-up names in examples and tests.
