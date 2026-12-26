# nonet

Version: 0.2.1
Code-SHA256: 69e938d18df8895b8ed8ffba61f126e415994f555574add34d18c9fcb3825343

**What it does:** one test package. Fails if Najm's non-test Go code (and the majarra-core copy in `third_party/`, which ships inside najm.exe) imports network packages or calls dial/listen/HTTP client functions, and if the page files reference remote URLs, `eval`, WebSocket and similar.

**Files:** `nonet_test.go`.

**Interface:** none (tests only).

**How to change it:** only ever tighten it. If a real need for the network appears, that is a design change for Ahmed to decide, not a test edit.

**Gotchas:** XML namespaces (SVG, C2PA provenance added to generated files) are ignored.
