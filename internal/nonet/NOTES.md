# nonet

Version: 0.3.0
Code-SHA256: 823236512f7cfcec7aa1eb18ea3058fddc882532a33b6f900382ea65f38d1e72

**What it does:** one test package. Fails if Najm's non-test Go code (and the majarra-core copy in `third_party/`, which ships inside najm.exe) imports network packages or calls dial/listen/HTTP client functions, and if the page files reference remote URLs, `eval`, WebSocket and similar.

**Files:** `nonet_test.go`.

**Interface:** none (tests only).

**How to change it:** only ever tighten it. If a real need for the network appears, that is a design change for Ahmed to decide, not a test edit.

**Gotchas:** XML namespaces (SVG, C2PA provenance added to generated files) are ignored.
