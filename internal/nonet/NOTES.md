# nonet

Version: 1.0.0
Code-SHA256: 3231ff04fdbd4da03d05c48d49f6a06794d6013b42d8cd2e0d65036444731cd1

**What it does:** one test package. Fails if Najm's non-test Go code (and the majarra-core copy in `third_party/`, which ships inside najm.exe) imports network packages or calls dial/listen/HTTP client functions, and if the page files reference remote URLs, `eval`, WebSocket and similar.

**Files:** `nonet_test.go`.

**Interface:** none (tests only).

**How to change it:** only ever tighten it. If a real need for the network appears, that is a design change for Ahmed to decide, not a test edit.

**Gotchas:** the packed Mermaid holds two example addresses in its help texts; the test allows those exact texts, in that file only. XML namespaces (SVG, C2PA provenance added to generated files) are ignored.
