# vectors

Version: 0.3.1
Code-SHA256: 700aef72e923fb977be7946d8a92cac81d7cc14ce01e35af8c3d777ee3751d50

**What it does:** loads `testdata/vectors/vectors.json` and turns each entry into an `Unlock` and `Options`. The test opens every sample file and checks the result.

**Files:** `vectors.go`, `vectors_test.go`.

**Interface:** `Load(dir)`, `Vector.Unlock()`, `Vector.Options()`, `Errors` (name to error).

**How apps use it:** copy `testdata/vectors` for the pinned core version into the app's CI, call `vectors.Load`, open each file through the app's own open path, and compare with `Expect`.

**Gotchas:** the passwords and the app key in vectors.json are test values only and are allow-listed for gitleaks.
