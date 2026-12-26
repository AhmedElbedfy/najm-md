# format

Version: 0.3.0
Code-SHA256: e7d5bd79dd396d899da74ce0f90d959106b74d5e492bc91ffd57411326f09a9f

**What it does:** reads and writes `.md.enc` files, format version 1, exactly as in SPEC.md.

**Files:** `format.go` (header parse, encrypt, decrypt, rewrap), `format_test.go`, `fuzz_test.go` (FuzzParseHeader, FuzzDecryptAppKey, FuzzTamper).

**Interface:** `Encrypt(plaintext, Lock, *Options)`, `Decrypt(data, Unlock, *Options)`, `Rewrap(data, Unlock, Lock, *Options)`, `ParseHeader(data)`, the `Err*` values.

**How to change it:** a byte-level change means a new format version: add version 2 parsing next to version 1 (never remove v1), update SPEC.md, add vectors, regenerate only the new vectors.

**Gotchas:** content AAD deliberately excludes the key section so `Rewrap` works without touching the content. Extra AAD is never stored; Majarra must pass the same space ID and path on every open. `Rewrap` does not verify the content.
