# nonet

Version: 0.2.0
Code-SHA256: 2bbfa0c6e1a29b84e9a914e4045ae91cb7ea7ebf2580b27cb924a48d4e7565ea

**What it does:** one test package. Fails if Najm's non-test Go code imports network packages or calls dial/listen/HTTP client functions, and if the page files reference remote URLs, `eval`, WebSocket and similar.

**Files:** `nonet_test.go`.

**Interface:** none (tests only).

**How to change it:** only ever tighten it. If a real need for the network appears, that is a design change for Ahmed to decide, not a test edit.

**Gotchas:** XML namespaces (SVG, C2PA provenance added to generated files) are ignored.
