# secrets

Version: 0.3.0
Code-SHA256: 0c04c3b3be285a96c903a3daea46f2944d959016deafb002811e7a3134acc0a0

**What it does:** finds passwords, keys and tokens in text, masks them for display, and redacts them.

**Files:** `secrets.go` (rules, Scan, Redact), `secrets_test.go` (includes FuzzScanRedact).

**Interface:** `Scan(text) []Finding` (line, masked line, byte offsets, rule, severity; never the secret itself), `Redact(text, all)` (replaces with `<REDACTED:label>`; all=false only touches Likely findings), `Rules`.

**Rules:** FortiOS `set psksecret/password/passwd/...` and `ENC` values; Cisco enable secret/password, username secrets, type 7, ISAKMP/TACACS/RADIUS/WPA keys, SNMP communities; PEM and PuTTY private keys; AWS, GitHub, Slack, Google, Azure keys; JWTs; passwords in URLs and connection strings; Bearer tokens; and a generic "password: value" rule marked Possible.

**How to change it:** add a rule with a positive test and a false-positive test. Keep `Redact` idempotent (the fuzz test checks this).

**Gotchas:** pattern-based, so it can miss unusual formats; apps should say "possible secret", not promise none are left. Placeholders such as `<...>`, `********`, `{{ var }}`, `${VAR}`, "see the vault" are ignored. Only the first 8 MiB of text is scanned.
