# vectors

Version: 0.5.0
Code-SHA256: ca3b5e88466e3c5946faf41cb73ff077bc97922c061bf509b238a69491e5a936

**What it does:** loads `testdata/vectors/vectors.json` and turns each entry into an `Unlock` and `Options`. The test opens every sample file and checks the result.

**Files:** `vectors.go`, `vectors_test.go`.

**Interface:** `Load(dir)`, `Vector.Unlock()`, `Vector.Options()`, `Errors` (name to error).

**How apps use it:** copy `testdata/vectors` for the pinned core version into the app's CI, call `vectors.Load`, open each file through the app's own open path, and compare with `Expect`.

**Gotchas:** the passwords and the app key in vectors.json are test values only and are allow-listed for gitleaks.
