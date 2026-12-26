# genvectors

Version: 0.3.0
Code-SHA256: 2fbd525ff3c80e472ee38846f86ca334e3fcf31a4dbe1cdfe355f01e65e3cbae

**What it does:** writes the sample files and vectors.json. Run `go run ./internal/genvectors -out testdata/vectors`.

**Gotchas:** output is random each run, so only regenerate when the format changes, and commit the result. Old vectors must keep passing in every app; when adding a format version, add new files instead of replacing old ones.
