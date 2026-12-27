# genvectors

Version: 0.4.0
Code-SHA256: a1bfa2c3c6b41b04fbe13264a315552904a9c699aad8a2d911c0206ac91bc7b4

**What it does:** writes the sample files and vectors.json. Run `go run ./internal/genvectors -out testdata/vectors`.

**Gotchas:** output is random each run, so only regenerate when the format changes, and commit the result. Old vectors must keep passing in every app; when adding a format version, add new files instead of replacing old ones.
