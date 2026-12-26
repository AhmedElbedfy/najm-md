# vectors

Version: 0.3.0
Code-SHA256: 620a296adad1fa8c82c49e1533106d2b3bde36b278a1e78895ab022d8dbb3e95

**What it does:** loads `testdata/vectors/vectors.json` and turns each entry into an `Unlock` and `Options`. The test opens every sample file and checks the result.

**Files:** `vectors.go`, `vectors_test.go`.

**Interface:** `Load(dir)`, `Vector.Unlock()`, `Vector.Options()`, `Errors` (name to error).

**How apps use it:** copy `testdata/vectors` for the pinned core version into the app's CI, call `vectors.Load`, open each file through the app's own open path, and compare with `Expect`.

**Gotchas:** the passwords and the app key in vectors.json are test values only and are allow-listed for gitleaks.
