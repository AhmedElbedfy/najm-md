# format

Version: 0.4.0
Code-SHA256: 4a7b8c3b3caa1c34d8890117c1a2a56c8bf017235aa6710aa9e58cebd8a34d93

**What it does:** reads and writes `.md.enc` files, format version 1, exactly as in SPEC.md.

**Files:** `format.go` (header parse, encrypt, decrypt, rewrap), `keyring.go` (many files with one password), `format_test.go`, `keyring_test.go`, `fuzz_test.go` (FuzzParseHeader, FuzzDecryptAppKey, FuzzTamper).

**Interface:** `Encrypt(plaintext, Lock, *Options)`, `Decrypt(data, Unlock, *Options)`, `Rewrap(data, Unlock, Lock, *Options)`, `ParseHeader(data)`, `NewKeyring(password)` with `Encrypt`, `Decrypt`, `Clone`, `Same`, `Close`, the `Err*` values.

**How to change it:** a byte-level change means a new format version: add version 2 parsing next to version 1 (never remove v1), update SPEC.md, add vectors, regenerate only the new vectors.

**Gotchas:** content AAD deliberately excludes the key section so `Rewrap` works without touching the content. Extra AAD is never stored; Majarra must pass the same space ID and path on every open. `Rewrap` does not verify the content. A `Keyring` holds the password and derived keys until `Close`, so close it as soon as the app locks. It keeps a file's salt for the next write only if the file's Argon2id settings are at least the defaults.
