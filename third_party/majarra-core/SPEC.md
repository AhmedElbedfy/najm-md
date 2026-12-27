# Majarra encrypted file format, version 1

Spec version 1.0 (2026-12-25), module version 0.1.0.

This is the on-disk format for encrypted Markdown files (`.md.enc`) shared by Najm (desktop viewer) and Majarra (team server). Every reader must keep opening every older format version forever.

## 1. Goals

- Confidentiality and integrity of the file content.
- Any change to any byte of the file is detected.
- The same file opens in Najm (password) and Majarra (password or app key).
- The key that protects a file can change (password to app key, key rotation) without re-encrypting the content.
- A crafted file cannot make a reader use unbounded memory or CPU.

Out of scope: hiding the file size, hiding that a file is a Majarra file, protecting a file while it is open in an app.

## 2. Algorithms

| Purpose | Algorithm |
|---|---|
| Content encryption | AES-256-GCM, 12-byte random nonce, 16-byte tag |
| File key | 32 random bytes from the OS CSPRNG, new for every encryption |
| Key wrapping | AES-256-GCM of the file key under a key-encryption key (KEK), 12-byte random nonce |
| Password to KEK | Argon2id (RFC 9106), 16-byte random salt, 32-byte output |

A file key encrypts exactly one plaintext, once. Saving a file again creates a new file key and new nonces.

A writer may keep the salt, and so the KEK, when it writes another file with the same password (for example the next save, or an earlier version). The random wrap nonce keeps this safe for far more files than a person can make (2^32 for one KEK). A new password always gets a new salt.

## 3. Layout

All integers are unsigned big-endian.

| Offset | Size | Field | Notes |
|---|---|---|---|
| 0 | 7 | magic | ASCII `MAJARRA` |
| 7 | 1 | version | `1` |
| 8 | 1 | key source | `1` = password, `2` = app key |
| 9 | 1 | flags | must be `0` in version 1 |
| 10 | n | source parameters | see below |
| 10+n | 12 | wrap nonce | |
| 22+n | 48 | wrapped file key | 32-byte key + 16-byte GCM tag |
| 70+n | 12 | content nonce | |
| 82+n | rest | ciphertext | AES-256-GCM output, includes 16-byte tag |

**Source parameters, password (key source 1), n = 25**

| Size | Field | Bounds |
|---|---|---|
| 4 | Argon2id memory in KiB | 8192 to 262144 (8 MiB to 256 MiB) |
| 4 | Argon2id iterations | 1 to 16 |
| 1 | Argon2id parallelism | 1 to 16 |
| 16 | salt | random |

Readers must reject out-of-bounds parameters **before** running Argon2id.

Default for new files: memory 65536 KiB (64 MiB), iterations 3, parallelism 4.

**Source parameters, app key (key source 2), n = 1 + L**

| Size | Field | Bounds |
|---|---|---|
| 1 | key ID length L | 1 to 64 |
| L | key ID | ASCII letters, digits, `.`, `_`, `-` |

The app (for example Majarra) looks up the 32-byte KEK by key ID. How the app stores its keys is outside this spec.

## 4. Additional authenticated data

Let **prefix** be bytes 0 to 10+n (magic, version, key source, flags, source parameters).

- **Wrap AAD** = `"majarra-wrap-v1"` + prefix. Changing the key source, the parameters, the salt or the key ID makes unwrapping fail.
- **Content AAD** = `"majarra-content-v1"` + magic + version + content nonce + uint32 length of extra AAD + extra AAD.

**Extra AAD** is chosen by the app and is not stored in the file:
- Najm passes none, so files can be moved and renamed freely.
- Majarra passes the space ID and the file's relative path, so a file swapped or moved outside Majarra fails to decrypt.

The content AAD does not include the key section on purpose: re-wrapping (section 6) replaces the key section and leaves the content untouched. A swapped key section from another file unwraps a different file key, so the content check still fails.

## 5. Decrypting

1. Check the size is at least the minimum header and at most the reader's limit (default 256 MiB). Otherwise `ErrTruncated` or `ErrTooLarge`.
2. Check magic (`ErrNotMajarra`), version (`ErrUnsupportedVersion`), flags and key ID rules (`ErrBadHeader`), Argon2id bounds (`ErrParamsOutOfBounds`).
3. Derive or look up the KEK.
4. Unwrap the file key. Failure means a wrong password or key, or a damaged key section: `ErrWrongKey`.
5. Decrypt the content with the content AAD. Failure means the content, the content nonce or the extra AAD changed: `ErrTampered`.

A reader never returns partial plaintext.

## 6. Re-wrapping

To change how a file is unlocked (password to app key, password change, key rotation): unwrap the file key with the old secret, then write a new prefix and a newly wrapped file key with a new wrap nonce. The content nonce and ciphertext stay the same, and the plaintext is never written out.

## 7. Passwords

Passwords are used as the exact UTF-8 bytes given. Version 1 does no Unicode normalization, so apps must pass the same bytes the user typed. (Some Arabic input methods can produce different byte sequences that look the same; a later version may add NFC normalization as a new key source.)

## 8. Memory hygiene

The library overwrites file keys, KEKs and derived keys with zeros after use. Go's garbage collector may still have copied them, and a string password cannot be cleared, so this is best effort. Apps should pass passwords as byte slices.

## 9. Test vectors

`testdata/vectors/vectors.json` lists each sample file, how to unlock it, the extra AAD, and either the SHA-256 of the expected plaintext or the expected error. Every app's CI must open all of them and get exactly the listed result.
