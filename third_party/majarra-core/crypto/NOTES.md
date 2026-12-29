# crypto

Version: 0.5.0
Code-SHA256: 70d33402b2165f429165ebbd2c6c9946932863fb37945855197a7863d8e2baad

**What it does:** the primitives behind the file format. AES-256-GCM seal/open, key wrap/unwrap, Argon2id key derivation with hard bounds, secure random, zeroing.

**Files:** `crypto.go` (everything), `crypto_test.go`.

**Interface:** `Seal`, `SealWithNonce`, `Open`, `Wrap`, `Unwrap`, `DeriveKey`, `Argon2Params.Validate`, `NewKey`, `Random`, `Zero`, `ErrAuth`, `ErrParams`, bounds constants.

**How to change it:** any change here is a security change. Add a test first, keep `Open`/`Unwrap` returning only `ErrAuth` on failure (no detail that helps an attacker), and never widen the Argon2id bounds without updating SPEC.md.

**Gotchas:** `SealWithNonce` is only safe because the format uses a new random file key for every encryption. Never call it twice with the same key and nonce. `Zero` is best effort in Go.
